package helpers

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"

	microsandbox "la-boiste/experimentations/microsandbox/lab"
	experiment "la-boiste/experimentations/sdk"
)

// How an archive reaches each tool (investigated with msb 0.8.5):
//
//   - microsandbox: the CLI has `msb load -i <tar> -t <ref>`, which imports a
//     docker/OCI archive into the local image cache under <ref>. The Go SDK has no
//     load call (it only has WithImage(ref) and ImageArchiveOCI constants for
//     snapshots), so the load goes through the CLI; the sandbox is then created
//     with Image: <ref> through the lab (SDK). Gap: needs the msb binary in PATH;
//     whether WithImage(ref) uses the cached ref without contacting a registry
//     is checked by T5 at run time.

// ErrNoBinary says a CLI the load path needs is not in PATH.
var ErrNoBinary = errors.New("binary not found in PATH")

// MicrosandboxLoadAndRun loads tar into the microsandbox image cache as ref,
// starts a micro-VM named vmName (prefix lb-b-) from it, runs each command with
// sh -c and returns the combined outputs in order. The VM is always deleted.
func MicrosandboxLoadAndRun(e *experiment.E, tar, ref, vmName string, cmds ...string) ([]string, error) {
	if _, err := exec.LookPath("msb"); err != nil {
		return nil, fmt.Errorf("msb: %w", ErrNoBinary)
	}
	if _, err := e.Exec("msb-load", "msb", "load", "-i", tar, "-t", ref); err != nil {
		return nil, fmt.Errorf("msb load: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	vm, err := microsandbox.Create(ctx, e, microsandbox.Options{Name: vmName, Image: ref})
	if err != nil {
		return nil, fmt.Errorf("create vm from loaded image: %w", err)
	}
	defer vm.Delete(context.Background())
	var outs []string
	for _, c := range cmds {
		r, err := vm.Exec(ctx, c, time.Minute)
		if err != nil {
			return outs, err
		}
		if r.ExitCode != 0 {
			return outs, fmt.Errorf("%q exit %d: %s", c, r.ExitCode, r.Output())
		}
		outs = append(outs, r.Output())
	}
	return outs, nil
}

// MicrosandboxRemoveImage removes a ref loaded by MicrosandboxLoadAndRun
// from the microsandbox image cache. Errors are ignored: cleanup only.
func MicrosandboxRemoveImage(e *experiment.E, ref string) {
	e.Exec("msb-image-rm", "msb", "image", "rm", "-f", ref) //nolint:errcheck
}
