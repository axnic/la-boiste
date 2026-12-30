package main

import (
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// VsockReconnect is T12: a new daemon takes back a running VM and closes the
// dead guest connections.
type VsockReconnect struct{ base }

var _ = experiment.Register(&VsockReconnect{base{Info: experiment.Info{
	ID: "T12", Name: "vsock-reconnect", Domain: "lifecycle",
	Description: "A guest connection is open through the guest relay; the daemon dies (kill -9) and the keeper starts a new one; the VM is not restarted. The new daemon restarts the guest relays: the old connection must close. A new connection reaches the new daemon.",
}}})

func (x *VsockReconnect) Run(e *experiment.E) {
	h, v, err := x.upRegistry(e, "t12")
	if e.Step("start-all", func() error { return err }) != nil {
		return
	}
	vmBefore := vmPID(h.cfg.VM)
	old := make(chan string, 1)
	e.Step("open-connection", func() error {
		go func() {
			// Through the guest relay, as dockerd: 127.0.0.1:PORT in the VM.
			r, err := v.Exec(bg, fmt.Sprintf("start=$(date +%%s); sleep 20 | nc 127.0.0.1 %d; echo \"exit=$? after_s=$(( $(date +%%s) - start ))\"", portRegistry), time.Minute)
			old <- fmt.Sprintf("%s err=%v", strings.TrimSpace(r.Out()), err)
		}()
		time.Sleep(2 * time.Second)
		return nil
	})
	var killed time.Time
	e.Step("kill-daemon-keep-vm", func() error {
		_, pid := h.held("daemon.lock")
		killed = time.Now()
		return kill9(pid)
	})
	e.Step("start-new-daemon", func() error {
		return h.waitReady(killed, time.Minute)
	})
	// busybox nc does not exit on a FIN while its stdin is open. Thus the test
	// reads the TCP state of the nc socket: 08 = CLOSE_WAIT (FIN received),
	// 01 = ESTABLISHED (no end seen).
	e.Step("old-connection-closed", func() error {
		v2, err := h.vm()
		if err != nil {
			return err
		}
		state := `i=$(readlink /proc/$(pgrep -x nc)/fd/3 | tr -dc 0-9); awk -v i="$i" '$10==i{print $4}' /proc/net/tcp`
		var st string
		for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
			r, err := v2.Exec(bg, state, 10*time.Second)
			if err != nil {
				return err
			}
			if st = strings.TrimSpace(r.Out()); st == "08" {
				e.Measure("old-connection-closed", float64(time.Since(killed).Milliseconds()), "ms")
				e.Log("old connection: CLOSE_WAIT (FIN received) %d ms after the kill", time.Since(killed).Milliseconds())
				return nil
			}
		}
		return fmt.Errorf("old connection: tcp state %q 10 s after the new daemon, want 08 (CLOSE_WAIT)", st)
	})
	e.Step("nc-output", func() error {
		select {
		case s := <-old:
			e.Log("nc: %s", s)
		case <-time.After(30 * time.Second):
			e.Log("nc: no output")
		}
		return nil
	})
	e.Step("new-connection", func() error {
		v2, err := h.vm()
		if err != nil {
			return err
		}
		return x.registryAnswers(e, v2)
	})
	e.Step("verdict", func() error {
		if now := vmPID(h.cfg.VM); now != vmBefore {
			return fmt.Errorf("vm restarted: pid %d -> %d", vmBefore, now)
		}
		e.Log("verdict: the new daemon takes the VM back; msb opens the host socket again for each new guest connection")
		return nil
	})
}
