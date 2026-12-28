package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// tryDecode loads a Boistefile written in a temporary folder.
func tryDecode(t *testing.T, src string) (*Spec, error) {
	t.Helper()

	dir := t.TempDir()

	p := filepath.Join(dir, "Boistefile.cue")
	if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}

	v, err := Load(p)
	if err != nil {
		return nil, err
	}

	s, _, err := Decode(v, dir)

	return s, err
}

// ade.orca mounts its three volumes, and refuses a dir as the data volume.
func TestOrcaModule(t *testing.T) {
	const ok = `package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/ade"
)

name: "o"
volumes: {
	ws:      {kind: "dir"}
	data:    {kind: "disk", size: "2G"}
	runtime: {kind: "disk", size: "2G"}
}
sandbox: mise.#Sandbox & (ade.orca & {#workspaces: volumes.ws, #data: volumes.data, #runtime: volumes.runtime}).#use & {}
`

	s, err := tryDecode(t, ok)
	if err != nil {
		t.Fatal(err)
	}

	// Orca needs the ps of procps: the one of BusyBox has no -x and no tpgid.
	if d := s.Sandbox.Image.Dockerfile; d == nil || !strings.Contains(d.Inline, "procps") {
		t.Error("no procps in the image")
	}

	for _, p := range []string{"/home/agent/orca", "/home/agent/.orca", "/home/agent/.orca-remote"} {
		if _, found := s.Sandbox.Mounts[p]; !found {
			t.Errorf("no mount %s in %v", p, s.Sandbox.Mounts)
		}
	}

	if _, err := tryDecode(t, strings.Replace(ok, "#data: volumes.data", "#data: volumes.ws", 1)); err == nil {
		t.Error("a dir volume as #data: want an error")
	}
}
