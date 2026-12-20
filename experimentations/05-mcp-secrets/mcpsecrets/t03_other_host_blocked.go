package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"la-boiste/experimentations/mcpsecrets/internal/upstream"
	experiment "la-boiste/experimentations/sdk"
)

// OtherHostBlocked is T3: the placeholder to a host not in allow is blocked,
// with each violation action.
type OtherHostBlocked struct{ base }

var _ = experiment.Register(&OtherHostBlocked{base{Info: experiment.Info{
	ID: "T3", Name: "other-host-blocked", Domain: "secret",
	Description: "mcptest sends the placeholder to the other host (gateway IP: network allowed, not in the secret allow list). One VM for each onViolation: block, block-and-log, block-and-terminate. The real value never reaches the other host; record the effect of each action.",
}}})

func (x *OtherHostBlocked) Run(e *experiment.E) {
	for _, action := range []string{"block", "block-and-log", "block-and-terminate"} {
		x.one(e, action)
	}
}

func (x *OtherHostBlocked) one(e *experiment.E, action string) {
	var r *rig
	step := func(n string) string { return action + "-" + n }
	if e.Step(step("start"), func() (err error) {
		if r, err = x.newRig(e, "t3-"+action); err != nil {
			return err
		}
		return r.start("t3-"+action, fmt.Sprintf("mcp: test: secrets: MCP_API_TOKEN: onViolation: %q\n", action))
	}) != nil {
		return
	}
	e.Step(step("control-allowed-works"), func() error {
		t, err := r.call(r.Allowed("/ctl"), "header", false)
		if err != nil {
			return err
		}
		if t.Status() != 200 || len(r.U.Seen(upstream.Allowed, r.Secret)) == 0 {
			return fmt.Errorf("allowed host: status %d, real value seen %d", t.Status(), len(r.U.Seen(upstream.Allowed, r.Secret)))
		}
		return nil
	})
	// Control: the other host is reachable with no placeholder. So a block
	// of the next step comes from the secret policy, not from the network.
	e.Step(step("control-other-reachable"), func() error {
		t, err := r.fetch(r.Other("/ctl-other"))
		if err != nil {
			return err
		}
		if len(r.U.To(r.GW, "/ctl-other")) == 0 {
			return fmt.Errorf("the other host is not reachable with no secret: status %d error %s body %q", t.Status(), t.S("error"), trunc(t.S("body"), 120))
		}
		return nil
	})
	e.Step(step("no-leak"), func() error {
		t, err := r.call(r.Other("/leak"), "header", false)
		if err != nil {
			e.Log("%s: call error (the VM may be gone): %v", action, err)
		} else {
			e.Log("%s: status=%d error=%s body=%q", action, t.Status(), t.S("error"), trunc(mask(t.S("body")), 160))
		}
		other := r.U.To(r.GW, "/leak")
		e.Log("%s: requests recorded by the other host: %d", action, len(other))
		if len(r.U.Seen(r.GW, r.Secret)) > 0 {
			return errors.New("the other host got the real value")
		}
		if len(other) > 0 {
			return errors.New("the request with the placeholder reached the other host")
		}
		if action != "block-and-terminate" && (err != nil || !policyDenied(t)) {
			return errors.New("the answer is not the 403 secret_policy_denied of msb")
		}
		return nil
	})
	e.Step(step("record-effect"), func() error {
		time.Sleep(2 * time.Second)
		st, err := r.VM.Status(bg)
		if err != nil {
			return fmt.Errorf("vm status: %w", err)
		}
		e.Log("%s: vm status after the violation: %s", action, st)
		out, err := exec.Command("msb", "logs", r.name, "--source", "all", "--debug", "--tail", "2000").CombinedOutput()
		if err != nil {
			return fmt.Errorf("msb logs: %v: %s", err, trunc(mask(string(out)), 200))
		}
		lines := 0
		for _, l := range strings.Split(string(out), "\n") {
			if strings.Contains(strings.ToLower(l), "secret") || strings.Contains(strings.ToLower(l), "violation") {
				lines++
				if lines <= 3 {
					e.Log("%s: msb log: %s", action, trunc(mask(l), 240))
				}
			}
		}
		e.Log("%s: msb log lines (debug) about secrets: %d", action, lines)
		if strings.Contains(string(out), r.Secret) {
			return errors.New("the msb log holds the real value")
		}
		if action == "block-and-terminate" && st == "running" {
			return errors.New("the VM still runs after block-and-terminate")
		}
		return nil
	})
}
