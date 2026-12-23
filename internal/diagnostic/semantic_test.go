package diagnostic

import (
	"os"
	"path/filepath"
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
		name, cue, check, line, missing string
	}{
		{
			name:    "dockerfile",
			cue:     `sandbox: image: from: dockerfile: path: "nope/Dockerfile"`,
			check:   "Image",
			line:    `path = "nope/Dockerfile"`,
			missing: filepath.Join(dir, "nope/Dockerfile"),
		},
		{
			name:    "file mount",
			cue:     `sandbox: {image: from: "i", mounts: "/etc/k": {kind: "file", path: "./nokey"}}`,
			check:   "Volumes",
			line:    `"/etc/k" = host file nokey`,
			missing: filepath.Join(dir, "nokey"),
		},
		{
			name:    "file value",
			cue:     `sandbox: {image: from: "i", env: T: from: file: "~/nope"}`,
			check:   "Secrets",
			line:    `"T" = { from = file "~/nope"`,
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

			if len(got) != 1 || got[0].Line != tt.line || got[0].HostPath != tt.missing || got[0].Message != "the file does not exist" {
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

	want := "the variable UNSET is not set (sandbox env)"
	if len(c.Warnings) != 1 || c.Warnings[0] != want || c.Result() != Warning || c.Detail != "2 sources, files exist" {
		t.Errorf("secrets = %+v; want one warning %q", c, want)
	}
}

func TestOpensHTTPS(t *testing.T) {
	for _, tt := range []struct {
		name  string
		rules []string
		host  string
		want  bool
	}{
		{"same host", []string{"a.example.com"}, "a.example.com", true},
		{"port 443", []string{"a.example.com:443"}, "a.example.com", true},
		{"other port", []string{"a.example.com:80"}, "a.example.com", false},
		{"udp", []string{"a.example.com:443/udp"}, "a.example.com", false},
		{"wildcard", []string{"*.example.com"}, "a.example.com", true},
		{"other host", []string{"b.example.com"}, "a.example.com", false},
	} {
		if got := opensHTTPS(tt.rules, tt.host); got != tt.want {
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
		if got := networkDetail(tt.rules, tt.local); got != tt.want {
			t.Errorf("networkDetail(%d, %d) = %q; want %q", tt.rules, tt.local, got, tt.want)
		}
	}
}
