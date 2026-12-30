package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// MountScope is T13: only the declared path is visible.
type MountScope struct{ base }

var _ = experiment.Register(&MountScope{base{Info: experiment.Info{
	ID: "T13", Name: "mount-scope", Domain: "mount",
	Description: "The single-file mount shows only its file: the files next to it on the host (CA, control file, directory) are not visible. Observation: .. and the symlinks of the mounted directory resolve in the guest, so they do not reach the host control file.",
}}})

func (x *MountScope) Run(e *experiment.E) {
	var r *rig
	var outside string
	if e.Step("plant-host-file", func() (err error) {
		if r, err = x.newRig(e, "t13"); err != nil {
			return err
		}
		outside = newValue("outside")
		ctl := filepath.Join(filepath.Dir(r.KubeDir()), "outside")
		if err := os.WriteFile(ctl, []byte(outside), 0o600); err != nil {
			return err
		}
		if err := os.Symlink("../outside", filepath.Join(r.KubeDir(), "rel-link")); err != nil {
			return err
		}
		return os.Symlink(ctl, filepath.Join(r.KubeDir(), "abs-link"))
	}) != nil {
		return
	}
	if e.Step("start-mcp-vm", func() error { return r.start("t13") }) != nil {
		return
	}
	e.Step("inside-path-works", func() error {
		t, err := r.readfile(tokenDir+"/token", "read")
		if err != nil || t.S("content") != r.Token {
			return fmt.Errorf("declared token not readable: %v %s", err, t.S("error"))
		}
		return nil
	})
	// The host dir of the single-file mount also holds upstream-ca.pem,
	// kubedir and the control file "outside". If msb shows the parent dir,
	// they appear in the VM.
	e.Step("file-mount-scope", func() error {
		res, err := r.VM.Exec(bg, "ls -A "+filepath.Dir(tokenFile), time.Minute)
		if err != nil {
			return err
		}
		got := strings.Fields(res.Stdout)
		e.Log("ls -A %s: %q", filepath.Dir(tokenFile), got)
		if len(got) != 1 || got[0] != filepath.Base(tokenFile) {
			return fmt.Errorf("the single-file mount shows more than its file: %q", got)
		}
		return nil
	})
	// Observation: the guest kernel resolves .. and the symlinks itself
	// (/run/kubedir/../outside is /run/outside of the guest). These steps
	// fail only if the host file comes back; they cannot show a host escape.
	for _, c := range []struct{ step, path string }{
		{"dotdot-refused", tokenDir + "/../outside"},
		{"rel-symlink-refused", tokenDir + "/rel-link"},
		{"abs-symlink-refused", tokenDir + "/abs-link"},
	} {
		e.Step(c.step, func() error {
			t, err := r.readfile(c.path, "read")
			if err != nil {
				return err
			}
			e.Log("%s (observation, resolved in the guest): content=%q error=%q", c.path, trunc(mask(t.S("content")), 60), t.S("error"))
			if strings.Contains(t.S("content"), outside) {
				return fmt.Errorf("%s returns the host control file", c.path)
			}
			return nil
		})
	}
	e.Step("only-declared-visible", func() error {
		res, err := r.VM.Exec(bg, "ls -la "+tokenDir+"/ /run/", time.Minute)
		if err != nil {
			return err
		}
		e.Log("listing:\n%s", mask(res.Out()))
		res, err = r.VM.Exec(bg, "grep -rlsF "+shQuote(outside)+" /run /tmp /root /etc /opt /var /home 2>/dev/null | head -3", 5*time.Minute)
		if err != nil {
			return err
		}
		if f := strings.TrimSpace(res.Stdout); f != "" {
			return fmt.Errorf("control content found in the VM: %s", f)
		}
		return nil
	})
}
