package exp

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"la-boiste/experimentations/buildimage/internal/builder"
	experiment "la-boiste/experimentations/sdk"
)

// The SDK builds its E value itself, so the experiments are tested the way
// they run: the test binary re-executes itself as an experiments program
// (LB_EXP_MODE) with a fake builder and fake VM hooks, then the test reads
// the JSON results.
func TestMain(m *testing.M) {
	mode := os.Getenv("LB_EXP_MODE")
	if mode == "" {
		os.Exit(m.Run())
	}
	f := builder.NewFake()
	switch mode {
	case "norun":
		f.Capacity = builder.Caps{}
	case "nopolicy":
		f.Capacity.NetworkPolicy = false
	case "registry":
		f.FakeName, f.Capacity = "registry", builder.Caps{}
	case "nondet":
		f.Nondeterministic = true
	case "nondetlayers":
		f.NondeterministicLayers = true
	case "nocache":
		f.NoLayerCache = true
	case "badblock":
		f.BlockMessage = "exec format error"
	case "nocacheinfo":
		f.NoCacheInfo = true
	case "daemon":
		f.Capacity.NeedsDaemon = true
	}
	builder.Use(f)
	msbLoadAndRun = func(_ *experiment.E, tar, _, _ string, cmds ...string) ([]string, error) {
		if strings.Contains(cmds[0], "curl") {
			return []string{"curl 8.0 (fake)"}, nil
		}
		return []string{"hello from la-boiste"}, nil
	}
	msbRemove = func(*experiment.E, string) {}
	probeGo = func(*experiment.E, string, string) (int, int64, error) { return 42, 5 << 20, nil }
	experiment.Main(experiment.Config{Name: "test"})
}

// runExps runs the experiments in mode and returns the status of each by ID.
func runExps(t *testing.T, mode string, args ...string) map[string]string {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], append([]string{"--results", dir}, args...)...)
	cmd.Env = append(os.Environ(), "LB_EXP_MODE="+mode)
	out, err := cmd.CombinedOutput() // exit 1 is normal when an experimentation fails
	files, _ := filepath.Glob(filepath.Join(dir, "T*.json"))
	if err != nil && len(files) == 0 {
		t.Fatalf("run %s: %v\n%s", mode, err, out)
	}
	got := map[string]string{}
	for _, f := range files {
		b, _ := os.ReadFile(f)
		var r struct{ ID, Status string }
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatal(err)
		}
		got[r.ID] = r.Status
	}
	return got
}

func TestAllCapabilities(t *testing.T) {
	got := runExps(t, "full")
	want := map[string]string{"T1": "PASS", "T2": "PASS", "T3": "PASS", "T4": "PASS", "T5": "PASS", "T6": "PASS", "T7": "PASS", "T8": "PASS"}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s = %q, want %q", id, got[id], w)
		}
	}
}

func TestNoRunNoPolicy(t *testing.T) {
	got := runExps(t, "norun")
	for id, w := range map[string]string{"T1": "PASS", "T2": "SKIP", "T3": "PASS", "T4": "SKIP", "T6": "PASS", "T8": "SKIP"} {
		if got[id] != w {
			t.Errorf("%s = %q, want %q", id, got[id], w)
		}
	}
}

func TestNoPolicyIsPartial(t *testing.T) {
	if got := runExps(t, "nopolicy", "--id", "T8"); got["T8"] != "PARTIAL" {
		t.Errorf("T8 = %q, want PARTIAL", got["T8"])
	}
}

func TestRegistrySkipsNetwork(t *testing.T) {
	if got := runExps(t, "registry", "--id", "T8"); got["T8"] != "SKIP" {
		t.Errorf("T8 = %q, want SKIP", got["T8"])
	}
}

func TestDigestAndCacheDegradations(t *testing.T) {
	if got := runExps(t, "nondet", "--id", "T6"); got["T6"] != "PARTIAL" {
		t.Errorf("T6 = %q, want PARTIAL when only the timestamp differs", got["T6"])
	}
	if got := runExps(t, "nondetlayers", "--id", "T6"); got["T6"] != "FAIL" {
		t.Errorf("T6 = %q, want FAIL when the layers differ", got["T6"])
	}
	if got := runExps(t, "badblock", "--id", "T8"); got["T8"] != "FAIL" {
		t.Errorf("T8 = %q, want FAIL when the build error is not a network block", got["T8"])
	}
	if got := runExps(t, "nocache", "--id", "T3"); got["T3"] != "FAIL" {
		t.Errorf("T3 = %q, want FAIL when the second build is not faster and nothing is cached", got["T3"])
	}
	if got := runExps(t, "nocacheinfo", "--id", "T3"); got["T3"] != "PARTIAL" {
		t.Errorf("T3 = %q, want PARTIAL when CachedSteps is unknown", got["T3"])
	}
	if got := runExps(t, "daemon", "--id", "T7"); got["T7"] != "PARTIAL" {
		t.Errorf("T7 = %q, want PARTIAL when a daemon is needed", got["T7"])
	}
}

func TestT5NeedsT1(t *testing.T) {
	if got := runExps(t, "full", "--id", "T5"); got["T5"] != "SKIP" {
		t.Errorf("T5 alone = %q, want SKIP (dependency T1 not run)", got["T5"])
	}
}

func TestLastSelected(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, "T8"},
		{[]string{"--id", "T1,T3"}, "T3"},
		{[]string{"--id=T2"}, "T2"},
		{[]string{"--domain", "build"}, "T6"},
		{[]string{"--results", "x", "--domain", "build,load"}, "T6"},
	} {
		if got := lastSelected(c.args); got != c.want {
			t.Errorf("lastSelected(%v) = %s, want %s", c.args, got, c.want)
		}
	}
}

func TestDiffJSON(t *testing.T) {
	got, err := diffJSON(
		[]byte(`{"created":"a","history":[{"created":"a","created_by":"x"}],"rootfs":{"diff_ids":["1"]}}`),
		[]byte(`{"created":"b","history":[{"created":"b","created_by":"x"}],"rootfs":{"diff_ids":["1"]}}`))
	if err != nil || strings.Join(got, ",") != "created,history[0].created" {
		t.Errorf("diffJSON = %v, %v", got, err)
	}
}
