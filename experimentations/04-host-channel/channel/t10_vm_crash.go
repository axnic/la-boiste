package main

import (
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// VMCrash is T10: the daemon starts a crashed VM again.
type VMCrash struct{ base }

var _ = experiment.Register(&VMCrash{base{Info: experiment.Info{
	ID: "T10", Name: "vm-crash", Domain: "lifecycle",
	Description: "kill -9 of the VM process: the daemon sees the end, starts the VM again (new process), provisions it, and the services and dockerd answer.",
}}})

func (x *VMCrash) Run(e *experiment.E) {
	h, _, err := x.upRegistry(e, "t10")
	if e.Step("start-all", func() error { return err }) != nil {
		return
	}
	before := vmPID(h.cfg.VM)
	var killed time.Time
	if e.Step("kill-vm", func() error { killed = time.Now(); return kill9(before) }) != nil {
		return
	}
	e.Step("daemon-sees-end", func() error {
		_, err := waitUntil(30*time.Second, 200*time.Millisecond, func() error {
			if !strings.Contains(h.log(), "start it again") {
				return fmt.Errorf("no restart line in the log")
			}
			return nil
		})
		return err
	})
	e.Step("vm-started-again", func() error {
		_, err := waitUntil(60*time.Second, 200*time.Millisecond, func() error {
			if p := vmPID(h.cfg.VM); p == 0 || p == before {
				return fmt.Errorf("no new vm process")
			}
			return nil
		})
		e.Log("vm pid %d -> %d", before, vmPID(h.cfg.VM))
		return err
	})
	e.Step("services-back", func() error {
		// The relay answers before dockerd is up: wait for the ready file that
		// the daemon writes after the whole provisioning.
		if err := h.waitReady(killed, 2*time.Minute); err != nil {
			return err
		}
		d, err := x.servicesBackWithin(e, h, killed, 2*time.Minute)
		e.Measure("ready-after-vm-crash", float64(d.Milliseconds()), "ms")
		if err != nil {
			return err
		}
		v, err := h.vm()
		if err != nil {
			return err
		}
		_, err = x.vmOK(e, v, "docker info --format '{{.ServerVersion}}'")
		return err
	})
}
