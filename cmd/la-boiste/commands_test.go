package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/render"
	"la-boiste/internal/runtime/state"
)

func loadEnv(t *testing.T, file string) *environment {
	t.Helper()
	abs, _ := filepath.Abs(file)
	e, err := load(abs)
	if err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return e
}

// check lists the problems of the Host files and build contexts, as errors.
func (e *environment) check() error {
	var ms []string
	for _, r := range semantic(e.spec, e.file) {
		for _, pr := range r.probs {
			ms = append(ms, "x: "+pr.what+" does not exist")
		}
	}
	if len(ms) == 0 {
		return nil
	}
	return errors.New(strings.Join(ms, "\n"))
}

// Every example passes check, once the Host files it names exist.
func TestCheckExamples(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	files, _ := filepath.Glob("../../examples/*/Boistefile.cue")
	if len(files) == 0 {
		t.Fatal("no example")
	}
	missing := regexp.MustCompile(`: (\S+) does not exist`)
	for _, f := range files {
		e := loadEnv(t, f)
		err := e.check()
		if err == nil {
			continue
		}
		// First pass: the files of the Host are missing, as they must be reported.
		ms := missing.FindAllStringSubmatch(err.Error(), -1)
		if len(ms) == 0 {
			t.Errorf("%s: %v", f, err)
			continue
		}
		for _, m := range ms {
			if !strings.HasPrefix(m[1], home) {
				t.Errorf("%s: unexpected path %s", f, m[1])
			}
			os.MkdirAll(filepath.Dir(m[1]), 0o755) //nolint:errcheck
			os.WriteFile(m[1], nil, 0o600)         //nolint:errcheck
		}
		if err := e.check(); err != nil {
			t.Errorf("%s: after creating the files: %v", f, err)
		}
	}
}

