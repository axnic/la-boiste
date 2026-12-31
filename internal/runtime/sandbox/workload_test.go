package sandbox

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/msb"
)

func TestMounts(t *testing.T) {
	t.Parallel()

	f := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(f, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	user := (&config.Sandbox{}).Account()
	w := config.Workload{Mounts: map[string]config.Volume{
		"/home/agent/d": {Name: "d", Kind: "dir"},
		"/data":         {Name: "d", Kind: "dir", Mode: "ro"},
		"/home/agent/k": {Name: "k", Kind: "disk", Size: "2G"},
		"/etc/f":        {Kind: "file", Path: f},
	}}

	m, err := Mounts("env", w, &user)
	if err != nil {
		t.Fatal(err)
	}

	if d := m["/home/agent/d"]; d.Volume != "env_d" || d.Owner == nil || *d.Owner != (msb.Owner{UID: 1000, GID: 1000}) || d.Readonly || d.IsDisk {
		t.Errorf("dir in home: %+v", d)
	}

	if d := m["/data"]; d.Owner != nil || !d.Readonly {
		t.Errorf("dir: %+v", d)
	}

	if k := m["/home/agent/k"]; !k.IsDisk || k.SizeMiB != 2048 || k.Owner != nil {
		t.Errorf("disk: %+v", k)
	}

	if resolved, _ := filepath.EvalSymlinks(f); m["/etc/f"].Bind != resolved || !m["/etc/f"].Readonly {
		t.Errorf("file: %+v", m["/etc/f"])
	}

	if _, err := Mounts("env", config.Workload{Mounts: map[string]config.Volume{"/x": {Kind: "file", Path: "/nope"}}}, nil); err == nil {
		t.Error("a missing file: error expected")
	}

	_, err = Mounts("env", config.Workload{Mounts: map[string]config.Volume{"/x": {Kind: "file", Path: filepath.Dir(f)}}}, nil)
	if !errors.Is(err, config.ErrHostDir) || !strings.HasPrefix(err.Error(), "mount /x: ") {
		t.Errorf("a folder: %v", err)
	}
}

func TestSecrets(t *testing.T) {
	t.Setenv("LB_T_SECRET", "real-value-123")

	s, err := Secrets(map[string]config.Secret{"TOKEN": {From: config.Source{Env: "LB_T_SECRET"}, SendTo: []string{"api.example.com"}}}, nil)
	if err != nil || len(s) != 1 || s[0].Name != "TOKEN" || s[0].Value != "real-value-123" || s[0].SendTo[0] != "api.example.com" {
		t.Fatalf("%+v %v", s, err)
	}
	// An error names the variable, never a value.
	_, err = Secrets(map[string]config.Secret{"X": {From: config.Source{Env: "LB_T_UNSET"}}}, nil)
	if err == nil || !strings.Contains(err.Error(), "LB_T_UNSET") {
		t.Errorf("unset: %v", err)
	}

	t.Setenv("LB_T_EMPTY", "")

	if _, err = Secrets(map[string]config.Secret{"X": {From: config.Source{Env: "LB_T_EMPTY"}}}, nil); err == nil {
		t.Error("an empty value is refused")
	}
}
