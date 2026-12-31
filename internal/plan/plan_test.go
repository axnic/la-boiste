package plan

import (
	"encoding/json"
	"slices"
	"strings"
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

// A provision step added to the set, or removed from it, is a change of the
// sandbox. A step whose command changes is a change too.
func TestDiffProvisionSet(t *testing.T) {
	spec := func(set string) *config.Spec {
		return specJSON(t, `{"name": "demo", "sandbox": {"provision": `+set+`}}`)
	}

	p := Diff(spec(`{"b": {"run": "echo b2"}, "c": {"run": "echo c"}}`), spec(`{"a": {"run": "echo a"}, "b": {"run": "echo b"}}`), &lockfile.Lock{}, nil, "")
	sb := Owner{Type: ResourceSandbox}

	for key, want := range map[string]Mark{"a": Removed, "b": Changed, "c": Added} {
		if e := find(t, p.Entries, sb, "provision", key, "run"); e.Mark != want {
			t.Errorf("%s: mark %v, want %v", key, e.Mark, want)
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

// Changes groups the entries by section, in alphabetical order.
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

	// A sendTo host shows in its node only when no rule names it.
	s := specWith("github.com:443")
	s.Sandbox.Secrets = map[string]config.Secret{"T": {SendTo: []string{"github.com", "api.github.com"}}}

	for _, n := range NewDiagram(s, nil, nil).Nodes {
		if n.ID == "net_github.com" && !slices.Equal(n.Rules, []string{"api.github.com", "github.com:443"}) {
			t.Errorf("rules of the node: %v, want the rule and the sendTo host that no rule names", n.Rules)
		}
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

// specJSON decodes a configuration in its frozen JSON form.
func specJSON(t *testing.T, src string) *config.Spec {
	t.Helper()

	var s config.Spec
	if err := json.Unmarshal([]byte(src), &s); err != nil {
		t.Fatal(err)
	}

	return &s
}

// find returns the entry of the sandbox (or of owner, when given) at attr, key and sub.
func find(t *testing.T, entries []Entry, owner Owner, attr, key, sub string) Entry {
	t.Helper()

	for _, e := range entries {
		if e.Owner == owner && e.Attr == attr && e.Key == key && e.Sub == sub {
			return e
		}
	}

	t.Fatalf("no entry %v %s %q %q", owner, attr, key, sub)

	return Entry{}
}

// Each part of the image and of the sandbox, a mount, a value and a host key gives an
// entry with the right value. A first start marks them all Added.
func TestDiffEntries(t *testing.T) {
	t.Parallel()

	s := specJSON(t, `{
		"name": "demo",
		"volumes": {"data": {"kind": "disk", "size": "2G"}},
		"sandbox": {
			"image": {
				"from": {"dockerfile": {"inline": "FROM scratch"}},
				"build": {"secrets": {"NPM": {"from": {"env": "NPM_TOKEN"}}}}
			},
			"containerEngine": "podman",
			"knownHosts": {"auto.example.com": "auto", "given.example.com": "ssh-ed25519 AAAA"},
			"sshAgent": {"key": {"from": {"command": "cat key"}}},
			"files": {"/etc/gitconfig": {"content": "key={{key}}", "mode": "0644", "values": {"key": {"from": {"command": "cat key"}}, "lit": "x"}}},
			"provision": {"10-a": {"run": "echo a"}},
			"env": {"TOKEN": {"from": {"env": "TOKEN"}}, "MODE": "dev"},
			"secrets": {"API": {"from": {"file": "/k"}, "sendTo": {"api.example.com": true}}},
			"mounts": {"/data": {"name": "data", "kind": "disk", "mode": "ro"}, "/etc/x": {"kind": "file", "path": "/host/x"}}
		},
		"toolset": {"registries": {"ghcr.io": {"username": "me", "password": {"from": {"command": "gh auth token"}}}}}
	}`)
	lk := &lockfile.Lock{KnownHosts: map[string][]lockfile.Key{}}
	entries := Diff(s, nil, lk, nil, "").Entries
	sb := Owner{Type: ResourceSandbox}

	tests := []struct {
		name           string
		owner          Owner
		attr, key, sub string
		value          Value
		command        string
	}{
		{name: "source", owner: sb, attr: "image", sub: "source", value: text("dockerfile")},
		{name: "engine", owner: sb, attr: "container_engine", value: text("podman")},
		{
			name: "ssh agent key from a command", owner: sb, attr: "ssh_agent_key",
			value: Value{Kind: ValueSource, Source: config.Source{Command: "cat key"}}, command: "cat key",
		},
		{name: "file content", owner: sb, attr: "files", key: "/etc/gitconfig", sub: "content", value: text(shortHash("key={{key}}\x000644"))},
		{
			name: "file value from a command", owner: sb, attr: "files", key: "/etc/gitconfig", sub: "key",
			value: Value{Kind: ValueSource, Source: config.Source{Command: "cat key"}}, command: "cat key",
		},
		{name: "file value literal", owner: sb, attr: "files", key: "/etc/gitconfig", sub: "lit", value: literal("x")},
		{name: "provision step", owner: sb, attr: "provision", key: "10-a", sub: "run", value: text(shortHash("echo a"))},
		{name: "env from the Host", owner: sb, attr: "env", key: "TOKEN", value: Value{Kind: ValueSource, Source: config.Source{Env: "TOKEN"}}},
		{name: "env literal", owner: sb, attr: "env", key: "MODE", value: text("dev")},
		{name: "secret source", owner: sb, attr: "secrets", key: "API", sub: "from", value: Value{Kind: ValueSource, Source: config.Source{File: "/k"}}},
		{name: "secret hosts", owner: sb, attr: "secrets", key: "API", sub: "send_to", value: Value{Kind: ValueStrings, Items: []string{"api.example.com"}}},
		{name: "volume mount", owner: sb, attr: "mounts", key: "/data", value: Value{Kind: ValueVolume, Text: "data"}},
		{name: "file mount", owner: sb, attr: "mounts", key: "/etc/x", value: Value{Kind: ValueHostFile, Text: "/host/x"}},
		{name: "build secret", owner: sb, attr: "build_secrets", key: "NPM", value: Value{Kind: ValueSource, Source: config.Source{Env: "NPM_TOKEN"}}},
		{name: "build network", owner: sb, attr: "build_allow_outbound", value: Value{Kind: ValueWholeInternet}},
		{name: "no network", owner: sb, attr: "allow_outbound", value: Value{Kind: ValueStrings}},
		{name: "disk size", owner: Owner{ResourceVolume, "data"}, attr: "size", value: text("2G")},
		{name: "registry user", owner: Owner{ResourceRegistry, "ghcr.io"}, attr: "username", value: text("me")},
		{
			name: "registry password", owner: Owner{ResourceRegistry, "ghcr.io"}, attr: "password_from",
			value: Value{Kind: ValueSource, Source: config.Source{Command: "gh auth token"}}, command: "gh auth token",
		},
		{name: "host key given", owner: Owner{ResourceKnownHost, "given.example.com"}, attr: "key", value: literal("ssh-ed25519 AAAA")},
		{name: "host key to resolve", owner: Owner{ResourceKnownHost, "auto.example.com"}, attr: "key", value: Value{Kind: ValueUnknown}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			e := find(t, entries, tt.owner, tt.attr, tt.key, tt.sub)
			if !e.Value.equal(tt.value) || e.Command != tt.command || e.Mark != Added {
				t.Errorf("entry %+v, want value %+v, command %q, mark Added", e, tt.value, tt.command)
			}
		})
	}

	if e := find(t, entries, sb, "mounts", "/data", ""); e.Mount != ModeReadOnly {
		t.Errorf("mount mode %q, want readonly", e.Mount)
	}

	if e := find(t, entries, Owner{ResourceKnownHost, "auto.example.com"}, "key", "", ""); e.Note != NoteResolveKey {
		t.Errorf("note %v, want NoteResolveKey", e.Note)
	}

	if e := find(t, entries, sb, "allow_outbound", "", ""); e.Note != NoteNoNetwork || e.Shape != ShapeScalar {
		t.Errorf("entry %+v, want a scalar with NoteNoNetwork", e)
	}
}

// A known host shows the fingerprint of the one key that the sandbox gets, from
// the file or from the lock. The same key from both is no change; another key is.
func TestDiffHostKey(t *testing.T) {
	t.Parallel()

	spec := func(key string) *config.Spec {
		return specJSON(t, `{"name": "demo", "sandbox": {"knownHosts": {"github.com": "`+key+`"}}}`)
	}
	typ, b64, _ := strings.Cut(keyA, " ")
	lk := &lockfile.Lock{KnownHosts: map[string][]lockfile.Key{"github.com": {{Type: typ, Key: b64}}}}

	e := find(t, Diff(spec("auto"), nil, lk, nil, "").Entries, Owner{ResourceKnownHost, "github.com"}, "key", "", "")
	if !strings.HasPrefix(e.Value.Text, "ssh-ed25519 SHA256:") {
		t.Errorf("entry %+v, want a fingerprint", e)
	}

	if n := len(Changes(spec("auto"), spec(keyA), lk)); n != 0 {
		t.Errorf("the same key: %d changes", n)
	}

	if n := len(Changes(spec("auto"), spec(keyB), lk)); n != 1 {
		t.Errorf("another key: %d changes, want 1", n)
	}
}

// A Dockerfile shows its path and context relative to the folder of the
// Boistefile, its target and its arguments in key order.
func TestDiffDockerfile(t *testing.T) {
	t.Parallel()

	s := specJSON(t, `{"name": "demo", "sandbox": {"image": {"from": {"dockerfile": {
		"path": "/w/img/Dockerfile", "context": "/w", "target": "dev", "args": {"B": "2", "A": "1"}}}}}}`)

	var got []string

	for _, e := range Diff(s, nil, &lockfile.Lock{}, nil, "/w").Entries {
		if e.Attr == "image" {
			got = append(got, e.Sub+"="+e.Key+":"+e.Value.Text)
		}
	}

	want := []string{"source=:dockerfile", "dockerfile=:img/Dockerfile", "context=:.", "target=:dev", "args=A:1", "args=B:2"}
	if !slices.Equal(got, want) {
		t.Errorf("image entries %q, want %q", got, want)
	}
}

// A mount that changes only its mode is Changed, and keeps the last mode.
func TestDiffMountMode(t *testing.T) {
	t.Parallel()

	mount := func(mode string) *config.Spec {
		return specJSON(t, `{"name": "demo", "sandbox": {"mounts": {"/data": {"name": "data", "kind": "dir", "mode": "`+mode+`"}}}}`)
	}

	e := find(t, Diff(mount("ro"), mount("rw"), &lockfile.Lock{}, nil, "").Entries, Owner{Type: ResourceSandbox}, "mounts", "/data", "")
	if e.Mark != Changed || e.Mount != ModeReadOnly || e.WasMount != ModeWritable {
		t.Errorf("entry %+v, want Changed from writable to readonly", e)
	}
}

// markImage decides if an image is built, and why, from its hashes.
func TestMarkImage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		hash       ImageHash
		firstStart bool
		mark       Mark
		note       Note
		value, was string
	}{
		{"first start, already built", ImageHash{Now: "h1", Built: "h1"}, true, Added, NoteAlreadyBuilt, "h1", ""},
		{"first start, unknown inputs, built", ImageHash{Built: "h1", Unknown: true}, true, Added, NoteAlreadyBuilt, "", ""},
		{"first start, inputs changed", ImageHash{Now: "h2", Built: "h1"}, true, Added, NoteInputsChanged, "h2", ""},
		{"not built", ImageHash{Now: "h1"}, false, Added, NoteToBuild, "h1", ""},
		{"inputs changed", ImageHash{Now: "h2", Built: "h1"}, false, Changed, NoteRebuilds, "h2", "h1"},
		{"unknown inputs show the built hash", ImageHash{Built: "h1", Unknown: true}, false, Unchanged, NoteNone, "h1", ""},
		{"up to date", ImageHash{Now: "h1", Built: "h1"}, false, Unchanged, NoteNone, "h1", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := tt.hash
			e := markImage(Entry{Value: Value{Kind: ValueHash, Text: h.Now}, Image: &h}, tt.firstStart)

			if e.Mark != tt.mark || e.Note != tt.note || e.Value.Text != tt.value || e.Was.Text != tt.was {
				t.Errorf("mark %v note %v value %q was %q, want %v %v %q %q", e.Mark, e.Note, e.Value.Text, e.Was.Text, tt.mark, tt.note, tt.value, tt.was)
			}
		})
	}
}

func TestRelPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, dir, path, want string
	}{
		{"under the folder", "/w", "/w/a/b", "a/b"},
		{"outside of the folder", "/w", "/x/a", "/x/a"},
		{"no folder", "", "/w/a", "/w/a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := relPath(tt.dir, tt.path); got != tt.want {
				t.Errorf("relPath(%q, %q) = %q, want %q", tt.dir, tt.path, got, tt.want)
			}
		})
	}
}

