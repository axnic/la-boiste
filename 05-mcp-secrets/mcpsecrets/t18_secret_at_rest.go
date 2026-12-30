package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"la-boiste/experimentations/mcpsecrets/internal/upstream"
	"la-boiste/experimentations/mcpsecrets/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// SecretAtRest is T18: msb does not write the real value of a secret to its
// files on the host (database, sandbox dirs, logs, run state).
type SecretAtRest struct{ base }

var _ = experiment.Register(&SecretAtRest{base{Info: experiment.Info{
	ID: "T18", Name: "secret-at-rest", Domain: "leak",
	Description: "While the MCP VM runs, and after its removal, the files of msb on the host ($MSB_HOME: db, run, sandboxes, sandbox-tls, volumes) hold neither the real value of the secret nor its base64 form. Controls: the scan finds a planted value, and finds the VM name in the msb files.",
}}})

// msbDirs are the dirs of $MSB_HOME that hold state. bin, lib and cache
// (binaries and image layers) are not scanned; ssh is not read.
var msbDirs = []string{"db", "run", "sandboxes", "sandbox-tls", "volumes"}

func msbHome() (string, error) {
	if h := os.Getenv("MSB_HOME"); h != "" {
		return h, nil
	}
	h, err := os.UserHomeDir()
	return filepath.Join(h, ".microsandbox"), err
}

// scanFiles returns the files under roots that hold one of the needles.
// Files over 512 MiB are skipped and counted.
func scanFiles(roots []string, needles ...string) (hits []string, files, skipped int, err error) {
	for _, root := range roots {
		werr := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					return nil // a file removed during the walk
				}
				return err
			}
			if !d.Type().IsRegular() {
				return nil
			}
			if info, err := d.Info(); err != nil || info.Size() > 512<<20 {
				skipped++
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					return nil
				}
				return err
			}
			files++
			for _, n := range needles {
				if bytes.Contains(b, []byte(n)) {
					hits = append(hits, p)
					break
				}
			}
			return nil
		})
		if werr != nil && !errors.Is(werr, fs.ErrNotExist) {
			return hits, files, skipped, werr
		}
	}
	return hits, files, skipped, nil
}

func (x *SecretAtRest) Run(e *experiment.E) {
	home, err := msbHome()
	if e.Step("msb-home", func() error { return err }) != nil {
		return
	}
	var roots []string
	for _, d := range msbDirs {
		roots = append(roots, filepath.Join(home, d))
	}
	var r *rig
	if e.Step("start-mcp-vm", func() (err error) {
		if r, err = x.newRig(e, "t18"); err != nil {
			return err
		}
		return r.start("t18")
	}) != nil {
		return
	}
	needles := []string{r.Secret, base64.StdEncoding.EncodeToString([]byte(r.Secret))}
	e.Step("scan-finds-planted-value", func() error {
		dir, err := x.tmpDir("t18-ctl")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "ctl"), []byte("x "+needles[1]+" x"), 0o600); err != nil {
			return err
		}
		hits, _, _, err := scanFiles([]string{dir}, needles...)
		if err != nil {
			return err
		}
		if len(hits) == 0 {
			return errors.New("the scan does not find the planted base64 value: the scan is broken")
		}
		return nil
	})
	// The real value is used once, so that the proxy and the logs had a
	// chance to write it.
	e.Step("use-secret", func() error {
		if _, err := r.call(r.Allowed("/at-rest"), "header", false); err != nil {
			return err
		}
		if len(r.U.Seen(upstream.Allowed, r.Secret)) == 0 {
			return errors.New("the allowed host did not get the real value")
		}
		return nil
	})
	scan := func(when string) error {
		hits, files, skipped, err := scanFiles(roots, needles...)
		if err != nil {
			return err
		}
		e.Log("%s: %d files scanned under $MSB_HOME/{%s}, %d skipped (over 512 MiB)", when, files, strings.Join(msbDirs, ","), skipped)
		if len(hits) > 0 {
			return fmt.Errorf("%s: the real value is in: %s", when, mask(strings.ReplaceAll(strings.Join(hits, ", "), home, "$MSB_HOME")))
		}
		return nil
	}
	e.Step("no-value-while-running", func() error {
		// Control: the scan reads the msb state, so it must find the VM name.
		hits, _, _, err := scanFiles(roots, r.name)
		if err != nil {
			return err
		}
		if len(hits) == 0 {
			return fmt.Errorf("control: the VM name %s is in no file of $MSB_HOME: the scan does not read the msb state", r.name)
		}
		e.Log("control: the VM name is in %d files", len(hits))
		return scan("while running")
	})
	e.Step("no-value-after-remove", func() error {
		if err := vm.Remove(bg, r.name); err != nil {
			return err
		}
		time.Sleep(time.Second)
		return scan("after remove")
	})
}
