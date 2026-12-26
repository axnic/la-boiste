package environment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/daemon"
	"la-boiste/internal/runtime/state"
)

func TestSandboxStale(t *testing.T) {
	dir := state.Dir(t.TempDir())

	env := &Environment{Spec: &config.Spec{}, Dir: dir}
	if env.sandboxStale("running") {
		t.Error("no hash file: not stale")
	}

	if err := dir.WriteFile(state.SandboxHash, []byte(env.Spec.SandboxHash())); err != nil {
		t.Fatal(err)
	}

	if env.sandboxStale("running") {
		t.Error("same configuration: not stale")
	}

	for name, mod := range map[string]func(*config.Spec){
		"network":   func(s *config.Spec) { s.AllowOutbound = []string{"a.example.com"} },
		"resources": func(s *config.Spec) { s.Sandbox.Resources.CPUs = 4 },
		"mounts":    func(s *config.Spec) { s.Sandbox.Mounts = map[string]config.Volume{"/x": {Name: "x"}} },
		"env":       func(s *config.Spec) { s.Sandbox.Env = map[string]config.Value{"A": {Literal: "1"}} },
	} {
		env.Spec = &config.Spec{}
		mod(env.Spec)

		if !env.sandboxStale("running") {
			t.Errorf("%s change not detected", name)
		}

		if env.sandboxStale("absent") {
			t.Errorf("%s: no sandbox, nothing to be stale", name)
		}
	}
}

// fakeSandbox makes sandboxStatus give status for one test.
func fakeSandbox(t *testing.T, status string) {
	t.Helper()

	saved, savedUptime := sandboxStatus, sandboxUptime

	t.Cleanup(func() { sandboxStatus, sandboxUptime = saved, savedUptime })

	sandboxStatus = func(context.Context, string) string { return status }
	sandboxUptime = func(context.Context, string) (time.Duration, bool) { return sandboxUp, status == sandboxRunning }
}

// sandboxUp is the uptime of a running sandbox of fakeSandbox.
const sandboxUp = 42 * time.Minute

// Status tells what the next start changes: the stale images and the
// configuration of the last start.
func TestStatus(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	fakeSandbox(t, "stopped")
	fakeImages(t, map[string]ImageState{"sandbox": ImageStale, "mcp-git": ImageCurrent})

	env := demo(t)
	if err := env.Dir.WriteFile(state.Frozen, []byte(`{"name":"other"}`)); err != nil {
		t.Fatal(err)
	}

	s := env.Status(t.Context())

	wantStale := []StaleItem{
		{Item: StaleConfiguration, Reason: "the file changed since start: run la-boiste start"},
		{Item: "image sandbox", Reason: "its inputs changed: la-boiste start rebuilds it"},
	}
	if !slices.Equal(s.Stale, wantStale) || s.IsUp() || s.Sandbox != "stopped" {
		t.Errorf("Status = %+v", s)
	}

	wantImages := map[string]ImageState{"sandbox": ImageStale, "mcp-git": ImageCurrent, "mcp-ref": ImageReference}
	if !maps.Equal(s.Images, wantImages) || s.Built["mcp-git"] != "0123456789abcdef" || s.Built["mcp-ref"] != "" {
		t.Errorf("images %v, built %v", s.Images, s.Built)
	}
}

func TestStatusIsUp(t *testing.T) {
	tests := []struct {
		name     string
		running  bool
		ready    bool
		expected bool
	}{
		{"ready daemon", true, true, true},
		{"starting daemon", true, false, false},
		{"no daemon", false, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Status{Ready: tt.ready}
			s.Daemon.Running = tt.running

			if got := s.IsUp(); got != tt.expected {
				t.Errorf("IsUp() = %v, want %v", got, tt.expected)
			}
		})
	}
}

