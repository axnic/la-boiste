package integration

import (
	"fmt"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// NoHostKey is experimentation T23: the guest holds only the keys created in the
// guest, and none of the private keys of the Mac.
type NoHostKey struct {
	experiment.Info
	vm *lab.VM
}

var _ = experiment.Register(&NoHostKey{Info: experiment.Info{
	ID: "T23", Name: "no-host-key", Domain: "integration",
	Description: "The guest contains only keys created in the guest, and no private key of the host.",
}})

// Compile-time checks: a typo in Setup or Teardown would otherwise be ignored.
var (
	_ experiment.Setuper    = (*NoHostKey)(nil)
	_ experiment.Teardowner = (*NoHostKey)(nil)
)

// Setup starts the micro-VM of the test. The host keys are never copied into it.
func (x *NoHostKey) Setup(e *experiment.E) error {
	vm, err := startVM(e, lab.Options{Name: "lb-t23-guest"})
	if err != nil {
		return fmt.Errorf("start guest: %w", err)
	}
	x.vm = vm
	return nil
}

// Run is the body of T23.
func (x *NoHostKey) Run(e *experiment.E) {
	c := &chain{e: e}

	c.Step("create-signing-key", func() error {
		if err := apkAdd(x.vm, "openssh-keygen"); err != nil {
			return err
		}
		pub, err := guestSigningKey(x.vm, guestKeyPath)
		if err != nil {
			return err
		}
		e.Log("signing key created in guest path=%s public=%s", guestKeyPath, pub)
		return nil
	})

	c.Step("check-no-host-key", func() error {
		hostKeys, err := hostPrivateKeys(e)
		if err != nil {
			return err
		}
		e.Log("host private keys found=%d", len(hostKeys))
		files, err := guestKeyFiles(x.vm)
		if err != nil {
			return err
		}
		matches := 0
		for _, f := range files {
			if f.Fingerprint == "" {
				e.Warn("guest key fingerprint unknown path=%s", f.Path)
				continue
			}
			e.Log("guest key path=%s fingerprint=%s", f.Path, f.Fingerprint)
			if path, hit := hostKeys[f.Fingerprint]; hit {
				matches++
				e.Warn("host private key in guest host=%s guest=%s", path, f.Path)
			}
		}
		e.Measure("host-keys-in-guest", float64(matches), "count")
		e.Measure("guest-keys", float64(len(files)), "count")
		if matches > 0 {
			return fmt.Errorf("%d host private key(s) found in the guest", matches)
		}
		if len(files) == 0 {
			return errNoGuestKey
		}
		return nil
	})
}

// Teardown removes the micro-VM, after any outcome.
func (x *NoHostKey) Teardown(e *experiment.E) {
	teardownVMs(e, "lb-t23-")
}