// The diagram draws the volumes, the secrets, the registries, the MCP servers
// and the builder, each in its group. A disk that changes its size is Changed.
func TestNewDiagramParts(t *testing.T) {
	t.Parallel()

	src := func(size string) string {
		return `{
			"name": "demo",
			"sandbox": {
				"image": {"from": "alpine", "build": {}},
				"mounts": {"/data": {"name": "data", "kind": "disk", "size": "` + size + `"}, "/etc/x": {"kind": "file", "path": "/host/x"}},
				"secrets": {"API": {"from": {"env": "API"}, "sendTo": {"api.example.com": true}}}
			},
			"toolset": {
				"registries": {"ghcr.io": {"username": "me", "push": {"me/*": true}}},
				"mcp": {"servers": {"git": {"port": 8080, "image": {"from": "i"}}}}
			}
		}`
	}
	d := NewDiagram(specJSON(t, src("2G")), specJSON(t, src("1G")), nil)

	nodes := map[string]Node{}
	for _, n := range d.Nodes {
		nodes[n.ID] = n
	}

	tests := []struct {
		id    string
		kind  NodeKind
		group Group
		mark  Mark
	}{
		{"vol_data", NodeDisk, GroupVolumes, Changed},
		{"file_/etc/x", NodeHostFile, GroupVolumes, Unchanged},
		{"sb_secret_API", NodeSecret, GroupSecrets, Unchanged},
		{"regproxy", NodeRegistryProxy, GroupDaemon, Unchanged},
		{"reg_ghcr.io", NodeRegistry, GroupRegistries, Unchanged},
		{"push_ghcr.io", NodePushRules, GroupRegistries, Unchanged},
		{"mcpsvc", NodeMCPService, GroupDaemon, Unchanged},
		{"mcp_git", NodeMCPServer, GroupMCPServers, Unchanged},
		{"builder", NodeBuilder, GroupHost, Unchanged},
		{"net_*public", NodeInternet, GroupNetwork, Unchanged},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			t.Parallel()

			n, ok := nodes[tt.id]
			if !ok || n.Kind != tt.kind || n.Kind.Group() != tt.group || n.Mark != tt.mark {
				t.Errorf("node %+v (found %v), want kind %v, group %v, mark %v", n, ok, tt.kind, tt.group, tt.mark)
			}
		})
	}

	if !slices.Equal(nodes["push_ghcr.io"].Rules, []string{"me/*"}) {
		t.Errorf("push rules %v", nodes["push_ghcr.io"].Rules)
	}

	if !slices.ContainsFunc(d.Edges, func(e Edge) bool { return e.Kind == EdgeServer && e.To == "mcp_git" && e.Detail == "8080" }) {
		t.Error("no edge to the MCP server with its port")
	}
}
