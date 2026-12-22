package experiment

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func pass(e *E) { e.Step("s", func() error { return nil }) }
func fail(e *E) { e.Step("s", func() error { return errors.New("no") }) }

// fake is the smallest Experimentation: no Setup, no Teardown.
type fake struct {
	Info
	run func(*E)
}

func (f fake) Run(e *E) { f.run(e) }

// mk builds a fake with domain "d". An empty body passes.
func mk(id string, run func(*E), deps ...string) fake {
	if run == nil {
		run = pass
	}
	return fake{Info{ID: id, Name: "x-" + strings.ToLower(id), Domain: "d", DependsOn: deps}, run}
}

// hooked adds both optional hooks and records the order of calls.
type hooked struct {
	fake
	calls     *[]string
	failSetup bool
}

func (h hooked) Setup(*E) error {
	*h.calls = append(*h.calls, "setup")
	if h.failSetup {
		return errors.New("nope")
	}
	return nil
}
func (h hooked) Teardown(*E) { *h.calls = append(*h.calls, "teardown") }

// setupOnly has only the Setup hook.
type setupOnly struct{ fake }

func (setupOnly) Setup(*E) error { return nil }

func run(t *testing.T, o options, xs ...Experimentation) []result {
	t.Helper()
	if o.results == "" {
		o.results = t.TempDir()
	}
	if o.out == nil {
		o.out = io.Discard
	}
	if o.stderr == nil {
		o.stderr = io.Discard
	}
	rs, err := execute(xs, o)
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

func TestOptionalHooksDetection(t *testing.T) {
	var plain Experimentation = mk("T1", nil)
	if _, ok := plain.(Setuper); ok {
		t.Error("plain experimentation detected as Setuper")
	}
	if _, ok := plain.(Teardowner); ok {
		t.Error("plain experimentation detected as Teardowner")
	}
	var half Experimentation = setupOnly{mk("T1", nil)}
	if _, ok := half.(Setuper); !ok {
		t.Error("Setup not detected")
	}
	if _, ok := half.(Teardowner); ok {
		t.Error("Teardown detected but not implemented")
	}
	rs := run(t, options{}, plain)
	if len(rs[0].Steps) != 1 || rs[0].Steps[0].Name != "s" {
		t.Errorf("hook steps recorded without hooks: %+v", rs[0].Steps)
	}
}

func TestSetupRunTeardownOrder(t *testing.T) {
	var calls []string
	body := func(e *E) { calls = append(calls, "run"); pass(e) }
	rs := run(t, options{}, hooked{mk("T1", body), &calls, false})
	if want := []string{"setup", "run", "teardown"}; !slices.Equal(calls, want) {
		t.Errorf("calls = %v, want %v", calls, want)
	}
	if rs[0].Status != statusPass {
		t.Errorf("status = %s", rs[0].Status)
	}
}

func TestTeardownAfterPanic(t *testing.T) {
	var calls []string
	body := func(*E) { calls = append(calls, "run"); panic("boom") }
	rs := run(t, options{}, hooked{mk("T1", body), &calls, false})
	if want := []string{"setup", "run", "teardown"}; !slices.Equal(calls, want) {
		t.Errorf("calls = %v, want %v", calls, want)
	}
	if rs[0].Status != statusFail || rs[0].Steps[0].Name != "run" || !strings.Contains(rs[0].Steps[0].Error, "boom") {
		t.Errorf("panic not recorded as a FAIL run step: %+v", rs[0])
	}
}

func TestTeardownAfterSetupError(t *testing.T) {
	var calls []string
	body := func(*E) { calls = append(calls, "run") }
	rs := run(t, options{}, hooked{mk("T1", body), &calls, true})
	if want := []string{"setup", "teardown"}; !slices.Equal(calls, want) {
		t.Errorf("calls = %v, want %v (no run after a setup error)", calls, want)
	}
	if rs[0].Status != statusFail || rs[0].Steps[0].Name != "setup" {
		t.Errorf("result = %+v, want FAIL with a setup step", rs[0])
	}
}

func TestRegisterRejectsBadInfo(t *testing.T) {
	m := func(id, name, domain string) fake { return fake{Info{ID: id, Name: name, Domain: domain}, pass} }
	for _, c := range []struct {
		name string
		x    fake
		want string
	}{
		{"empty id", m("", "a", "d"), "invalid experimentation ID"},
		{"id with underscore", m("T_1", "a", "d"), "invalid experimentation ID"},
		{"camel case name", m("T1", "MemoryRestitution", "d"), "kebab-case"},
		{"underscore name", m("T1", "a_b", "d"), "kebab-case"},
		{"empty name", m("T1", "", "d"), "kebab-case"},
		{"empty domain", m("T1", "a", ""), "Info.Domain is empty"},
	} {
		t.Run(c.name, func(t *testing.T) {
			defer func(old []Experimentation) { registry = old }(registry)
			defer func() {
				if r := recover(); r == nil || !strings.Contains(r.(string), c.want) {
					t.Errorf("panic = %v, want it to contain %q", r, c.want)
				}
			}()
			Register(c.x)
		})
	}
}

func TestRegisterRejectsDuplicateAndOrderIsIndependent(t *testing.T) {
	defer func(old []Experimentation) { registry = old }(registry)
	registry = nil
	Register(mk("T10", nil))
	Register(mk("T2", nil))
	func() {
		defer func() {
			if r := recover(); r == nil || !strings.Contains(r.(string), "duplicate") {
				t.Errorf("panic = %v, want duplicate ID", r)
			}
		}()
		Register(mk("T2", nil))
	}()
	// T10 was registered first, yet T2 runs first: natural order of the number.
	if rs := run(t, options{}, registry...); ids(rs) != "T2,T10" {
		t.Errorf("order = %s, want T2,T10", ids(rs))
	}
}

func TestAggregate(t *testing.T) {
	for _, c := range []struct {
		name  string
		steps []step
		want  status
	}{
		{"no step", nil, statusSkip},
		{"all skip", []step{{Status: statusSkip}, {Status: statusSkip}}, statusSkip},
		{"pass and skip", []step{{Status: statusPass}, {Status: statusSkip}}, statusPass},
		{"partial", []step{{Status: statusPass}, {Status: statusPartial}}, statusPartial},
		{"fail wins", []step{{Status: statusPartial}, {Status: statusFail}, {Status: statusPass}}, statusFail},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := aggregate(c.steps); got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}

func ids(rs []result) string {
	var s []string
	for _, r := range rs {
		s = append(s, r.ID)
	}
	return strings.Join(s, ",")
}

func TestDependencySkipFilesAndDescription(t *testing.T) {
	dir := t.TempDir()
	a := fake{Info{ID: "T3", Name: "memory-restitution", Domain: "memory", Description: "restores memory"}, fail}
	rs := run(t, options{results: dir}, mk("T5", nil, "T3"), a)
	if ids(rs) != "T3,T5" {
		t.Fatalf("order = %s", ids(rs))
	}
	if rs[1].Status != statusSkip || rs[1].Steps[0].Reason != "dependency T3 not PASS" {
		t.Errorf("T5 = %+v", rs[1])
	}
	for _, f := range []string{"T3_memory-restitution.txt", "T3_memory-restitution.json", "summary.json", "summary.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	b, _ := os.ReadFile(filepath.Join(dir, "T3_memory-restitution.json"))
	if !strings.Contains(string(b), `"description": "restores memory"`) {
		t.Errorf("description missing from json:\n%s", b)
	}
}

func TestUnselectedDependencyIsNotRun(t *testing.T) {
	dir := t.TempDir()
	xs := []Experimentation{mk("T1", nil), mk("T2", nil, "T1")}
	if rs := run(t, options{results: dir, ids: []string{"T2"}}, xs...); ids(rs) != "T2" || rs[0].Status != statusSkip {
		t.Fatalf("T2 = %+v, want only T2, SKIP (T1 never ran)", rs)
	}
	run(t, options{results: dir, ids: []string{"T1"}}, xs...)
	if rs := run(t, options{results: dir, ids: []string{"T2"}}, xs...); rs[0].Status != statusPass {
		t.Fatalf("T2 = %s, want PASS (T1 passed in an earlier run)", rs[0].Status)
	}
}

func TestOrderedDependencies(t *testing.T) {
	// A lists C then B; the list order is A, B, C. Dependencies run in the order listed.
	rs := run(t, options{}, mk("A", nil, "C", "B"), mk("B", nil), mk("C", nil))
	if got := ids(rs); got != "C,B,A" {
		t.Errorf("order = %s, want C,B,A", got)
	}
	rs = run(t, options{}, mk("A", nil, "B", "C"), mk("B", nil), mk("C", nil))
	if got := ids(rs); got != "B,C,A" {
		t.Errorf("order = %s, want B,C,A", got)
	}
	rs = run(t, options{}, mk("X", nil), mk("Y", nil))
	if got := ids(rs); got != "X,Y" {
		t.Errorf("order = %s, want the list order X,Y", got)
	}
}

func TestCycleAndUnknownDependency(t *testing.T) {
	for name, c := range map[string]struct {
		xs   []Experimentation
		want string
	}{
		"cycle":   {[]Experimentation{mk("A", nil, "B"), mk("B", nil, "A")}, "cycle"},
		"unknown": {[]Experimentation{mk("A", nil, "Z")}, "unknown"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := sorted(c.xs)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want %q", err, c.want)
			}
		})
	}
}

func domainOf(id, domain string, run func(*E)) fake {
	return fake{Info{ID: id, Name: "x-" + strings.ToLower(id), Domain: domain, Description: "desc " + id}, run}
}

func TestMainFlagsListAndExit(t *testing.T) {
	cfg := Config{Name: "e"}
	xs := []Experimentation{domainOf("T1", "one", pass), domainOf("T2", "two", fail)}
	dir := t.TempDir()
	var out, errb bytes.Buffer
	if code := realMain(cfg, xs, []string{"--results", dir, "--domain", "one"}, &out, &errb); code != 0 {
		t.Errorf("code = %d (%s)", code, errb.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "T2_x-t2.json")); err == nil {
		t.Error("T2 ran despite --domain one")
	}
	if code := realMain(cfg, xs, []string{"--results", dir, "--id", "T2"}, &out, &errb); code != 1 {
		t.Errorf("code = %d, want 1 (T2 fails)", code)
	}
	if code := realMain(cfg, xs, []string{"--results", dir, "--domain", "nope"}, &out, &errb); code != 2 {
		t.Errorf("unknown domain: code = %d, want 2", code)
	}
	if code := realMain(cfg, xs, []string{"--results", dir, "--log-level", "loud"}, &out, &errb); code != 2 {
		t.Errorf("bad log level: code = %d, want 2", code)
	}
	out.Reset()
	if code := realMain(cfg, xs, []string{"--results", dir, "--list"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "desc T2") {
		t.Errorf("list: code %d out %q", code, out.String())
	}
}

func TestExitCode(t *testing.T) {
	for _, c := range []struct {
		name string
		rs   []result
		want int
	}{
		{"empty", nil, 0},
		{"pass partial skip", []result{{Status: statusPass}, {Status: statusPartial}, {Status: statusSkip}}, 0},
		{"one fail", []result{{Status: statusPass}, {Status: statusFail}}, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := exitCode(c.rs); got != c.want {
				t.Errorf("got %d, want %d", got, c.want)
			}
		})
	}
}

func TestRequires(t *testing.T) {
	req := t.TempDir()
	os.MkdirAll(filepath.Join(req, "results"), 0o755)
	os.WriteFile(filepath.Join(req, "results", "T1_x.json"), []byte(`{"status":"FAIL"}`), 0o644)
	xs := []Experimentation{mk("T1", nil)}
	if _, err := execute(xs, options{results: t.TempDir(), requires: []string{req}, out: io.Discard}); err == nil {
		t.Error("expected error for FAIL in required experiment")
	}
	if _, err := execute(xs, options{results: t.TempDir(), requires: []string{req}, ignoreRequires: true, out: io.Discard}); err != nil {
		t.Errorf("--ignore-requires: %v", err)
	}
}
