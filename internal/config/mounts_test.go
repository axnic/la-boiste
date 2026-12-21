package config

import (
	"os"
	"path/filepath"
	"testing"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

func TestMsbMounts(t *testing.T) {
	f := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(f, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	owner := &ms.MountOwner{UID: 1000, GID: 1000}
	w := Workload{Mounts: map[string]Volume{
		"/home/agent/d": {Name: "d", Kind: "dir"},
		"/data":         {Name: "d", Kind: "dir", Mode: "ro"},
		"/home/agent/k": {Name: "k", Kind: "disk", Size: "2G"},
		"/etc/f":        {Kind: "file", Path: f},
	}}
	m, err := w.MsbMounts("env", owner)
	if err != nil {
		t.Fatal(err)
	}
	if d := m["/home/agent/d"]; d.Named != "env_d" || d.Owner != owner || d.Readonly {
		t.Errorf("dir in home: %+v", d)
	}
	if d := m["/data"]; d.Owner != nil || !d.Readonly {
		t.Errorf("dir: %+v", d)
	}
	if k := m["/home/agent/k"]; k.NamedKind != ms.VolumeKindDisk || k.SizeMiB != 2048 || k.Owner != nil {
		t.Errorf("disk: %+v", k)
	}
	if real, _ := filepath.EvalSymlinks(f); m["/etc/f"].Bind != real || !m["/etc/f"].Readonly {
		t.Errorf("file: %+v", m["/etc/f"])
	}
	if _, err := (Workload{Mounts: map[string]Volume{"/x": {Kind: "file", Path: "/nope"}}}).MsbMounts("env", nil); err == nil {
		t.Error("a missing file: error expected")
	}
}
