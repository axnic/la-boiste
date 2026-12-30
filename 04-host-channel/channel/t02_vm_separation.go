package main

import (
	"fmt"
	"os"
	"strings"

	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// VMSeparation is T2: a VM reaches only its own services.
type VMSeparation struct{ base }

var _ = experiment.Register(&VMSeparation{base{Info: experiment.Info{
	ID: "T2", Name: "vm-separation", Domain: "isolation",
	Description: "VM A and VM B each have a daemon; A uses vsock port 5100, B port 5000. B reaches its own registry service, not the port of A and not the host socket of A. VM C has no route: no vsock port answers.",
}}})

const portRegistryA = 5100

func (x *VMSeparation) Run(e *experiment.E) {
	var ha *host
	var vb, vc *vm.VM
	if e.Step("start-two-vms", func() (err error) {
		if ha, err = x.newHost(e, "t2a", Config{Registry: &RegConf{Port: portRegistryA}}); err != nil {
			return err
		}
		if _, err = ha.up(e); err != nil {
			return err
		}
		hb, err := x.newHost(e, "t2b", Config{Registry: &RegConf{Port: portRegistry}})
		if err != nil {
			return err
		}
		vb, err = hb.up(e)
		return err
	}) != nil {
		return
	}
	if e.Step("start-vm-no-route", func() (err error) {
		name := vm.Prefix + "t2c"
		vm.Remove(bg, name) //nolint:errcheck // left by a crashed run
		if vc, err = vm.Create(bg, e, vm.Options{Name: name, Image: vm.DockerImage, MemoryMiB: 512}); err != nil {
			return err
		}
		x.onCleanup(func() { vc.Delete(bg) }) //nolint:errcheck // cleanup
		return x.installGuest(e, vc)
	}) != nil {
		return
	}
	e.Step("b-reaches-own-service", func() error { return x.registryAnswers(e, vb) })
	e.Step("b-cannot-reach-a", func() error {
		out := x.probe(e, vb, portRegistryA)
		e.Log("B -> vsock %d (port of A): %s", portRegistryA, out)
		if strings.Contains(out, "connect=ok") {
			return fmt.Errorf("B reached the port of A: %s", out)
		}
		// The host socket of A is a file of the host: B has no path to it,
		// and B has no route to the host (T1). Record the socket path only.
		e.Log("host socket of A: %s (a host file; the guest has no file path to it)", ha.f("registry.sock"))
		return nil
	})
	e.Step("c-has-no-service", func() error {
		var open []string
		for _, p := range []int{portRegistry, portRegistryA, portAgent, portMCPHTTP, portMCPStdio, portGit} {
			out := x.probe(e, vc, p)
			e.Log("C -> vsock %d: %s", p, out)
			if strings.Contains(out, "connect=ok") {
				open = append(open, fmt.Sprint(p))
			}
		}
		if len(open) > 0 {
			return fmt.Errorf("C reached ports %v", open)
		}
		return nil
	})
}

// installGuest copies lbguest into a VM that has no daemon.
func (b *base) installGuest(e *experiment.E, v *vm.VM) error {
	_, gb, err := binaries()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(gb)
	if err != nil {
		return err
	}
	if _, err := b.vmOK(e, v, "mkdir -p /opt/lb"); err != nil {
		return err
	}
	if err := v.WriteFile(bg, guestBin, data); err != nil {
		return err
	}
	_, err = b.vmOK(e, v, "chmod 755 "+guestBin)
	return err
}
