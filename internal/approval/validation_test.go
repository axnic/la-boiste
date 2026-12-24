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

	file, err := filepath.Abs(filepath.Join("../../examples", name, "Boistefile.cue"))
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
	env := loadExample(t, "mcp-servers")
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
	env := loadExample(t, "mcp-servers")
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
	env := loadExample(t, "mcp-servers")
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

func TestAllowedMissing(t *testing.T) {
	t.Parallel()

	a, b, c := Item{ID: "a"}, Item{ID: "b"}, Item{ID: "c"}
	items := []Item{a, b, c}

	tests := []struct {
		name    string
		allowed Allowed
		want    []Item
	}{
		{"none allowed", Allowed{}, items},
		{"keeps the order", Allowed{"b": true}, []Item{a, c}},
		{"all allowed", Allowed{"a": true, "b": true, "c": true}, []Item{}},
		{"nil set", nil, items},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.allowed.Missing(items); !slices.Equal(got, tt.want) {
				t.Errorf("Missing = %v, want %v", got, tt.want)
			}
		})
	}

	if len(items) != 3 || items[1] != b {
		t.Errorf("Missing changed its argument: %v", items)
	}
}

func TestPendingErrorMessage(t *testing.T) {
	t.Parallel()

	err := &PendingError{Items: make([]Item, 2)}
	if got := err.Error(); got != "2 thing(s) need the validation of the user" {
		t.Errorf("Error() = %q", got)
	}
}

// With no terminal, the IDs of --allow-<id> validate: the commands are
// approved and saved, and the runner runs them.
func TestValidationRunAllowedByID(t *testing.T) {
	env := loadExample(t, "mcp-servers")

	first := Validation{Env: env, Allowed: Allowed{}, WithChanges: true}
	_, err := first.Run(func(*environment.Environment) []environment.Build { return nil })

	pending, ok := errors.AsType[*PendingError](err)
	if !ok {
		t.Fatalf("Run = %v, want a *PendingError", err)
	}

	allowed := Allowed{}
	for _, it := range pending.Items {
		allowed[it.ID] = true
	}

	again := Validation{Env: env, Allowed: allowed, WithChanges: true}
	if run, err := again.Run(func(*environment.Environment) []environment.Build { return nil }); err != nil || run == nil {
		t.Fatalf("Run with every ID = %v, runner given %v", err, run != nil)
	}

	if left, err := Pending(env.Dir, env.Spec.Commands()); err != nil || len(left) != 0 {
		t.Errorf("pending commands %q (%v), want none: the approvals are saved", left, err)
	}
}

// What the user accepts in the terminal is recorded in Allowed, and the
// commands are saved.
func TestValidationRunAsk(t *testing.T) {
	env := loadExample(t, "mcp-servers")

	var asked [][]Kind

	v := Validation{Env: env, Allowed: Allowed{}, WithChanges: true, Ask: func(items []Item) error {
		asked = append(asked, kinds(items))

		return nil
	}}
	// No build: the hash of an image could run a command of the example on the Host.
	if _, err := v.Run(func(*environment.Environment) []environment.Build { return nil }); err != nil {
		t.Fatal(err)
	}

	want := [][]Kind{{KindCommand}, {KindChange}}
	if !slices.EqualFunc(asked, want, slices.Equal) {
		t.Errorf("asked %v, want the commands first, then the changes", asked)
	}

	if left, _ := Pending(env.Dir, env.Spec.Commands()); len(left) != 0 || len(v.Allowed) == 0 {
		t.Errorf("pending %q, allowed %v", left, v.Allowed)
	}
}
