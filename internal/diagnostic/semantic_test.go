package diagnostic

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
)

// decode loads and decodes a configuration file that must be valid.
func decode(t *testing.T, file string) *config.Spec {
	t.Helper()

	abs, err := filepath.Abs(file)
	if err != nil {
		t.Fatal(err)
	}

	doc, err := config.Load(abs)
	if err != nil {
		t.Fatalf("%s: %v", file, err)
	}

	spec, _, err := config.Decode(doc, filepath.Dir(abs))
	if err != nil {
		t.Fatalf("%s: %v", file, err)
	}

	return spec
}

// missingPaths runs the semantic checks on the real Host and returns the Host
// paths that they report as missing.
func missingPaths(spec *config.Spec, dir string) []string {
	var paths []string

	for _, c := range Semantic(spec, Inputs{Dir: dir, Host: Local{}}) {
		for _, p := range c.Problems {
			paths = append(paths, p.HostPath)
		}
	}

	return paths
}

// Every example passes the checks once the Host files that it names exist.
func TestSemanticExamples(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	files, err := filepath.Glob("../../examples/*/Boistefile.cue")
	if err != nil || len(files) == 0 {
		t.Fatalf("no example: %v", err)
	}

	for _, f := range files {
		spec := decode(t, f)
		// First pass: the files of the Host are missing, and must be reported.
		for _, p := range missingPaths(spec, filepath.Dir(f)) {
			if !strings.HasPrefix(p, home) {
				t.Errorf("%s: unexpected path %q", f, p)

				continue
			}

			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}

			if err := os.WriteFile(p, nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}

		if paths := missingPaths(spec, filepath.Dir(f)); len(paths) > 0 {
			t.Errorf("%s: after creating the files, still missing: %q", f, paths)
		}
	}
}

func TestSemanticMissingFiles(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	write := func(body string) *config.Spec {
		t.Helper()

		p := filepath.Join(dir, "Boistefile.cue")
		if err := os.WriteFile(p, []byte("package lb\nname: \"x\"\n"+body), 0o600); err != nil {
			t.Fatal(err)
		}

		return decode(t, p)
	}

	for _, tt := range []struct {
		name, cue, check, path, line, missing string
	}{
		{
			name:    "dockerfile",
			cue:     `sandbox: image: from: dockerfile: path: "nope/Dockerfile"`,
			check:   "Image",
			path:    "sandbox image dockerfile",
			line:    `path = "nope/Dockerfile"`,
			missing: filepath.Join(dir, "nope/Dockerfile"),
		},
		{
			name:    "file mount",
			cue:     `sandbox: {image: from: "i", mounts: "/etc/k": {kind: "file", path: "./nokey"}}`,
			check:   "Volumes",
			path:    "sandbox mounts",
			line:    `"/etc/k" = host file nokey`,
			missing: filepath.Join(dir, "nokey"),
		},
		{
			name:    "file value",
			cue:     `sandbox: {image: from: "i", env: T: from: file: "~/nope"}`,
			check:   "Secrets",
			path:    "sandbox env",
			line:    `"T" = { from = file "~/nope"`,
			missing: filepath.Join(dir, "nope"),
		},
		{
			name:    "file secret",
			cue:     `sandbox: {image: from: "i", allowOutbound: {"api.github.com": true}, secrets: GH_TOKEN: {from: file: "~/nope", sendTo: {"api.github.com": true}}}`,
			check:   "Secrets",
			path:    "sandbox secrets",
			line:    `"GH_TOKEN" = { from = file "~/nope"`,
			missing: filepath.Join(dir, "nope"),
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			checks := Semantic(write(tt.cue), Inputs{Dir: dir, Host: Local{}})

			var got []Problem

			for _, c := range checks {
				if c.Name == tt.check {
					got = c.Problems
				} else if len(c.Problems) > 0 {
					t.Errorf("%s: unexpected problems %+v", c.Name, c.Problems)
				}
			}

			if len(got) != 1 || got[0].Line != tt.line || got[0].HostPath != tt.missing || got[0].Message != "the file does not exist" ||
				strings.Join(got[0].Path, " ") != tt.path {
				t.Errorf("%s problems = %+v; want one for %q at %s", tt.check, got, tt.line, tt.missing)
			}
		})
	}

	t.Run("folder mount", func(t *testing.T) {
		if err := os.MkdirAll(filepath.Join(dir, ".ssh"), 0o700); err != nil {
			t.Fatal(err)
		}

		var got []Problem

		for _, c := range Semantic(write(`sandbox: {image: from: "i", mounts: "/home/agent/x": {kind: "file", path: "~/.ssh", mode: "rw"}}`), Inputs{Dir: dir, Host: Local{}}) {
			if c.Name == "Volumes" {
				got = c.Problems
			}
		}

		if want := "~/.ssh is a directory; only a file of the Host can be mounted"; len(got) != 1 || got[0].Message != want {
			t.Errorf("Volumes problems = %+v; want %q", got, want)
		}
	})

	t.Run("valid file", func(t *testing.T) {
		for _, c := range Semantic(write(`sandbox: image: from: "i"`), Inputs{Dir: dir, Host: Local{}}) {
			if c.Result() == Failed {
				t.Errorf("%s failed: %+v", c.Name, c)
			}
		}
	})
}

