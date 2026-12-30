package main

import (
	"fmt"
	"os"
	"strings"
	"syscall"

	"la-boiste/experimentations/persistence/internal/spec"
	experiment "la-boiste/experimentations/sdk"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// HostDisk is T10: the host size of a disk volume.
type HostDisk struct{ base }

var _ = experiment.Register(&HostDisk{base{Info: experiment.Info{
	ID: "T10", Name: "host-disk", Domain: "host",
	Description: "A disk volume of 4G (SDK CreateVolume); its file on the host (Volume.Path). Apparent and allocated sizes recorded empty, after a pull of alpine with /var/lib/docker on the volume (dockerd runs its own containerd under /var/lib/docker/containerd), and the free disk of the host before and after the removal of the volume. All records.",
}}})

// sizes is the apparent and the allocated size of a host file.
func sizes(path string) (apparent, allocated int64, err error) {
	var st syscall.Stat_t
	if err := syscall.Stat(path, &st); err != nil {
		return 0, 0, err
	}
	return st.Size, st.Blocks * 512, nil
}

func (x *HostDisk) Run(e *experiment.E) {
	x.dropVolumes("t10-docker")
	var ref, file string
	if e.Step("image", func() (err error) { ref, err = x.image(e, "docker", "a"); return }) != nil {
		return
	}
	record := func(when string) error {
		a, b, err := sizes(file)
		if err != nil {
			return err
		}
		e.Log("%s: apparent %d bytes, allocated %d bytes", when, a, b)
		e.Measure("disk-volume-apparent-"+when, float64(a), "bytes")
		e.Measure("disk-volume-allocated-"+when, float64(b), "bytes")
		return nil
	}
	if e.Step("create-disk-volume", func() error {
		v, err := ms.CreateVolume(bg, volName("t10-docker"), ms.WithVolumeKind(ms.VolumeKindDisk), ms.WithVolumeSize(4096))
		if err != nil {
			return err
		}
		home, _ := os.UserHomeDir()
		e.Log("volume file on the host: %s (kind %s)", strings.Replace(v.Path(), home, "~", 1), v.Kind())
		file = v.Path()
		if fi, err := os.Stat(file); err == nil && fi.IsDir() {
			file += "/disk.raw"
		}
		return nil
	}) != nil {
		return
	}
	if e.Step("record-size-empty", func() error { return record("empty") }) != nil {
		return
	}
	sb := sbSpec{name: "t10", engine: "docker", image: ref, vols: map[string]spec.Volume{
		"/var/lib/docker": {Named: "t10-docker", Kind: "disk", Size: "4G"},
	}}
	if e.Step("pull-image", func() error {
		env, err := x.start(e, sb)
		if err != nil {
			return err
		}
		if err := agentOK(e, env, "docker pull "+hubRef); err != nil {
			return err
		}
		return env.shutdown(e)
	}) != nil {
		return
	}
	e.Step("record-size-after-pull", func() error { return record("after-pull") })
	e.Step("remove-volume", func() error {
		before := hostFree()
		if err := ms.RemoveVolume(bg, volName("t10-docker")); err != nil {
			return err
		}
		after := hostFree()
		e.Log("host free disk: before %d, after %d, freed %d bytes", before, after, int64(after)-int64(before))
		e.Measure("disk-volume-freed", float64(int64(after)-int64(before)), "bytes")
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			return fmt.Errorf("the volume file is still on the host")
		}
		return nil
	})
}