func TestCheckErrors(t *testing.T) {
	dir := t.TempDir()
	write := func(s string) *environment {
		p := filepath.Join(dir, "Boistefile.cue")
		os.WriteFile(p, []byte("package lb\nname: \"x\"\n"+s), 0o600) //nolint:errcheck
		return loadEnv(t, p)
	}
	for name, c := range map[string]struct{ cue, want string }{
		"dockerfile": {`sandbox: image: from: dockerfile: path: "nope/Dockerfile"`, "nope/Dockerfile does not exist"},
		"file mount": {`sandbox: {image: from: "i", mounts: "/etc/k": {kind: "file", path: "./nokey"}}`, "nokey does not exist"},
		"file value": {`sandbox: {image: from: "i", env: T: from: file: "~/nope"}`, "nope does not exist"},
	} {
		err := write(c.cue).check()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
	if err := write(`sandbox: image: from: "i"`).check(); err != nil {
		t.Errorf("valid file: %v", err)
	}
}

func TestOpensHTTPS(t *testing.T) {
	for _, c := range []struct {
		rules []string
		host  string
		want  bool
	}{
		{[]string{"a.example.com"}, "a.example.com", true},
		{[]string{"a.example.com:443"}, "a.example.com", true},
		{[]string{"a.example.com:80"}, "a.example.com", false},
		{[]string{"a.example.com:443/udp"}, "a.example.com", false},
		{[]string{"*.example.com"}, "a.example.com", true},
		{[]string{"b.example.com"}, "a.example.com", false},
	} {
		if got := opensHTTPS(c.rules, c.host); got != c.want {
			t.Errorf("%v %s: %v", c.rules, c.host, got)
		}
	}
}

func TestSimilar(t *testing.T) {
	if got := similar("satus", []string{"start", "stop", "status"}); len(got) == 0 || got[0] != "status" {
		t.Errorf("satus: %v", got)
	}
	if got := similar("frobnicate", []string{"start", "stop", "status"}); len(got) != 0 {
		t.Errorf("frobnicate: %v", got)
	}
	if tip := similarTip("subcommand", "lst", []string{"list", "prune"}); tip != "a similar subcommand exists: 'list'" {
		t.Errorf("tip: %q", tip)
	}
}

// check shows every error of the configuration, with the line that is wrong.
func TestCheckAllErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "Boistefile.cue")
	os.WriteFile(file, []byte("package lb\nname: \"x\"\nsandbox: {image: from: \"i\", allowOutbound: [\"a.example.com:99999\", 3]}\n"), 0o600) //nolint:errcheck
	_, err := config.Load(file)
	if err == nil {
		t.Fatal("no error")
	}
	by, _ := cueProblems(err, file)
	if len(by["Network"]) != 2 {
		t.Fatalf("both rules must be reported: %+v", by)
	}
	got := strings.Join(frame(render.Pen(false), by["Network"]), "\n")
	for _, want := range []string{"sandbox {", "allowOutbound = [", `✗           "a.example.com:99999",`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func TestSandboxStale(t *testing.T) {
	dir := state.Dir(t.TempDir())
	e := &environment{spec: &config.Spec{}, dir: dir}
	if e.sandboxStale("running") {
		t.Error("no hash file: not stale")
	}
	dir.WriteFile(state.SandboxHash, []byte(e.spec.SandboxHash())) //nolint:errcheck
	if e.sandboxStale("running") {
		t.Error("same configuration: not stale")
	}
	for name, mod := range map[string]func(*config.Spec){
		"network":   func(s *config.Spec) { s.AllowOutbound = []string{"a.example.com"} },
		"resources": func(s *config.Spec) { s.Sandbox.Resources.CPUs = 4 },
		"mounts":    func(s *config.Spec) { s.Sandbox.Mounts = map[string]config.Volume{"/x": {Name: "x"}} },
		"env":       func(s *config.Spec) { s.Sandbox.Env = map[string]config.Value{"A": {Literal: "1"}} },
	} {
		e.spec = &config.Spec{}
		mod(e.spec)
		if !e.sandboxStale("running") {
			t.Errorf("%s change not detected", name)
		}
		if e.sandboxStale("absent") {
			t.Errorf("%s: no sandbox, nothing to be stale", name)
		}
	}
}

// A second file with the name of an environment is refused, with the owner named.
func TestCheckOwner(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	e := loadEnv(t, "../../examples/smoke/Boistefile.cue")
	if err := e.checkOwner(); err != nil {
		t.Fatal(err)
	}
	e.dir.Create()                                                   //nolint:errcheck // test
	e.dir.WriteFile(fileRecord, []byte("/elsewhere/Boistefile.cue")) //nolint:errcheck // test
	if err := e.checkOwner(); err == nil || !strings.Contains(err.Error(), "/elsewhere/Boistefile.cue") {
		t.Fatalf("checkOwner = %v; want an error that names the owner", err)
	}
}

// --allow-<id> takes the IDs out of the arguments; nothing else validates.
func TestTakeAllows(t *testing.T) {
	allowed = map[string]bool{}
	rest := takeAllows([]string{"--allow-0123456789abcdef", "--all", "--allow-yes", "-allow-fedcba9876543210"})
	if len(rest) != 2 || rest[0] != "--all" || rest[1] != "--allow-yes" {
		t.Errorf("rest = %q: only --allow-<16 hex digits> is taken", rest)
	}
	if !allowed["0123456789abcdef"] || !allowed["fedcba9876543210"] || len(allowed) != 2 {
		t.Errorf("allowed = %v", allowed)
	}
	if code := run([]string{"start", "--yes"}, io.Discard, io.Discard); code != 2 {
		t.Errorf("start --yes: exit code %d; --yes must not exist", code)
	}
}

// The message shows the changes, one ID per thing and the command to run; for an
// agent it says to ask the user.
func TestNeedsUserRender(t *testing.T) {
	n := &needsUser{"network\n  + sandbox a.com:443\n", []item{{"command", "fnox get X", "aaaaaaaaaaaaaaaa"}, {"build", "sandbox (not built yet)", "bbbbbbbbbbbbbbbb"}}, "start", true, false}
	for _, agent := range []bool{false, true} {
		s := n.render(agent)
		for _, want := range []string{"+ sandbox a.com:443", "aaaaaaaaaaaaaaaa  command", "la-boiste start --allow-aaaaaaaaaaaaaaaa --allow-bbbbbbbbbbbbbbbb"} {
			if !strings.Contains(s, want) {
				t.Errorf("agent=%v: missing %q in:\n%s", agent, want, s)
			}
		}
		if !strings.Contains(s, "next run, once these commands are validated") {
			t.Errorf("agent=%v: the builds come in the next run:\n%s", agent, s)
		}
		if agent != strings.Contains(s, "ASK THE USER") {
			t.Errorf("agent=%v: title:\n%s", agent, s)
		}
	}
}
