package main

import (
	"fmt"
	"syscall"
	"time"

	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// servicesBackWithin polls the registry route until the proxy answers again.
func (b *base) servicesBackWithin(e *experiment.E, h *host, since time.Time, limit time.Duration) (time.Duration, error) {
	_, err := waitUntil(limit, 200*time.Millisecond, func() error {
		v, err := h.vm()
		if err != nil {
			return err
		}
		defer v.Close()
		if !v.Running(bg) {
			return fmt.Errorf("vm not running")
		}
		r, err := v.Exec(bg, fmt.Sprintf("%s vsock-probe %d", guestBin, portRegistry), 10*time.Second)
		if err != nil {
			return err
		}
		if !containsAll(r.Out(), `read=data first="HTTP/`) {
			return fmt.Errorf("%s", r.Out())
		}
		return nil
	})
	return time.Since(since), err
}

func containsAll(s string, subs ...string) bool {
	for _, x := range subs {
		if !contains(s, x) {
			return false
		}
	}
	return true
}

func contains(s, sub string) bool { return len(sub) == 0 || (len(s) >= len(sub) && index(s, sub) >= 0) }

func index(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func kill9(pid int) error {
	if pid <= 0 {
		return fmt.Errorf("no pid")
	}
	return syscall.Kill(pid, syscall.SIGKILL)
}

// upRegistry starts a host with only the registry service (Docker Hub).
func (b *base) upRegistry(e *experiment.E, tag string) (*host, *vm.VM, error) {
	h, err := b.newHost(e, tag, Config{Registry: &RegConf{Port: portRegistry}})
	if err != nil {
		return nil, nil, err
	}
	v, err := h.up(e)
	return h, v, err
}
