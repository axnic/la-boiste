package integration

import (
	"context"
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// dockerdTimeout bounds the wait for dockerd to answer.
const dockerdTimeout = 60 * time.Second

// dockerCgroupCmd mounts cgroup v2 when the guest has none, then lists the
// controllers, so that the log shows which cgroup setup dockerd got.
const dockerCgroupCmd = `mkdir -p /sys/fs/cgroup; mountpoint -q /sys/fs/cgroup || mount -t cgroup2 none /sys/fs/cgroup; cat /sys/fs/cgroup/cgroup.controllers`

// dockerStorageCmd mounts a tmpfs on /var/lib/docker. The guest root is itself
// an overlay, and the kernel refuses an overlay mount (the containerd overlayfs
// snapshotter) whose upper layer sits on another overlay: "invalid argument".
// A tmpfs is a valid upper layer; the images then live in guest memory.
const dockerStorageCmd = `mkdir -p /var/lib/docker && mount -t tmpfs -o size=256m tmpfs /var/lib/docker; findmnt -no FSTYPE / 2>/dev/null || grep ' / ' /proc/mounts`

// composeCmd runs a minimal compose project (one service that prints compose-ok).
const composeCmd = `mkdir -p /c && printf 'services:\n  a:\n    image: alpine\n    command: echo compose-ok\n' > /c/compose.yml && docker compose -f /c/compose.yml up --abort-on-container-exit --exit-code-from a 2>&1; rc=$?; docker compose -f /c/compose.yml down >/dev/null 2>&1; exit $rc`

// volumeCmd writes in a named volume from one container and reads it from another.
const volumeCmd = `docker volume create lbv >/dev/null && docker run --rm -v lbv:/data alpine sh -c 'echo vol-ok > /data/f' && docker run --rm -v lbv:/data alpine cat /data/f; rc=$?; docker volume rm -f lbv >/dev/null 2>&1; exit $rc`

// networkCmd resolves a container by name on a user-defined network (embedded DNS).
const networkCmd = `docker network create lbn >/dev/null && docker run -d --rm --name lbsrv --network lbn alpine sleep 60 >/dev/null && docker run --rm --network lbn alpine nslookup lbsrv; rc=$?; docker rm -f lbsrv >/dev/null 2>&1; docker network rm lbn >/dev/null 2>&1; exit $rc`

// Docker is experimentation T26: dockerd, a container, docker compose, a volume
// and a network in the guest, with the ARM64 limits recorded in the log.
type Docker struct {
	experiment.Info
	vm *lab.VM
}

var _ = experiment.Register(&Docker{Info: experiment.Info{
	ID: "T26", Name: "docker", Domain: "integration",
	Description: "dockerd, a container, docker compose, volumes and networks work in the guest. Record the ARM64 limits.",
}})

// Compile-time checks: a typo in Setup or Teardown would otherwise be ignored.
var (
	_ experiment.Setuper    = (*Docker)(nil)
	_ experiment.Teardowner = (*Docker)(nil)
)

// Setup starts the guest with the default memory of the lab, and logs that value.
func (x *Docker) Setup(e *experiment.E) error {
	vm, err := startVM(e, lab.Options{Name: "lb-t26-guest"})
	if err != nil {
		return fmt.Errorf("start guest: %w", err)
	}
	x.vm = vm
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	if mem, err := vm.Memory(ctx); err != nil {
		e.Warn("guest memory unknown err=%v", err)
	} else {
		e.Log("guest memory (lab default) total_mib=%d available_mib=%d", mem.TotalMiB, mem.AvailableMiB)
	}
	return nil
}

// Run is the body of T26.
func (x *Docker) Run(e *experiment.E) {
	c := &chain{e: e}

	c.Step("start-guest", func() error {
		out, err := guestOK(x.vm, "uname -m; grep MemTotal /proc/meminfo", cmdTimeout)
		e.Log("guest arch and memory: %s", strings.ReplaceAll(strings.TrimSpace(out), "\n", " | "))
		return err
	})

	c.Step("start-dockerd", func() error {
		if err := apkAdd(x.vm, "docker", "docker-cli-compose", "iptables", "ip6tables"); err != nil {
			return err
		}
		cg, err := guestOK(x.vm, dockerCgroupCmd, cmdTimeout)
		if err != nil {
			return fmt.Errorf("cgroup mount: %w", err)
		}
		e.Log("cgroup v2 controllers: %s", strings.ReplaceAll(strings.TrimSpace(cg), "\n", " "))
		fs, err := guestOK(x.vm, dockerStorageCmd, cmdTimeout)
		if err != nil {
			return fmt.Errorf("docker storage mount: %w", err)
		}
		e.Log("guest root fs=%s: /var/lib/docker is a tmpfs (overlay on overlay refused)", strings.TrimSpace(fs))
		start := time.Now()
		if _, err := guestOK(x.vm, "(dockerd > /var/log/dockerd.log 2>&1 &)", cmdTimeout); err != nil {
			return fmt.Errorf("launch dockerd: %w", err)
		}
		for !dockerUp(x.vm) {
			if time.Since(start) >= dockerdTimeout {
				return fmt.Errorf("dockerd not up after %s: %s", dockerdTimeout, dockerdLog(x.vm))
			}
			time.Sleep(time.Second)
		}
		e.Measure("dockerd-start-ms", float64(time.Since(start).Milliseconds()), "ms")
		info, err := guestOK(x.vm, "docker info --format 'driver={{.Driver}} cgroupdriver={{.CgroupDriver}} cgroupversion={{.CgroupVersion}} security={{.SecurityOptions}}'", cmdTimeout)
		if err != nil {
			return fmt.Errorf("docker info: %w", err)
		}
		e.Log("docker info %s privileged=false (no --privileged flag used)", strings.TrimSpace(info))
		return nil
	})

	c.Step("run-container", func() error {
		out, err := guestOK(x.vm, "docker run --rm alpine echo container-ok", pkgTimeout)
		ok := err == nil && strings.Contains(out, "container-ok")
		e.Measure("container-ok", b2f(ok), "bool")
		if !ok {
			return fmt.Errorf("docker run: %v out=%q", err, strings.TrimSpace(out))
		}
		return nil
	})

	c.Step("test-compose", func() error {
		out, err := guestOK(x.vm, composeCmd, pkgTimeout)
		ok := err == nil && strings.Contains(out, "compose-ok")
		e.Measure("compose-ok", b2f(ok), "bool")
		if !ok {
			return fmt.Errorf("docker compose: %v out=%q", err, strings.TrimSpace(out))
		}
		return nil
	})

	c.Step("test-volumes-networks", func() error {
		vout, verr := guestOK(x.vm, volumeCmd, cmdTimeout)
		volOK := verr == nil && strings.Contains(vout, "vol-ok")
		e.Measure("volumes-ok", b2f(volOK), "bool")
		nout, nerr := guestOK(x.vm, networkCmd, cmdTimeout)
		netOK := nerr == nil && strings.Contains(nout, "lbsrv")
		e.Measure("networks-ok", b2f(netOK), "bool")
		e.Log("volume: %s | network: %s", strings.TrimSpace(vout), strings.TrimSpace(nout))
		if !volOK || !netOK {
			return fmt.Errorf("volume ok=%v (%v), network ok=%v (%v)", volOK, verr, netOK, nerr)
		}
		return nil
	})
}

// Teardown removes the micro-VM, after any outcome.
func (x *Docker) Teardown(e *experiment.E) {
	teardownVMs(e, "lb-t26-")
}

// dockerUp reports whether dockerd answers in the guest.
func dockerUp(vm *lab.VM) bool {
	r, err := vm.Exec(context.Background(), "docker info >/dev/null 2>&1", 20*time.Second)
	return err == nil && r.ExitCode == 0
}

// dockerdLog returns the last lines of the dockerd log, for a failure message.
func dockerdLog(vm *lab.VM) string {
	r, err := vm.Exec(context.Background(), "tail -n 15 /var/log/dockerd.log | cut -c1-300", 20*time.Second)
	if err != nil {
		return fmt.Sprintf("no log (%v)", err)
	}
	return strings.TrimSpace(r.Output())
}
