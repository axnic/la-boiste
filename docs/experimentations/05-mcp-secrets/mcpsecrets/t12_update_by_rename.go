package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// UpdateByRename is T12: a token written by rename (new inode). Observation.
type UpdateByRename struct{ base }

var _ = experiment.Register(&UpdateByRename{base{Info: experiment.Info{
	ID: "T12", Name: "update-by-rename", Domain: "mount",
	Description: "Observation. The host writes a temp file and renames it over the token (as tsh and kubectl). Record, for the single-file mount and the directory mount, whether the VM sees the new token within 10 s, and whether a listing of the directory refreshes the entry.",
}}})

func (x *UpdateByRename) Run(e *experiment.E) {
	var r *rig
	if e.Step("start-mcp-vm", func() (err error) {
		if r, err = x.newRig(e, "t12"); err != nil {
			return err
		}
		return r.start("t12")
	}) != nil {
		return
	}
	e.Step("read-old-tokens", func() error {
		for _, p := range []string{tokenFile, tokenDir + "/token"} {
			if t, err := r.readfile(p, "read"); err != nil || t.S("content") != r.Token {
				return fmt.Errorf("%s: not V1 before the change (control)", p)
			}
		}
		return nil
	})
	v2 := newValue("token")
	e.Step("host-writes-rename", func() error {
		if err := writeByRename(r.TokenPath(), v2); err != nil {
			return err
		}
		return writeByRename(filepath.Join(r.KubeDir(), "token"), v2)
	})
	for _, c := range []struct{ step, path string }{{"file-mount", tokenFile}, {"dir-mount", tokenDir + "/token"}} {
		e.Step(c.step, func() error {
			d, seen := r.poll(c.path, v2)
			e.Log("%s: answers before the new token: %q", c.path, seen)
			if d < 0 {
				e.Log("%s: no new token after 10 s", c.path)
				e.Measure(c.step+"-sees-new", 0, "bool")
				return nil
			}
			e.Log("%s: new token after %d ms", c.path, d.Milliseconds())
			e.Measure(c.step+"-sees-new", 1, "bool")
			return nil
		})
	}
	// A directory listing (readdir) refreshes the stale entry at once: a
	// client that lists the directory and reads again sees the new token.
	v3 := newValue("token")
	e.Step("readdir-refreshes", func() error {
		if t, err := r.readfile(tokenDir+"/token", "read"); err != nil || t.S("content") != v2 {
			return fmt.Errorf("%s: not V2 before the second change (control)", tokenDir+"/token")
		}
		if err := writeByRename(filepath.Join(r.KubeDir(), "token"), v3); err != nil {
			return err
		}
		res, err := r.VM.Exec(bg, "cat "+tokenDir+"/token 2>&1; echo; ls "+tokenDir+" >/dev/null; cat "+tokenDir+"/token", 30*time.Second)
		if err != nil {
			return err
		}
		lines := strings.Split(strings.TrimSpace(res.Stdout), "\n")
		first, got := lines[0], lines[len(lines)-1]
		// The measure means something only if the read before ls missed the
		// file: if it already saw a token, ls refreshed nothing.
		stale := strings.Contains(first, "No such file")
		e.Log("read before ls: %q (stale=%v); read after ls: new token = %v", mask(first), stale, got == v3)
		e.Measure("stale-before-ls", b2f(stale), "bool")
		if !stale {
			e.Log("no stale entry before ls: readdir-refreshes is not measured")
			return nil
		}
		e.Measure("readdir-refreshes", b2f(got == v3), "bool")
		return nil
	})
	e.Step("dir-listing", func() error {
		res, err := r.VM.Exec(bg, "ls -lan "+tokenDir+"/", time.Minute)
		if err == nil {
			e.Log("listing of %s after the rename:\n%s", tokenDir, res.Out())
		}
		return err
	})
}
