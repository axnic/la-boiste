package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// Up is T2: the sandbox of the template starts, and its cost is measured
// (step 1 of the PRD plan asks for the start time and the idle RAM).
type Up struct{ base }

var _ = experiment.Register(&Up{base{Info: experiment.Info{
	ID: "T2", Name: "up-and-measure", Domain: "ssh",
	Description: "Host fixtures (test SSH agent, Git forge, SSH login key, MCP VM), build of the template image (BuildKit), then lbhost up: keeper, daemon, VM with the declared volumes, domains and vsock routes, dockerd on the disk volume. Measures: build time, up time, idle RAM in the VM and on the host after 30 s.",
	DependsOn:   []string{"T1"},
}}})

func (x *Up) Run(e *experiment.E) {
	if e.Step("host-fixtures", func() error { return W.fixtures(e) }) != nil {
		return
	}
	if e.Step("build-image", func() error { return buildImage(e, W.sb, W.cfg.Image) }) != nil {
		return
	}
	if e.Step("lbhost-up", func() error {
		_, d, err := W.up(e)
		if err == nil {
			e.Measure("up-ms", float64(d.Milliseconds()), "ms")
		}
		return err
	}) != nil {
		return
	}
	v, err := W.vm()
	if err != nil {
		e.Step("vm", func() error { return err })
		return
	}
	e.Step("declared-volumes-mounted", func() error {
		out, err := rootOK(e, v, "cat /proc/mounts")
		if err != nil {
			return err
		}
		for _, m := range W.cfg.Mounts {
			if !strings.Contains(out, " "+m.Guest+" ") {
				return fmt.Errorf("%s is not a mount point", m.Guest)
			}
		}
		return nil
	})
	e.Step("resources-applied", func() error {
		out, err := rootOK(e, v, "nproc; awk '/MemTotal/ {print $2}' /proc/meminfo")
		if err != nil {
			return err
		}
		f := strings.Fields(out)
		if len(f) != 2 || f[0] != "2" {
			return fmt.Errorf("nproc/memtotal: %q, want 2 CPUs", out)
		}
		kib, _ := strconv.Atoi(f[1])
		e.Measure("vm-memtotal-kib", float64(kib), "KiB")
		if kib < 2800*1024 {
			return fmt.Errorf("MemTotal %d KiB, want about 3 GiB", kib)
		}
		return nil
	})
	e.Step("dockerd-on-disk-volume", func() error {
		out, err := rootOK(e, v, "docker info --format '{{.Driver}} {{.DockerRootDir}}'")
		if err == nil && !strings.HasPrefix(out, "overlayfs /var/lib/docker") && !strings.HasPrefix(out, "overlay2 /var/lib/docker") {
			err = fmt.Errorf("docker storage %q", out)
		}
		return err
	})
	e.Step("idle-memory", func() error {
		time.Sleep(30 * time.Second)
		out, err := rootOK(e, v, "awk '/MemTotal/ {t=$2} /MemAvailable/ {a=$2} END {print t-a}' /proc/meminfo")
		if err != nil {
			return err
		}
		used, _ := strconv.Atoi(strings.TrimSpace(out))
		e.Measure("vm-used-kib-idle", float64(used), "KiB")
		if pid := vmPID(agentVM); pid > 0 {
			e.Measure("host-vm-rss-kib-idle", float64(rssKiB(pid)), "KiB")
		} else {
			e.Warn("no host process found for %s", agentVM)
		}
		return nil
	})
	// Versions of the run (records, not checks).
	if out, err := exec.Command("msb", "--version").CombinedOutput(); err == nil {
		e.Log("version msb: %s", trunc(string(out), 200))
	} else {
		e.Warn("version msb: %v", err)
	}
	if out, err := rootOK(e, v, "docker --version"); err == nil {
		e.Log("version docker in the image: %s", trunc(out, 200))
	}
}
