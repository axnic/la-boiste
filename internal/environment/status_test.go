package environment

import (
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/state"
)

func TestSandboxStale(t *testing.T) {
	dir := state.Dir(t.TempDir())

	env := &Environment{Spec: &config.Spec{}, Dir: dir}
	if env.sandboxStale("running") {
		t.Error("no hash file: not stale")
	}

	if err := dir.WriteFile(state.SandboxHash, []byte(env.Spec.SandboxHash())); err != nil {
		t.Fatal(err)
	}

	if env.sandboxStale("running") {
		t.Error("same configuration: not stale")
	}

	for name, mod := range map[string]func(*config.Spec){
		"network":   func(s *config.Spec) { s.AllowOutbound = []string{"a.example.com"} },
		"resources": func(s *config.Spec) { s.Sandbox.Resources.CPUs = 4 },
		"mounts":    func(s *config.Spec) { s.Sandbox.Mounts = map[string]config.Volume{"/x": {Name: "x"}} },
		"env":       func(s *config.Spec) { s.Sandbox.Env = map[string]config.Value{"A": {Literal: "1"}} },
	} {
		env.Spec = &config.Spec{}
		mod(env.Spec)

		if !env.sandboxStale("running") {
			t.Errorf("%s change not detected", name)
		}

		if env.sandboxStale("absent") {
			t.Errorf("%s: no sandbox, nothing to be stale", name)
		}
	}
}