func TestSecretsWarnings(t *testing.T) {
	spec := &config.Spec{}
	spec.Sandbox.Env = map[string]config.Value{
		"SET":   {From: &config.Source{Env: "SET"}},
		"UNSET": {From: &config.Source{Env: "UNSET"}},
	}
	c := secrets(spec, Inputs{Host: fakeHost{env: map[string]string{"SET": "1"}}})

	want := `the variable UNSET is not set (sandbox env "UNSET")`
	if len(c.Warnings) != 1 || c.Warnings[0] != want || c.Result() != Warning || c.Detail != "2 sources: 2 variables" {
		t.Errorf("secrets = %+v; want one warning %q", c, want)
	}
}

func TestSecretsDetail(t *testing.T) {
	for _, tt := range []struct {
		files, missing, variables, cmds int
		want                            string
	}{
		{0, 0, 0, 0, "none"},
		{1, 0, 0, 0, "1 source: 1 file exists"},
		{2, 0, 0, 0, "2 sources: 2 files exist"},
		{2, 1, 0, 0, "2 sources: 2 files"},
		{0, 0, 0, 2, "2 sources: 2 commands"},
		{0, 0, 1, 0, "1 source: 1 variable"},
		{1, 0, 2, 1, "4 sources: 1 file exists, 2 variables, 1 command"},
	} {
		if got := secretsDetail(tt.files, tt.missing, tt.variables, tt.cmds); got != tt.want {
			t.Errorf("secretsDetail(%d, %d, %d, %d) = %q; want %q", tt.files, tt.missing, tt.variables, tt.cmds, got, tt.want)
		}
	}
}

func TestSecretsCommandSource(t *testing.T) {
	spec := &config.Spec{}
	spec.Sandbox.Env = map[string]config.Value{"T": {From: &config.Source{Command: "pass t"}}}

	if c := secrets(spec, Inputs{Host: fakeHost{}}); c.Detail != "1 source: 1 command" || c.Result() != Passed {
		t.Errorf("secrets = %+v; want 1 command, passed", c)
	}
}

