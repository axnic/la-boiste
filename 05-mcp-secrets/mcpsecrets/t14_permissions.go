package main

import (
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// Permissions is T14: a 0600 host file stays readable by the MCP process.
type Permissions struct{ base }

var _ = experiment.Register(&Permissions{base{Info: experiment.Info{
	ID: "T14", Name: "permissions", Domain: "mount",
	Description: "The token file is 0600 on the host. With owner {uid, gid: 65534} in the template, a process of user nobody (65534) reads it. Control run with no owner and no hostPermissions: record mode, owner and whether nobody reads it.",
}}})

const nobody = 65534

func (x *Permissions) Run(e *experiment.E) {
	x.vm(e, "owner", fmt.Sprintf("mcp: test: volumes: %q: owner: {uid: %d, gid: %d}\n", tokenFile, nobody, nobody), true)
	x.vm(e, "default", "", false)
}

func (x *Permissions) vm(e *experiment.E, tag, extra string, must bool) {
	var r *rig
	if e.Step("start-"+tag, func() (err error) {
		if r, err = x.newRig(e, "t14-"+tag); err != nil {
			return err
		}
		if extra == "" {
			return r.start("t14-" + tag)
		}
		return r.start("t14-"+tag, extra)
	}) != nil {
		return
	}
	e.Step("record-mode-owner-"+tag, func() error {
		t, err := r.readfile(tokenFile, "read")
		if err != nil {
			return err
		}
		e.Log("%s: as root: mode=%s uid=%s gid=%s read=%v", tag, t.S("mode"), t.S("uid"), t.S("gid"), t.S("content") == r.Token)
		return nil
	})
	e.Step("nobody-reads-"+tag, func() error {
		res, err := r.VM.Exec(bg, fmt.Sprintf("out=$(su -s /bin/sh nobody -c 'cat %s' 2>&1); rc=$?; echo \"$out\"; echo rc=$rc", tokenFile), time.Minute)
		if err != nil {
			return err
		}
		ok := strings.Contains(res.Stdout, r.Token)
		e.Log("%s: user nobody reads the 0600 token: %v (%s)", tag, ok, trunc(mask(res.Out()), 120))
		if must && !ok {
			return fmt.Errorf("nobody cannot read the token with owner set")
		}
		return nil
	})
}
