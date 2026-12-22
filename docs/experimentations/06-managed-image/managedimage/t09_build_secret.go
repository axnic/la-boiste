package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"la-boiste/experimentations/managedimage/internal/builder"
	"la-boiste/experimentations/managedimage/internal/gen"
	"la-boiste/experimentations/managedimage/internal/spec"
	"la-boiste/experimentations/managedimage/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// BuildSecret is T9: a build secret is used in its RUN and never reaches the image.
type BuildSecret struct{ base }

var _ = experiment.Register(&BuildSecret{base{Info: experiment.Info{
	ID: "T9", Name: "build-secret", Domain: "secret",
	Description: "build.secrets LB_TOKEN from a host variable: a RUN reads it (hash match, value not printed); the value is not in any layer, the config, the history, the build log or the sandbox. A planted control in a layer is found first.",
}}})

func (x *BuildSecret) Run(e *experiment.E) {
	secret := newValue("secret")
	ctl := newValue("control") // masked in the logs, and T12 looks for it
	os.Setenv("LB_MI_T9_TOKEN", secret)
	x.onCleanup(func() { os.Unsetenv("LB_MI_T9_TOKEN") })
	sum := sha256.Sum256([]byte(secret))
	track(hex.EncodeToString(sum[:])) // the hash is in the Dockerfile: mask it in the logs
	var dir string
	var m *spec.Managed
	if e.Step("generate", func() error {
		var c gen.Context
		var err error
		src, err := readCUE("t09_build_secret.cue")
		if err != nil {
			return err
		}
		m, dir, c, err = x.generate("t9", src)
		if err != nil {
			return err
		}
		if !strings.Contains(string(c["Dockerfile"]), "--mount=type=secret,id=LB_TOKEN,env=LB_TOKEN") {
			return errors.New("the mise install step has no secret mount")
		}
		// Test-only steps: the hash probe and a planted control in a layer.
		probe := fmt.Sprintf("RUN --mount=type=secret,id=LB_TOKEN,env=LB_TOKEN sh -c 'if [ \"$(printf %%s \"$LB_TOKEN\" | sha256sum | cut -d\" \" -f1)\" = %s ]; then echo secret-match; else echo secret-mismatch; fi'\nRUN echo %s > /opt/lb-control\n", hex.EncodeToString(sum[:]), ctl)
		f, err := os.OpenFile(filepath.Join(dir, "Dockerfile"), os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = f.WriteString(probe)
		return err
	}) != nil {
		return
	}
	var tar, log, cfg string
	if e.Step("build-with-secret", func() error {
		res, err := x.build(e, dir, "lb-mi-t9:latest", m, nil)
		tar, log, cfg = res.Tar, res.Log, strings.TrimPrefix(res.Digest, "sha256:")
		return err
	}) != nil {
		return
	}
	e.Step("secret-readable-in-run", func() error {
		if !strings.Contains(log, "secret-match") {
			return fmt.Errorf("no secret-match in the build log: %s", trunc(mask(lastLines(log, 5)), 300))
		}
		return nil
	})
	needles := []string{secret, base64.StdEncoding.EncodeToString([]byte(secret))}
	e.Step("scan-layers", func() error {
		hits, err := scanArchive(tar, append([]string{ctl}, needles...))
		if err != nil {
			return err
		}
		// The control is also in the history (image config): the scan must
		// find it in a layer blob, or the scan of the layers is not proven.
		var inLayer bool
		for _, h := range hits[ctl] {
			inLayer = inLayer || (cfg != "" && !strings.HasSuffix(h, cfg))
		}
		if cfg == "" || !inLayer {
			return fmt.Errorf("the planted control is in no layer blob (hits %v, config %q): the scan of the layers is broken", hits[ctl], cfg)
		}
		e.Log("control found in %s (config %s)", strings.Join(hits[ctl], ", "), cfg)
		for _, n := range needles {
			if len(hits[n]) > 0 {
				return fmt.Errorf("the secret is in the archive: %s", strings.Join(hits[n], ", "))
			}
		}
		return nil
	})
	e.Step("scan-history", func() error {
		// The history and the config are entries of the archive (scanned
		// above); the build log is checked here. The builder keeps only the
		// tail of the log: a full tail means the log is not complete.
		if len(log) >= builder.LogTail {
			return fmt.Errorf("build log of %d bytes: only its tail is kept, the scan is not complete", len(log))
		}
		for _, n := range needles {
			if strings.Contains(log, n) {
				return errors.New("the secret is in the build log")
			}
		}
		e.Log("build log: %d bytes, no secret", len(log))
		return nil
	})
	e.Step("scan-sandbox", func() error {
		v, err := x.loadStart(e, tar, "lb-mi-t9:latest", nil)
		if err != nil {
			return err
		}
		return scanSandbox(e, v, ctl, needles)
	})
}

// scanSandbox greps the files and the process environments of the sandbox.
// The planted control (in /opt/lb-control) must be found first.
func scanSandbox(e *experiment.E, v *vm.VM, ctl string, needles []string) error {
	scan := func(n string) (bool, error) {
		cmd := fmt.Sprintf("grep -alsF -e %[1]s /proc/[0-9]*/environ 2>/dev/null | head -n 3; grep -rIlsF -e %[1]s /root /home /etc /tmp /run /opt /var /usr/local 2>/dev/null | head -n 3", shQuote(n))
		r, err := v.Exec(bg, cmd, 5*time.Minute)
		if err != nil {
			return false, err
		}
		return strings.TrimSpace(r.Stdout) != "", nil
	}
	if ok, err := scan(ctl); err != nil || !ok {
		return fmt.Errorf("planted control not found in the sandbox (err %v): the scan is broken", err)
	}
	for _, n := range needles {
		ok, err := scan(n)
		if err != nil {
			return err
		}
		if ok {
			return errors.New("the secret is in the sandbox")
		}
	}
	e.Log("sandbox: control found, no secret")
	return nil
}
