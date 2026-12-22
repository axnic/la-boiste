package main

import (
	"fmt"
	"net"
	"os"
	"path/filepath"

	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// NoListenerAtBoot is T13: what the guest sees when no host socket listens.
type NoListenerAtBoot struct{ base }

var _ = experiment.Register(&NoListenerAtBoot{base{Info: experiment.Info{
	ID: "T13", Name: "no-listener-at-boot", Domain: "lifecycle",
	Description: "Observation. A VM boots with a vsock route whose host socket does not exist. Record whether msb refuses to start, what a guest connect gets, and what it gets once the host socket listens.",
}}})

func (x *NoListenerAtBoot) Run(e *experiment.E) {
	dir, err := os.MkdirTemp("", "lb-hc-t13-")
	if err != nil {
		e.Step("state-dir", func() error { return err })
		return
	}
	x.onCleanup(func() { os.RemoveAll(dir) })
	sock := filepath.Join(dir, "late.sock")
	var v *vm.VM
	if e.Step("boot-with-no-listener", func() (err error) {
		name := vm.Prefix + "t13"
		vm.Remove(bg, name) //nolint:errcheck // left by a crashed run
		v, err = vm.Create(bg, e, vm.Options{Name: name, Image: vm.DockerImage, MemoryMiB: 512, Routes: []vm.Route{{HostSocket: sock, Port: portRegistry}}})
		if err != nil {
			return err
		}
		x.onCleanup(func() { v.Delete(bg) }) //nolint:errcheck // cleanup
		e.Log("msb-start-error: none, the VM starts with a missing host socket")
		return x.installGuest(e, v)
	}) != nil {
		return
	}
	e.Step("guest-connect", func() error {
		e.Log("no listener: %s", x.probe(e, v, portRegistry))
		return nil
	})
	e.Step("listener-appears", func() error {
		ln, err := net.Listen("unix", sock)
		if err != nil {
			return err
		}
		x.onCleanup(func() { ln.Close() })
		go func() {
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				fmt.Fprint(c, "HTTP/1.0 200 late\r\n\r\n")
				c.Close()
			}
		}()
		out := x.probe(e, v, portRegistry)
		e.Log("listener up: %s", out)
		if !contains(out, "read=data") {
			return fmt.Errorf("no answer once the host socket listens: %s", out)
		}
		return nil
	})
}
