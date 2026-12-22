package plan

import (
	"slices"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
)

func specWith(rules ...string) *config.Spec {
	s := &config.Spec{Name: "x"}
	s.Sandbox.AllowOutbound = rules

	return s
}

// Diff marks a new entry Added, a gone one Removed, and keeps the rest Unchanged.
func TestDiffMarks(t *testing.T) {
	lk := &lockfile.Lock{}
	p := Diff(specWith("new.example.com", "same.example.com"), specWith("old.example.com", "same.example.com"), lk, nil, "")
	got := map[string]Mark{}

	for _, e := range p.Entries {
		if e.Attr == "allow_outbound" {
			got[e.Key] = e.Mark
		}
	}

	want := map[string]Mark{"new.example.com": Added, "same.example.com": Unchanged, "old.example.com": Removed}
	for key, mark := range want {
		if got[key] != mark {
			t.Errorf("%s: mark %v, want %v", key, got[key], mark)
		}
	}
}

// A value that changed keeps the old one next to the new one.
func TestDiffKeepsWas(t *testing.T) {
	build := func(memory string) *config.Spec {
		s := specWith()
		s.Volumes = map[string]config.Volume{"data": {Kind: "disk", Size: memory}}

		return s
	}

	var found bool

	for _, e := range Diff(build("2G"), build("1G"), &lockfile.Lock{}, nil, "").Entries {
		if e.Attr == "size" {
			found = true

			if e.Mark != Changed || e.Was.Text != "1G" || e.Value.Text != "2G" {
				t.Errorf("size entry: %+v", e)
			}
		}
	}

	if !found {
		t.Error("no size entry")
	}
}

// Changes groups the entries by section, in alphabetical order, and leaves out the host keys.
func TestChanges(t *testing.T) {
	s := specWith("a.example.com")
	s.Volumes = map[string]config.Volume{"data": {Kind: "dir"}}
	changes := Changes(s, nil, &lockfile.Lock{})

	var sections []Section
	for _, c := range changes {
		sections = append(sections, c.Section)
		for _, e := range c.Entries {
			if e.Mark == Unchanged {
				t.Errorf("%s: an unchanged entry in a change", c.Section)
			}
		}
	}

	if !slices.IsSorted(sections) || !slices.Contains(sections, SectionVolumes) || !slices.Contains(sections, SectionNetwork) {
		t.Errorf("sections %v", sections)
	}

	if len(Changes(s, s, &lockfile.Lock{})) != 0 {
		t.Error("no change expected against itself")
	}
}

// NewDiagram marks an addition, a removal and a stale image, and merges a
// domain, its subdomains and its ports in one node.
func TestNewDiagram(t *testing.T) {
	marks := func(d Diagram) map[string]Mark {
		out := map[string]Mark{}
		for _, n := range d.Nodes {
			out[n.ID] = n.Mark
		}

		return out
	}

	got := marks(NewDiagram(specWith("new.one.com"), specWith("old.two.org"), nil))
	if got["net_one.com"] != Added || got["net_two.org"] != Removed {
		t.Errorf("marks: %v", got)
	}

	if marks(NewDiagram(specWith("a.example.com"), specWith("a.example.com"), map[string]bool{"sandbox": true}))["sb"] != Changed {
		t.Error("a stale image changes the sandbox node")
	}

	d := NewDiagram(specWith("a.example.com", "example.com:443", "b.example.com"), nil, nil)

	var targets int

	for _, n := range d.Nodes {
		if n.Kind == NodeNetwork {
			targets++

			if !slices.Equal(n.Rules, []string{"a.example.com", "b.example.com", "example.com:443"}) {
				t.Errorf("rules of the node: %v", n.Rules)
			}
		}
	}

	if targets != 1 {
		t.Errorf("%d network nodes, want 1", targets)
	}
}

func TestDomain(t *testing.T) {
	for rule, want := range map[string]string{
		"a.b.example.com":   "example.com",
		"*.example.com:443": "example.com",
		"192.168.0.0/16":    "local network",
		"8.8.8.8":           "8.8.8.8",
	} {
		if got := Domain(rule); got != want {
			t.Errorf("Domain(%q) = %q, want %q", rule, got, want)
		}
	}
}

// Canonical holds every part of an entry, in a fixed form, and ignores the
// order of the entries.
func TestChangeCanonical(t *testing.T) {
	volume := Entry{Owner: Owner{ResourceVolume, "data"}, Section: SectionVolumes, Attr: "kind", Value: text("dir"), Mark: Added}
	size := Entry{
		Owner: Owner{ResourceVolume, "data"}, Section: SectionVolumes, Attr: "size",
		Value: text("2G"), Was: text("1G"), Mark: Changed,
	}
	want := `1 "volumes" "volume" "data" "kind" "" "" "" "" 0 "" "" "" "" [] 1 "dir" "" "" "" []` + "\n" +
		`2 "volumes" "volume" "data" "size" "" "" "" "" 1 "1G" "" "" "" [] 1 "2G" "" "" "" []`

	for _, entries := range [][]Entry{{volume, size}, {size, volume}} {
		if got := (Change{Section: SectionVolumes, Entries: entries}).Canonical(); got != want {
			t.Errorf("Canonical =\n%s\nwant\n%s", got, want)
		}
	}
}
