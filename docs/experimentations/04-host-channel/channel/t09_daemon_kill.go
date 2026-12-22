package main

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// DaemonKill is T9: the keeper restarts a killed daemon; the VM keeps running.
type DaemonKill struct{ base }

var _ = experiment.Register(&DaemonKill{base{Info: experiment.Info{
	ID: "T9", Name: "daemon-kill", Domain: "lifecycle",
	Description: "kill -9 of the daemon: the keeper starts a new daemon, the services answer again within 15 s, and the VM process is the same.",
}}})

// servicesBackLimit is N of DESIGN: the services must answer again within it.
const servicesBackLimit = 15 * time.Second

func (x *DaemonKill) Run(e *experiment.E) {
	h, _, err := x.upRegistry(e, "t9")
	if e.Step("start-all", func() error { return err }) != nil {
		return
	}
	vmBefore := vmPID(h.cfg.VM)
	_, dBefore := h.held("daemon.lock")
	var killed time.Time
	if e.Step("kill-daemon", func() error {
		e.Log("daemon pid=%d vm pid=%d", dBefore, vmBefore)
		killed = time.Now()
		return kill9(dBefore)
	}) != nil {
		return
	}
	e.Step("keeper-restarts-daemon", func() error {
		_, err := waitUntil(servicesBackLimit, 100*time.Millisecond, func() error {
			ok, pid := h.held("daemon.lock")
			if !ok || pid == dBefore {
				return fmt.Errorf("no new daemon")
			}
			e.Log("new daemon pid=%d after %d ms", pid, time.Since(killed).Milliseconds())
			return nil
		})
		return err
	})
	e.Step("services-back", func() error {
		d, err := x.servicesBackWithin(e, h, killed, servicesBackLimit)
		e.Measure("services-back-after-daemon-kill", float64(d.Milliseconds()), "ms")
		return err
	})
	e.Step("vm-kept-running", func() error {
		if now := vmPID(h.cfg.VM); now != vmBefore || now == 0 {
			return fmt.Errorf("vm pid %d -> %d", vmBefore, now)
		}
		return nil
	})
}