func TestNetworkStrictWarning(t *testing.T) {
	yes := true
	rules := []string{"db.example.com:5432", "github.com:22", "api.example.com:443", "example.org", "10.0.0.5:5432", "10.0.0.0/8:5432", "dns.example.com:53/udp"}

	// Auto: one warning for each machine, that lists each rule once and says strict is off.
	spec := &config.Spec{AllowOutbound: rules}
	spec.Toolset.MCP.Servers = map[string]config.MCPServer{"s": {Image: config.Image{Ref: "i"}}}

	c := network(spec)

	var off []string

	for _, w := range c.Warnings {
		if strings.Contains(w, "strict is off") {
			off = append(off, w)
		}
	}

	if c.Result() != Warning || len(off) != 2 || !strings.Contains(off[0], "db.example.com:5432, github.com:22, dns.example.com:53/udp") ||
		strings.Contains(off[0], "api.example.com:443") || strings.Contains(off[0], "10.0.0.5") || c.DeadRules != 0 {
		t.Errorf("network = %+v; want one strict-off warning for each machine, with the 3 domain rules only", c)
	}

	// The name check stays on 80 and 443; the link is a URL, not a path of the repository.
	if !strings.Contains(off[0], "passes too, on ports other than 80 and 443.") ||
		!strings.HasSuffix(off[0], "(https://github.com/axnic/la-boiste/blob/main/docs/sandbox/network-reference.md#strict-mode)") {
		t.Errorf("warning = %q; want the port limit and the URL of the docs", off[0])
	}

	// The file forces strict on: the same rules are listed as rules that do not work.
	spec.Sandbox.Strict = &yes

	c = network(spec)
	if w := c.Warnings[len(c.Warnings)-2]; !strings.Contains(w, "strict is true, so these rules do not work: db.example.com:5432") {
		t.Errorf("warnings = %q; want the sandbox strict-true warning", c.Warnings)
	}

	if c.DeadRules != 3 {
		t.Errorf("DeadRules = %d; want the 3 rules of the sandbox", c.DeadRules)
	}

	// HTTPS and IP rules only: no strict warning.
	spec = &config.Spec{AllowOutbound: []string{"github.com:443", "example.org", "10.0.0.5:22", "20.1.1.0/24:22/udp"}}
	if c := network(spec); slices.ContainsFunc(c.Warnings, func(w string) bool { return strings.Contains(w, "strict") }) {
		t.Errorf("warnings = %q; want none about strict", c.Warnings)
	}
}

// A rule that opens the local network warns, and is counted, whatever machine
// has it, once for all machines.
func TestNetworkLocalWarning(t *testing.T) {
	spec := &config.Spec{}
	spec.Sandbox.AllowOutbound = []string{"github.com"}
	spec.Toolset.MCP.Servers = map[string]config.MCPServer{
		"a": {Image: config.Image{Ref: "i"}, Workload: config.Workload{AllowOutbound: []string{"192.168.1.20:6443"}}},
		"b": {Image: config.Image{Ref: "i"}, Workload: config.Workload{AllowOutbound: []string{"192.168.1.20:6443"}}},
	}

	c := network(spec)
	if c.Result() != Warning || len(c.Warnings) != 1 || !strings.HasPrefix(c.Warnings[0], `"192.168.1.20:6443": opens the local network`) ||
		c.Detail != "3 rules, 1 opens the local network" {
		t.Errorf("network = %+v; want one local-network warning and the count", c)
	}

	// A release links the docs of its tag.
	defer func(ref string) { DocsRef = ref }(DocsRef)

	DocsRef = "v1.2.3"

	if w := network(spec).Warnings[0]; !strings.HasSuffix(w, "(https://github.com/axnic/la-boiste/blob/v1.2.3/docs/sandbox/network-reference.md#private-domains)") {
		t.Errorf("warning = %q; want the URL of the docs of the tag", w)
	}

	// A name can be a server of the local network: the summary says it.
	spec = &config.Spec{AllowOutbound: []string{"git.corp.example:443"}}
	spec.Sandbox.AllowPrivateDomains = true

	if c := network(spec); c.Detail != "1 rule, the local network is open by name" || len(c.Warnings) != 1 {
		t.Errorf("network = %+v; want one warning about allowPrivateDomains", c)
	}
}