// List gives one summary per environment, by name, with its status.
func TestList(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	fakeSandbox(t, "absent")
	fakeImages(t, map[string]ImageState{})

	env := load(t)
	mkState(t, "fresh", "")
	freeze(t, &config.Spec{Name: "stopped"})

	started := mkState(t, env.Spec.Name, env.File)
	if err := started.WriteFile(state.Frozen, env.json); err != nil {
		t.Fatal(err)
	}

	got := List(t.Context())

	want := []Summary{
		{Name: "fresh", Status: "never-started", Sandbox: "absent", Changes: -1},
		{Name: env.Spec.Name, File: env.File, Status: "stopped", Sandbox: "absent", Changes: 0},
		{Name: "stopped", Status: "stopped", Sandbox: "absent", Changes: -1},
	}
	slices.SortFunc(want, func(a, b Summary) int { return strings.Compare(a.Name, b.Name) })

	if !slices.Equal(got, want) {
		t.Errorf("List() =\n%+v\nwant\n%+v", got, want)
	}
}

// The uptime is the one of the sandbox, not the age of the daemon: a daemon
// that was just restarted does not reset it.
func TestUptime(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	fakeSandbox(t, sandboxRunning)
	fakeImages(t, map[string]ImageState{})

	env := load(t)

	dir := mkState(t, env.Spec.Name, env.File)
	if err := dir.WriteFile(state.Ready, nil); err != nil { // the daemon is ready now
		t.Fatal(err)
	}

	startDaemon(t, dir)

	if s := env.Status(t.Context()); s.Uptime != sandboxUp {
		t.Errorf("status uptime %v, want the one of the sandbox %v", s.Uptime, sandboxUp)
	}

	if l := List(t.Context()); len(l) != 1 || l[0].Uptime != sandboxUp {
		t.Errorf("list %+v, want the uptime of the sandbox %v", l, sandboxUp)
	}

	sandboxUptime = func(context.Context, string) (time.Duration, bool) { return 0, false }

	if s := env.Status(t.Context()); s.Uptime != UptimeUnknown {
		t.Errorf("no uptime from msb: %v, want UptimeUnknown", s.Uptime)
	}
}

// Status shows a volume of the Host with another size, and the way out.
func TestStatusVolumeMismatch(t *testing.T) {
	fakeSandbox(t, "stopped")
	fakeImages(t, map[string]ImageState{"sandbox": ImageCurrent, "mcp-git": ImageCurrent})
	fakeVolumes(t, map[string]hostVolume{"cache": {kind: "disk", sizeMiB: 512}})

	env := demo(t)
	env.Spec.Volumes = map[string]config.Volume{"cache": {Kind: "disk", Size: "1G"}}

	want := []StaleItem{{
		Item:   StaleVolume + "demo_cache",
		Reason: "disk 512 MiB on the Host, the file declares disk 1024 MiB: save its data, then la-boiste volume rm demo_cache",
	}}
	if got := env.Status(t.Context()).Stale; !slices.Equal(got, want) {
		t.Errorf("Stale = %+v, want %+v", got, want)
	}
}

// fakeAsk makes the daemon answer with answer, or fail with err.
func fakeAsk(t *testing.T, answer state.Answer, err error) {
	t.Helper()

	saved := askDaemon

	t.Cleanup(func() { askDaemon = saved })

	askDaemon = func(context.Context, state.Dir) (state.Answer, error) { return answer, err }
}

// Status gives the image of msb of each image, its presence and its size.
func TestStatusImageRefs(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	fakeSandbox(t, "stopped")
	fakeImages(t, map[string]ImageState{"sandbox": ImageMissing, "mcp-git": ImageCurrent})

	got := demo(t).Status(t.Context()).ImageRefs
	want := map[string]ImageRef{
		"sandbox": {},
		"mcp-git": {Ref: "lb-demo-mcp-git:0123456789abcdef", Present: true, Bytes: 1 << 20},
		"mcp-ref": {Ref: "alpine:3", Present: true, Bytes: 4 << 20},
	}

	if !maps.Equal(got, want) {
		t.Errorf("ImageRefs = %+v, want %+v", got, want)
	}
}

