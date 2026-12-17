package integration

import (
	"context"
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// Docker is experimentation T26: dockerd, a container, docker compose, volumes
// and networks work in the guest. It records the ARM64 limits seen from the
// guest. Docker needs network to install and to pull images (see the T8 limits).
type Docker struct {
	experiment.Info
	vm *lab.VM
}

var _ = experiment.Register(&Docker{Info: experiment.Info{
	ID: "T26", Name: "docker", Domain: "integration",
	Description: "dockerd, a container, docker compose, volumes and networks work in the guest. Record the ARM64 limits.",
}})

var (
	_ experiment.Setuper    = (*Docker)(nil)
	_ experiment.Teardowner = (*Docker)(nil)
)

// Setup starts the guest with the lab default memory and logs the memory the
// guest sees.
func (x *Docker) Setup(e *experiment.E) error {
	v, err := createVM(e, lab.Options{Name: "lb-t26-docker"}) // MemoryMiB 0: tool default
	if err != nil {
		return err
	}
	x.vm = v
	mem, err := v.Memory(context.Background())
	if err != nil {
		e.Warn("guest memory: %v", err)
		return nil
	}
	e.Log("guest memory tool-default total_mib=%d available_mib=%d", mem.TotalMiB, mem.AvailableMiB)
	return nil
}

// Run is the body of T26.
func (x *Docker) Run(e *experiment.E) {
	runChain(e, []namedStep{
		{"start-guest", func() error { return x.startGuest(e) }},
		{"start-dockerd", func() error { return x.startDockerd(e) }},
		{"run-container", func() error { return x.runContainer(e) }},
		{"test-compose", func() error { return x.testCompose(e) }},
		{"test-volumes-networks", func() error { return x.testVolumesNetworks(e) }},
	})
}

// startGuest checks that the guest answers and logs its architecture.
func (x *Docker) startGuest(e *experiment.E) error {
	out, err := guestRun(x.vm, cmdTimeout, "uname -m && cat /etc/alpine-release")
	if err != nil {
		return err
	}
	e.Log("guest arch and release: %s", strings.ReplaceAll(out, "\n", " "))
	return nil
}

// startDockerd installs docker, starts dockerd in the background, and waits
// until docker info answers. It logs the ARM64 limits: cgroups, capabilities,
// and the storage driver.
func (x *Docker) startDockerd(e *experiment.E) error {
	if err := apkAdd(x.vm, "docker"); err != nil {
		return err
	}
	// Same limit as microsandbox: overlay on overlay is refused by the kernel, so
	// /var/lib/docker goes on a tmpfs (a valid upper layer; images live in memory).
	if _, err := guestRun(x.vm, cmdTimeout, "mkdir -p /var/lib/docker && (mountpoint -q /var/lib/docker || mount -t tmpfs -o size=256m tmpfs /var/lib/docker)"); err != nil {
		return fmt.Errorf("docker storage tmpfs: %w", err)
	}
	start := time.Now()
	out, err := guestRun(x.vm, 3*time.Minute, `nohup dockerd >/tmp/dockerd.log 2>&1 </dev/null & i=0; `+
		`until docker info >/dev/null 2>&1; do i=$((i+1)); `+
		`if [ $i -gt 120 ]; then tail -20 /tmp/dockerd.log; exit 1; fi; sleep 1; done; `+
		`docker info --format 'driver={{.Driver}} cgroup={{.CgroupVersion}} cgroupdriver={{.CgroupDriver}}'`)
	if err != nil {
		return fmt.Errorf("dockerd: %w", err)
	}
	e.Measure("dockerd-start-ms", float64(time.Since(start).Milliseconds()), "ms")
	e.Log("dockerd ready %s", out)
	lim, err := guestRun(x.vm, cmdTimeout, "uname -m; grep CapEff /proc/self/status; "+
		"grep -i 'cgroup\\|warn\\|error' /tmp/dockerd.log | tail -5")
	e.Log("arm64 limits err=%v %s", err, strings.ReplaceAll(lim, "\n", " | "))
	return nil
}

// runContainer runs one container from the alpine image.
func (x *Docker) runContainer(e *experiment.E) error {
	out, err := guestRun(x.vm, 3*time.Minute, "docker run --rm alpine echo container-ok")
	ok := err == nil && strings.Contains(out, "container-ok")
	measureBool(e, "container-ok", ok)
	if !ok {
		return fmt.Errorf("container: %v %s", err, out)
	}
	return nil
}

// testCompose installs docker compose and runs a one-service project.
func (x *Docker) testCompose(e *experiment.E) error {
	if err := apkAdd(x.vm, "docker-cli-compose"); err != nil {
		return err
	}
	cmd := `mkdir -p /tmp/lbt26 && printf 'services:\n  hello:\n    image: alpine\n    command: echo compose-ok\n' > /tmp/lbt26/compose.yaml && ` +
		`docker compose -p lbt26 -f /tmp/lbt26/compose.yaml up --abort-on-container-exit --exit-code-from hello; rc=$?; ` +
		`docker compose -p lbt26 -f /tmp/lbt26/compose.yaml down -v >/dev/null 2>&1; exit $rc`
	out, err := guestRun(x.vm, 5*time.Minute, cmd)
	ok := err == nil && strings.Contains(out, "compose-ok")
	measureBool(e, "compose-ok", ok)
	if !ok {
		return fmt.Errorf("compose: %v %s", err, out)
	}
	return nil
}

// testVolumesNetworks writes a file in a named volume and reads it back from a
// second container, then pings a container by name on a user network. Both
// results are measured; the step fails if either one fails.
func (x *Docker) testVolumesNetworks(e *experiment.E) error {
	volCmd := `docker volume create lbt26vol >/dev/null && ` +
		`docker run --rm -v lbt26vol:/data alpine sh -c 'echo vol-ok > /data/f' && ` +
		`docker run --rm -v lbt26vol:/data alpine cat /data/f`
	out, err := guestRun(x.vm, 3*time.Minute, volCmd)
	volOK := err == nil && strings.Contains(out, "vol-ok")
	measureBool(e, "volumes-ok", volOK)

	netCmd := `docker network create lbt26net >/dev/null && ` +
		`docker run -d --rm --name lbt26srv --network lbt26net alpine sleep 120 >/dev/null && ` +
		`docker run --rm --network lbt26net alpine ping -c 1 lbt26srv`
	_, err = guestRun(x.vm, 3*time.Minute, netCmd)
	netOK := err == nil
	measureBool(e, "networks-ok", netOK)
	if !volOK || !netOK {
		return fmt.Errorf("volumes-ok=%t networks-ok=%t: %v", volOK, netOK, err)
	}
	return nil
}

// Teardown deletes the micro-VMs of T26.
func (x *Docker) Teardown(e *experiment.E) {
	deleteVM(e, x.vm)
	cleanupPrefix(e, "lb-t26-")
}
