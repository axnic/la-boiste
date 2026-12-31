package environment

import (
	"encoding/json"
	"slices"
	"testing"

	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/plan"
	"la-boiste/internal/runtime/state"
)

// Before the first start, every section is a change; once the configuration
// is frozen, there is none.
func TestChanges(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	env := load(t)

	changes, err := env.Changes()
	if err != nil {
		t.Fatal(err)
	}

	var sections []plan.Section
	for _, c := range changes {
		sections = append(sections, c.Section)
	}

	if len(changes) == 0 || !slices.IsSorted(sections) {
		t.Errorf("first start: sections %v, want some, sorted", sections)
	}

	if err := mkState(t, env.Spec.Name, "").WriteFile(state.Frozen, env.json); err != nil {
		t.Fatal(err)
	}

	if changes, err := env.Changes(); err != nil || len(changes) != 0 {
		t.Errorf("after a start: %v, %v, want no change", changes, err)
	}
}

// The plan and the diagram show the images: a built image has its hash.
func TestPlanAndDiagram(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	fakeImages(t, map[string]ImageState{"sandbox": ImageCurrent, "mcp-git": ImageStale})

	env := demo(t)

	hashes := env.imageHashes()
	if _, ok := hashes["mcp-ref"]; ok || hashes["sandbox"].Built != "0123456789abcdef" || hashes["mcp-git"].Built != "0123456789abcdef" {
		t.Errorf("imageHashes() = %+v: a hash for each image built from a file", hashes)
	}

	if p := env.Plan(nil); p.Name != "demo" || len(p.Entries) == 0 {
		t.Errorf("Plan = %+v", p)
	}

	if d := env.Diagram(); len(d.Nodes) == 0 {
		t.Errorf("Diagram = %+v", d)
	}
}

func TestInputHash(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	env := load(t)
	if hash, err := env.InputHash("sandbox"); err != nil || hash != "" {
		t.Errorf("InputHash(sandbox) = %q, %v: an existing reference has no hash", hash, err)
	}

	if _, err := env.InputHash("mcp-nothing"); err == nil {
		t.Error("InputHash of an unknown image: want an error")
	}
}

// WithRunner gives a copy: the environment of the caller keeps no runner.
func TestWithRunner(t *testing.T) {
	env := &Environment{}
	run := func(string) (string, error) { return "out", nil }

	withRun := env.WithRunner(run)
	if env.run != nil || withRun.run == nil || withRun == env {
		t.Error("WithRunner changed the sandbox of the caller")
	}
}

// Another key in the lock file since the last start is a change: a shared lock
// file must not make the sandbox trust another server with no question.
func TestChangedLockKey(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	env := load(t)
	env.Spec.Sandbox.KnownHosts = map[string]string{"git.example.com": "auto"}
	frozen, _ := json.Marshal(env.Spec)
	dir := mkState(t, env.Spec.Name, "")

	for name, data := range map[string]string{state.Frozen: string(frozen), state.KnownHosts: "git.example.com ssh-ed25519 AAAAold\n"} {
		if err := dir.WriteFile(name, []byte(data)); err != nil {
			t.Fatal(err)
		}
	}

	for key, want := range map[string]int{"AAAAold": 0, "AAAAnew": 1} {
		lock := &lockfile.Lock{KnownHosts: map[string][]lockfile.Key{"git.example.com": {{Type: "ssh-ed25519", Key: key}}}}
		if got := plan.Changes(env.Spec, env.lastStart(), lock); len(got) != want {
			t.Errorf("key %s: %d changes, want %d", key, len(got), want)
		}
	}
}