// health lists the services of the daemon and the MCP servers: from the
// answer of the daemon, or from the configuration when no daemon answers.
func TestStatusHealth(t *testing.T) {
	fakeSandbox(t, "absent")

	answer := state.Answer{
		Setup:    state.Setup{State: SetupFailed, Error: "docker info"},
		Services: []state.Health{{Name: "registry", State: ServiceRunning, Requests: 3, Bytes: 4096}, {Name: "mcp", State: ServiceRunning, Detail: "url", Servers: []state.ServerHealth{{Name: "git", State: "dead"}, {Name: "ref", State: "up", Processes: 2}}}},
	}

	tests := []struct {
		name     string
		running  bool
		err      error
		setup    state.Setup
		services []Service
		mcp      []MCPServer
		problems int
	}{
		{
			name:     "no daemon",
			services: []Service{{Name: "mcp", State: ServiceNotRunning}},
			mcp:      []MCPServer{{Name: "git", MicroVM: "absent"}, {Name: "ref", MicroVM: "absent"}},
		},
		{
			name: "no answer", running: true, err: errors.New("timeout"),
			services: []Service{{Name: "mcp", State: ServiceNoAnswer}},
			mcp:      []MCPServer{{Name: "git", MicroVM: "absent"}, {Name: "ref", MicroVM: "absent"}},
			problems: 1,
		},
		{
			name: "unreadable answer", running: true, err: fmt.Errorf("%w: bad", daemon.ErrUnreadable),
			services: []Service{},
			mcp:      []MCPServer{{Name: "git", MicroVM: "absent"}, {Name: "ref", MicroVM: "absent"}},
			problems: 1,
		},
		{
			name: "answer", running: true,
			setup:    state.Setup{State: SetupFailed, Error: "docker info"},
			services: []Service{{Name: "registry", State: ServiceRunning, Requests: 3, Bytes: 4096}, {Name: "mcp", State: ServiceRunning, Detail: "url"}},
			mcp:      []MCPServer{{Name: "git", MicroVM: "absent", State: "dead"}, {Name: "ref", MicroVM: "absent", State: "up", Processes: 2}},
			problems: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeAsk(t, answer, tt.err)

			s := Status{}
			s.Daemon.Running = tt.running
			demo(t).health(t.Context(), &s)

			setup := state.Setup{State: s.Setup, Error: s.SetupError}
			if setup != tt.setup || !slices.Equal(s.Services, tt.services) || !slices.Equal(s.MCP, tt.mcp) || s.Problems() != tt.problems {
				t.Errorf("setup %+v\nservices %+v\nmcp %+v\nproblems %d", setup, s.Services, s.MCP, s.Problems())
			}
		})
	}
}

// The counters are in the JSON of status under stable names.
func TestStatusJSONCounters(t *testing.T) {
	b, err := json.Marshal(Status{
		Services: []Service{{Name: "registry", Requests: 87, Bytes: 1258291}},
		MCP:      []MCPServer{{Name: "git", Processes: 12}},
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{`"requests":87`, `"bytes":1258291`, `"processes":12`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("%s: missing %s", b, want)
		}
	}
}

// status lists the registries of the file, with where each password is read,
// and tells a Host MCP server that no known sandbox wraps.
func TestStatusToolsets(t *testing.T) {
	fakeSandbox(t, "absent")
	fakeAsk(t, state.Answer{}, errors.New("no daemon"))

	e := demo(t)
	e.Spec.Toolset.MCP.Servers = map[string]config.MCPServer{
		"bare":    {Command: "tsh mcp connect x"},
		"nono":    {Command: "nono run --silent -- tsh mcp connect x"},
		"microvm": {Image: config.Image{Ref: "ghcr.io/x/y:1"}},
	}
	e.Spec.Toolset.Registries = map[string]config.Registry{
		"ghcr.io": {Username: "me", Push: config.Set{"ghcr.io/acme/*"}, Password: config.FromSource{From: config.Source{Env: "GHCR_TOKEN"}}},
	}

	s := Status{}
	e.health(t.Context(), &s)

	got := map[string]bool{}
	for _, m := range s.MCP {
		got[m.Name] = m.Unsandboxed
	}

	if want := map[string]bool{"bare": true, "nono": false, "microvm": false}; !maps.Equal(got, want) {
		t.Errorf("unsandboxed %v, want %v", got, want)
	}

	want := []Registry{{Host: "ghcr.io", Username: "me", Push: []string{"ghcr.io/acme/*"}, Password: config.Source{Env: "GHCR_TOKEN"}}}
	if !reflect.DeepEqual(s.Registries, want) {
		t.Errorf("registries %+v, want %+v", s.Registries, want)
	}
}
