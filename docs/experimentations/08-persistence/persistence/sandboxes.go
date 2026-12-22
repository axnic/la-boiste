package main

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"la-boiste/experimentations/persistence/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

// start starts a sandbox; the teardown of the test removes it (not its named
// volumes).
func (b *base) start(e *experiment.E, sb sbSpec) (*engineEnv, error) {
	env, err := startEnv(e, sb)
	if env != nil {
		b.onCleanup(env.close)
	}
	return env, err
}

// rebuild stops the sandbox cleanly and removes it (not the named volumes)
// and starts it again from image ref: a new instance, a new proxy token and a
// new CA. A failed clean stop fails the rebuild. With disk volumes, the new
// kernel must not replay an ext4 journal: a replay means that the stop did
// not unmount the volumes cleanly.
func (b *base) rebuild(e *experiment.E, old *engineEnv, sb sbSpec, ref string) (*engineEnv, error) {
	if err := old.shutdown(e); err != nil {
		return nil, err
	}
	sb.image = ref
	env, err := b.start(e, sb)
	if err != nil {
		return env, err
	}
	for _, v := range sb.vols {
		if v.Kind == "disk" {
			return env, noExt4Recovery(e, env)
		}
	}
	return env, nil
}

// noExt4Recovery fails if the kernel log shows an ext4 journal replay.
func noExt4Recovery(e *experiment.E, env *engineEnv) error {
	r, err := sh(e, env, "dmesg | grep -i ext4", time.Minute)
	if err != nil {
		return err
	}
	if strings.Contains(r.Stdout, "recovery complete") {
		return fmt.Errorf("ext4 journal replayed after a clean stop: %s", trunc(r.Stdout, 600))
	}
	if !strings.Contains(r.Stdout, "EXT4-fs") {
		return fmt.Errorf("control: no ext4 message in the kernel log (dmesg exit %d)", r.Code)
	}
	return nil
}

// dropVolumes removes named volumes at the end of the test.
func (b *base) dropVolumes(names ...string) {
	b.onCleanup(func() {
		for _, n := range names {
			exec.Command("msb", "volume", "rm", volName(n)).Run() //nolint:errcheck // cleanup
		}
	})
}

// volumesOf lists the lb-ps- volumes of microsandbox.
func volumesOf() ([]string, error) {
	out, err := exec.Command("msb", "volume", "ls", "-q").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("msb volume ls: %v: %s", err, out)
	}
	var vs []string
	for _, l := range strings.Fields(string(out)) {
		if strings.HasPrefix(l, "lb-ps-") {
			vs = append(vs, l)
		}
	}
	return vs, nil
}

// orphans: the lb-ps- volumes that the CUE does not declare (the future
// plan command). Never removed by the program.
func orphans(vols map[string]spec.Volume, among []string) []string {
	declared := map[string]bool{}
	for _, v := range vols {
		if v.Named != "" {
			declared[volName(v.Named)] = true
		}
	}
	var out []string
	for _, n := range among {
		if !declared[n] {
			out = append(out, n)
		}
	}
	return out
}

// vols parses a CUE volumes source (the specs of the tests).
func vols(src string) (map[string]spec.Volume, error) { return spec.ParseVolumes(src) }

// fileIs checks the content and the owner of a file in the VM.
func fileIs(e *experiment.E, env *engineEnv, path, content, owner string) error {
	r, err := sh(e, env, "stat -c %U "+path+" && cat "+path, 30*time.Second)
	if err := ok(r, err); err != nil {
		return err
	}
	want := owner + "\n" + content
	if strings.TrimSpace(r.Stdout) != want {
		return fmt.Errorf("%s: got %q, want %q", path, strings.TrimSpace(r.Stdout), want)
	}
	return nil
}

// absent checks that a file does not exist in the VM.
func absent(e *experiment.E, env *engineEnv, paths ...string) error {
	for _, p := range paths {
		r, err := sh(e, env, "test -e "+p, 30*time.Second)
		if err != nil {
			return err
		}
		if r.Code == 0 {
			return fmt.Errorf("%s still exists", p)
		}
	}
	return nil
}

// dockerDriver is the storage driver of dockerd.
func dockerDriver(e *experiment.E, env *engineEnv) (string, error) {
	r, err := sh(e, env, "docker info --format '{{.Driver}}'", time.Minute)
	if err := ok(r, err); err != nil {
		return "", err
	}
	return strings.TrimSpace(r.Stdout), nil
}

// manifests counts the manifest requests for library/alpine in the proxy log.
func manifests(env *engineEnv) int {
	return strings.Count(env.proxyLog(), "path=/v2/library/alpine/manifests/")
}

// diskVols is the volumes of a docker sandbox with its storage on a disk
// volume named <prefix>-docker (dockerd keeps its containerd data under
// /var/lib/docker/containerd).
func diskVols(prefix string) map[string]spec.Volume {
	return map[string]spec.Volume{
		"/var/lib/docker": {Named: prefix + "-docker", Kind: "disk", Size: "4G"},
	}
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
