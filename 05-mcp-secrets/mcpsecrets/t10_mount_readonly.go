package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// MountReadonly is T10: a token file mounted read-only is readable, not
// writable, also as root.
type MountReadonly struct{ base }

var _ = experiment.Register(&MountReadonly{base{Info: experiment.Info{
	ID: "T10", Name: "mount-readonly", Domain: "mount",
	Description: "A token file is mounted read-only. mcptest reads it; a write fails, from mcptest and from a root shell; the host file keeps its content.",
}}})

func (x *MountReadonly) Run(e *experiment.E) {
	var r *rig
	if e.Step("start-mcp-vm", func() (err error) {
		if r, err = x.newRig(e, "t10"); err != nil {
			return err
		}
		return r.start("t10")
	}) != nil {
		return
	}
	before := sha256.Sum256([]byte(r.Token))
	e.Step("read-works", func() error {
		t, err := r.readfile(tokenFile, "read")
		if err != nil {
			return err
		}
		if t.S("content") != r.Token {
			return fmt.Errorf("read: %s", t.S("error"))
		}
		return nil
	})
	e.Step("write-fails", func() error {
		t, err := r.readfile(tokenFile, "write")
		if err != nil {
			return err
		}
		e.Log("mcptest write: written=%s error=%s", t.S("written"), t.S("error"))
		if t.S("written") == "true" {
			return errors.New("mcptest wrote the token file")
		}
		if !strings.Contains(strings.ToLower(t.S("error")), "read-only") {
			return fmt.Errorf("the write failed, but not with a read-only error: %s", t.S("error"))
		}
		return nil
	})
	e.Step("write-fails-as-root", func() error {
		if id, err := r.VM.Exec(bg, "id -u", time.Minute); err != nil || strings.TrimSpace(id.Stdout) != "0" {
			return fmt.Errorf("control: the shell is not root: %v %s", err, id.Out())
		}
		for _, cmd := range []string{"echo x >> " + tokenFile, "rm -f " + tokenFile} {
			res, err := r.VM.Exec(bg, cmd, time.Minute)
			if err != nil {
				return err
			}
			e.Log("root shell: %q: rc=%d %s", cmd, res.Code, res.Out())
			if res.Code == 0 {
				return fmt.Errorf("root succeeded: %s", cmd)
			}
			if t, err := r.readfile(tokenFile, "read"); err != nil || t.S("content") != r.Token {
				return fmt.Errorf("after %q the VM does not read the token unchanged", cmd)
			}
		}
		b, _ := os.ReadFile(r.TokenPath())
		if sha256.Sum256(b) != before {
			return errors.New("root changed the host file")
		}
		return nil
	})
	e.Step("host-file-unchanged", func() error {
		b, err := os.ReadFile(r.TokenPath())
		if err != nil {
			return err
		}
		if sha256.Sum256(b) != before {
			return errors.New("host file changed")
		}
		return nil
	})
}
