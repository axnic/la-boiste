package approval

import (
	"os"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/plan"
	"la-boiste/internal/runtime/state"
)

func dir(t *testing.T) state.Dir {
	d := state.Dir(t.TempDir())

	return d
}

func TestID(t *testing.T) {
	a := ID("command", "echo a")
	if len(a) != 16 || a != ID("command", "echo a") {
		t.Errorf("id %q: 16 hex digits, and the same each time", a)
	}

	for _, other := range []string{ID("command", "echo a "), ID("build", "echo a"), ID("command", "echo", "a")} {
		if other == a {
			t.Error("another thing has the same id")
		}
	}
}

func TestPendingExactString(t *testing.T) {
	d := dir(t)
	if err := Add(d, []string{"echo a"}); err != nil {
		t.Fatal(err)
	}

	p, _ := Pending(d, []string{"echo a", "echo a ", "echo b"})
	if len(p) != 2 || p[0] != "echo a " {
		t.Errorf("pending = %q: the match must be on the exact string", p)
	}
}

func TestRunner(t *testing.T) {
	d := dir(t)
	count := d.Path("count")
	cmd := "echo x >> " + count + "; echo secret-out"
	run := Runner(d)

	src := config.Source{Command: cmd}
	if _, err := src.Read(run); err == nil || !strings.Contains(err.Error(), "not approved") {
		t.Fatalf("unapproved command ran or wrong error: %v", err)
	}

	if err := Add(d, []string{cmd}); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 3; i++ {
		if v, err := src.Read(run); err != nil || v != "secret-out" {
			t.Fatalf("read = %q, %v", v, err)
		}
	}

	if b, _ := os.ReadFile(count); strings.Count(string(b), "x") != 1 {
		t.Errorf("the command ran %d times, want 1", strings.Count(string(b), "x"))
	}
	// A failing command: the error carries the command, never its output.
	fail := "echo secret-out; exit 3"
	Add(d, []string{fail}) //nolint:errcheck

	if _, err := (config.Source{Command: fail}).Read(run); err == nil || strings.Contains(err.Error(), "secret-out\n") {
		t.Errorf("err = %v", err)
	}
}

// The ID of a change depends on its data only. These IDs are fixed: a change
// of them invalidates the approvals that users already gave.
func TestChangeItemID(t *testing.T) {
	data := plan.Owner{Type: plan.ResourceVolume, Name: "data"}
	tests := []struct {
		name   string
		change plan.Change
		id     string
	}{
		{
			name: "new volume",
			change: plan.Change{Section: plan.SectionVolumes, Entries: []plan.Entry{
				{Owner: data, Section: plan.SectionVolumes, Attr: "kind", Value: plan.Value{Kind: plan.ValueText, Text: "dir"}, Mark: plan.Added},
			}},
			id: "dcd588a29f489a3c",
		},
		{
			name: "changed value",
			change: plan.Change{Section: plan.SectionValues, Entries: []plan.Entry{{
				Owner: plan.Owner{Type: plan.ResourceSandbox}, Section: plan.SectionValues, Attr: "env", Shape: plan.ShapeMap, Key: "TOKEN",
				Value: plan.Value{Kind: plan.ValueSource, Source: config.Source{Env: "NEW"}},
				Was:   plan.Value{Kind: plan.ValueSource, Source: config.Source{Env: "OLD"}},
				Mark:  plan.Changed,
			}}},
			id: "d5c27bc1ef2daaa9",
		},
		{
			name: "removed rule",
			change: plan.Change{Section: plan.SectionNetwork, Entries: []plan.Entry{
				{Owner: plan.Owner{Type: plan.ResourceSandbox}, Section: plan.SectionNetwork, Attr: "allow_outbound", Shape: plan.ShapeList, Key: "example.com", Mark: plan.Removed},
			}},
			id: "6c8e177079571267",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := changeItem(tt.change).ID; got != tt.id {
				t.Errorf("ID = %s, want %s", got, tt.id)
			}
		})
	}
}