func TestOpensHTTPS(t *testing.T) {
	for _, tt := range []struct {
		name  string
		rules []string
		deny  []string
		prof  []string
		host  string
		want  bool
	}{
		{"same host", []string{"a.example.com"}, nil, nil, "a.example.com", true},
		{"port 443", []string{"a.example.com:443"}, nil, nil, "a.example.com", true},
		{"other port", []string{"a.example.com:80"}, nil, nil, "a.example.com", false},
		{"udp", []string{"a.example.com:443/udp"}, nil, nil, "a.example.com", false},
		{"wildcard", []string{"*.example.com"}, nil, nil, "a.example.com", true},
		{"other host", []string{"b.example.com"}, nil, nil, "a.example.com", false},
		{"public profile", nil, nil, []string{"public"}, "a.example.com", true},
		{"public profile, host denied", nil, []string{"a.example.com"}, []string{"public"}, "a.example.com", false},
		{"allow, same host denied", []string{"a.example.com"}, []string{"a.example.com"}, nil, "a.example.com", false},
	} {
		if got := opensHTTPS(tt.rules, tt.deny, tt.prof, tt.host); got != tt.want {
			t.Errorf("%s: opensHTTPS(%q, %q) = %v", tt.name, tt.rules, tt.host, got)
		}
	}
}

func TestCommands(t *testing.T) {
	spec := decode(t, "../../examples/full-reference/Boistefile.cue")

	n := len(spec.Commands())
	if n == 0 {
		t.Fatal("the example has no command")
	}

	if c := commands(spec, nil); c.Result() != Passed || len(c.Warnings) != 0 {
		t.Errorf("all approved: %+v", c)
	}

	pending := spec.Commands()[:1]
	if c := commands(spec, pending); c.Result() != Warning || len(c.Warnings) != 1 || c.Warnings[0] != pending[0] {
		t.Errorf("one pending: %+v", c)
	}
}

func TestHostKeys(t *testing.T) {
	spec := decode(t, "../../examples/full-reference/Boistefile.cue")

	var auto string

	for domain, key := range spec.KnownHosts() {
		if key == "auto" {
			auto = domain
		}
	}

	if auto == "" {
		t.Fatal("the example has no auto host key")
	}

	if c := hostKeys(spec, nil); c.Result() != Skipped {
		t.Errorf("no lock: %+v", c)
	}

	if c := hostKeys(spec, &lockfile.Lock{}); c.Result() != Warning {
		t.Errorf("empty lock: %+v", c)
	}
	resolved := &lockfile.Lock{KnownHosts: map[string][]lockfile.Key{auto: {{}}}}
	if c := hostKeys(spec, resolved); c.Result() != Passed {
		t.Errorf("resolved lock: %+v", c)
	}
}

func TestNetworkDetail(t *testing.T) {
	for _, tt := range []struct {
		rules, local int
		want         string
	}{
		{0, 0, "0 rules, none opens the local network"},
		{1, 0, "1 rule, none opens the local network"},
		{7, 1, "7 rules, 1 opens the local network"},
		{7, 2, "7 rules, 2 open the local network"},
	} {
		if got := networkDetail(tt.rules, tt.local, false); got != tt.want {
			t.Errorf("networkDetail(%d, %d) = %q; want %q", tt.rules, tt.local, got, tt.want)
		}
	}
}

// The Image line names the kind of each image.
func TestImagesDetail(t *testing.T) {
	spec := &config.Spec{}
	spec.Sandbox.Image.Dockerfile = &config.Dockerfile{Inline: "FROM scratch"}

	if got, want := images(spec, Inputs{Host: fakeHost{}}).Detail, "sandbox: Dockerfile"; got != want {
		t.Errorf("Image detail = %q; want %q", got, want)
	}
}

// A deny and a group are rules too: "@private" alone gives 1 rule that opens the
// local network, not 0 rules.
func TestNetworkCountsDenyAndGroups(t *testing.T) {
	var spec config.Spec

	spec.Sandbox.Profiles = config.Set{"private"}
	spec.Sandbox.DenyOutbound = config.Set{"a.example.com"}

	if c := network(&spec); c.Detail != "2 rules, 1 opens the local network" {
		t.Errorf("detail = %q", c.Detail)
	}
}
