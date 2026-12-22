package approval

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"la-boiste/internal/environment"
)

// loadExample loads a configuration file of the examples, with an empty state.
func loadExample(t *testing.T, name string) *environment.Environment {
	t.Helper()
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	file, err := filepath.Abs(filepath.Join("../../../examples", name, "Boistefile.cue"))
	if err != nil {
		t.Fatal(err)
	}

	env, err := environment.Load(file)
	if err != nil {
		t.Fatalf("load %s: %v", file, err)
	}

	return env
}

func kinds(items []Item) []Kind {
	out := []Kind{}
	for _, it := range items {
		if !slices.Contains(out, it.Kind) {
			out = append(out, it.Kind)
		}
	}

	return out
}

// With no terminal, the commands come first, with the changes; the builds wait
// for the next run, because a build can take the output of a command.
func TestValidationRunDefersBuilds(t *testing.T) {
	env := loadExample(t, "secrets")
	v := Validation{Env: env, Allowed: Allowed{}, WithChanges: true}
	_, err := v.Run(func(*environment.Environment) []environment.Build {
		t.Error("builds called before the commands are approved")

		return nil
	})

	pending, ok := errors.AsType[*PendingError](err)
	if !ok {
		t.Fatalf("Run = %v, want a *PendingError", err)
	}

	if !pending.Deferred || !slices.Equal(kinds(pending.Items), []Kind{KindCommand, KindChange}) {
		t.Errorf("deferred %v, kinds %v", pending.Deferred, kinds(pending.Items))
	}
}

// A refusal of the user stops the run, and approves no command.
func TestValidationRunRefused(t *testing.T) {
	env := loadExample(t, "secrets")
	refused := errors.New("refused")

	v := Validation{Env: env, Allowed: Allowed{}, Ask: func([]Item) error { return refused }}
	if _, err := v.Run(func(*environment.Environment) []environment.Build { return nil }); !errors.Is(err, refused) {
		t.Fatalf("Run = %v, want the refusal", err)
	}

	pending, err := Pending(env.Dir, env.Spec.Commands())
	if err != nil || len(pending) != len(env.Spec.Commands()) || len(v.Allowed) != 0 {
		t.Errorf("pending %v (%v), allowed %v: nothing must be approved", pending, err, v.Allowed)
	}
}

// What the user validated is not asked again; build lists the images only.
func TestValidationRunBuilds(t *testing.T) {
	env := loadExample(t, "smoke")
	builds := func(*environment.Environment) []environment.Build {
		return []environment.Build{{Image: "sandbox", Reason: environment.ReasonMissing}}
	}
	v := Validation{Env: env, Allowed: Allowed{}}

	_, err := v.Run(builds)

	pending, ok := errors.AsType[*PendingError](err)
	if !ok || pending.Deferred || len(pending.Items) != 1 || pending.Items[0].Kind != KindBuild || pending.Items[0].What != "sandbox (not built yet)" {
		t.Fatalf("Run = %+v, want one build", pending)
	}

	asked := 0
	v.Allowed[pending.Items[0].ID] = true

	v.Ask = func([]Item) error {
		asked++

		return nil
	}
	if run, err := v.Run(builds); err != nil || asked != 0 || run == nil {
		t.Errorf("Run = %v, asked %d times, runner given %v", err, asked, run != nil)
	}
}

// check lists the commands that are not approved yet, and none once approved.
func TestUnapproved(t *testing.T) {
	env := loadExample(t, "secrets")
	if got := Unapproved(env.Spec); !slices.Equal(got, env.Spec.Commands()) || len(got) == 0 {
		t.Fatalf("Unapproved = %q, want every command", got)
	}

	if err := env.Dir.Create(); err != nil {
		t.Fatal(err)
	}

	if err := Add(env.Dir, env.Spec.Commands()); err != nil {
		t.Fatal(err)
	}

	if got := Unapproved(env.Spec); len(got) != 0 {
		t.Errorf("Unapproved = %q after Add", got)
	}
}
