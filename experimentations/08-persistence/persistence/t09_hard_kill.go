package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"la-boiste/experimentations/persistence/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

// HardKill is T9: a hard kill of the VM with writes on disk volumes.
type HardKill struct{ base }

var _ = experiment.Register(&HardKill{base{Info: experiment.Info{
	ID: "T9", Name: "hard-kill", Domain: "crash",
	Description: "Docker storage on disk volumes, alpine pulled then sync (older data is flushed, as the kernel writeback does in 30 s). A loop writes numbered 9-byte records, with no sync, on a disk volume (1G). The VM is killed (SDK Kill), removed and created again with the same volumes: the ext4 volumes mount (kernel messages recorded), dockerd starts with overlayfs, alpine runs. The records lost are recorded, not checked. Negative control of the clean stop: alpine removed and pulled again, the VM killed at once with no sync, created again: the state of the docker cache is recorded (an observation: the corruption is not deterministic).",
}}})

func (x *HardKill) Run(e *experiment.E) {
	x.dropVolumes("t9-docker", "t9-data")
	var ref string
	if e.Step("image", func() (err error) { ref, err = x.image(e, "docker", "a"); return }) != nil {
		return
	}
	v := diskVols("t9")
	v["/data"] = spec.Volume{Named: "t9-data", Kind: "disk", Size: "1G"}
	sb := sbSpec{name: "t9", engine: "docker", image: ref, vols: v}
	var env *engineEnv
	if e.Step("start-docker", func() (err error) {
		if env, err = x.start(e, sb); err != nil {
			return err
		}
		return agentOK(e, env, "docker pull "+hubRef)
	}) != nil {
		return
	}
	if e.Step("sync-old-data", func() error { return root(e, env, "sync") }) != nil {
		return
	}
	var written int
	if e.Step("write-loop", func() error {
		if err := env.v.Spawn(bg, `i=0; while :; do printf '%08d\n' $i >> /data/loop; i=$((i+1)); done`); err != nil {
			return err
		}
		time.Sleep(3 * time.Second)
		r, err := sh(e, env, "tail -n 1 /data/loop", 30*time.Second)
		if err := ok(r, err); err != nil {
			return err
		}
		written, err = strconv.Atoi(strings.TrimSpace(r.Stdout))
		e.Log("last record written before the kill (seen in the VM): %d", written)
		return err
	}) != nil {
		return
	}
	if e.Step("kill-vm", func() error { return env.v.Kill(bg) }) != nil {
		return
	}
	if e.Step("start-again", func() (err error) {
		env.close()
		env, err = x.start(e, sb)
		return err
	}) != nil {
		return
	}
	e.Step("volume-mounts", func() error {
		r, err := sh(e, env, "grep -E ' /data | /var/lib/docker ' /proc/mounts; dmesg 2>/dev/null | grep -i ext4 | tail -n 10", time.Minute)
		if err := ok(r, err); err != nil {
			return err
		}
		if strings.Count(r.Stdout, " ext4 ") < 2 {
			return fmt.Errorf("the 2 ext4 volumes are not mounted: %s", trunc(r.Stdout, 600))
		}
		return nil
	})
	e.Step("dockerd-starts", func() error { return wantDriver(e, env, "overlayfs") })
	e.Step("cache-usable", func() error {
		return agentOK(e, env, "docker image inspect "+hubRef+" --format '{{.Id}}' && docker run --rm "+hubRef+" echo lb-run-ok")
	})
	e.Step("record-data-lost", func() error {
		r, err := sh(e, env, "if [ -e /data/loop ]; then tail -n 1 /data/loop; wc -c < /data/loop; else echo none; fi", 30*time.Second)
		if err := ok(r, err); err != nil {
			return err
		}
		f := strings.Fields(r.Stdout)
		last, size := -1, "0"
		if len(f) == 2 {
			last, _ = strconv.Atoi(f[0])
			size = f[1]
		}
		lost := written - last
		e.Log("after the kill: file exists=%v, last record %d (%s bytes); records lost at least %d (%d bytes): the loop also ran until the kill", len(f) == 2, last, size, lost, lost*9)
		e.Measure("loop-file-survives", b2f(len(f) == 2), "bool")
		e.Measure("records-lost-min", float64(lost), "records")
		return nil
	})
	// Negative control of the clean stop (RESULT section 2, defect 2): a pull,
	// then a kill with no engine stop and no sync. A record: the loss depends
	// on the writeback timing, so the step does not fail on a broken cache.
	if e.Step("unsynced-pull-kill", func() error {
		if err := agentOK(e, env, "docker rmi "+hubRef+" && docker pull "+hubRef); err != nil {
			return err
		}
		if err := env.v.Kill(bg); err != nil {
			return err
		}
		env.close()
		var err error
		env, err = x.start(e, sb)
		return err
	}) != nil {
		return
	}
	e.Step("unsynced-cache-state", func() error {
		r, err := asAgent(e, env, "docker image inspect "+hubRef+" --format '{{.Id}}' && docker run --rm "+hubRef+" echo lb-run-ok", 5*time.Minute)
		if err != nil {
			return err
		}
		works := r.Code == 0 && strings.Contains(r.Stdout, "lb-run-ok")
		e.Measure("unsynced-kill-cache-works", b2f(works), "bool")
		e.Log("record: after a pull and a kill with no sync, the cache works: %v (exit %d): %s", works, r.Code, trunc(mask(r.Out()), 800))
		return nil
	})
}
