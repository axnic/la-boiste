package memory

import (
	"context"
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"

	memtouchbuild "la-boiste/experimentations/internal/memtouch/build"
	"la-boiste/experimentations/microsandbox/lab"
)

// The guest memory is touched by real processes: internal/memtouch allocates
// heap (make + one write per page) and stack (deep recursion writing its
// frames), so the memory is resident process memory, not page cache of a tmpfs.
// Every process writes its output in guestOutDir; "ready" and "released" lines
// tell the host when to measure.

const (
	memtouchGuest = "/usr/local/bin/memtouch"
	guestOutDir   = "/tmp/lb"
)

// installMemtouch builds memtouch on the host (once per run) and copies it into the guest.
func installMemtouch(e *experiment.E, vm *lab.VM) error {
	bin, err := memtouchbuild.Binary(e)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return vm.CopyIn(ctx, bin, memtouchGuest, 0o755)
}

// startToucher starts, in the background, a memtouch process that holds heapMiB
// of heap and stackMiB of stack. Its output goes to guestOutDir/<tag>.out. If
// gate is not empty, the process waits for that file to exist before it
// allocates. The pipe from sleep keeps its stdin open (it exits on EOF).
func startToucher(vm *lab.VM, tag string, heapMiB, stackMiB int, gate string) error {
	cmd := fmt.Sprintf(`mkdir -p %[1]s && nohup sh -c '%[2]ssleep 86400 | %[3]s --heap %[4]d --stack %[5]d --hold' >%[1]s/%[6]s.out 2>&1 </dev/null &`,
		guestOutDir, gateWait(gate), memtouchGuest, heapMiB, stackMiB, tag)
	_, err := guestSh(vm, cmd, 30*time.Second)
	return err
}

// gateWait returns the shell prefix that waits for the file gate.
func gateWait(gate string) string {
	if gate == "" {
		return ""
	}
	return fmt.Sprintf("while [ ! -f %s ]; do sleep 0.2; done; ", gate)
}

// waitLines waits until n lines starting with word exist in the outputs of the
// memtouch processes (word is "ready" or "released").
func waitLines(vm *lab.VM, word string, n int, timeout time.Duration) error {
	cmd := fmt.Sprintf(`for i in $(seq %d); do [ "$(cat %s/*.out 2>/dev/null | grep -c '^%s')" -ge %d ] && exit 0; sleep 1; done; cat %s/*.out; exit 1`,
		int(timeout.Seconds()), guestOutDir, word, n, guestOutDir)
	if _, err := guestSh(vm, cmd, timeout+30*time.Second); err != nil {
		return fmt.Errorf("wait for %d %q line(s): %w", n, word, err)
	}
	return nil
}

// touch holds heapMiB of heap and stackMiB of stack in a new guest process and
// returns when its memory is resident. started is the number of processes
// started so far in this micro-VM, this one included.
func touch(vm *lab.VM, tag string, heapMiB, stackMiB, started int) error {
	if err := startToucher(vm, tag, heapMiB, stackMiB, ""); err != nil {
		return err
	}
	return waitLines(vm, "ready", started, 5*time.Minute)
}

// releaseAll asks every memtouch process (SIGUSR1) to free its heap and waits
// for n "released" lines. The stack of a process stays until it ends.
func releaseAll(vm *lab.VM, n int) error {
	if _, err := guestSh(vm, "pkill -USR1 memtouch", 30*time.Second); err != nil {
		return err
	}
	return waitLines(vm, "released", n, 2*time.Minute)
}
