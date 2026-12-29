package render

import (
	"bytes"
	"testing"
	"time"

	"la-boiste/internal/environment"
)

func TestStatus(t *testing.T) {
	var out bytes.Buffer

	s := environment.Status{
		Name:    "demo",
		Sandbox: "stopped",
		Images:  map[string]environment.ImageState{"sandbox": environment.ImageStale, "mcp-git": environment.ImageCurrent},
		Built:   map[string]string{"mcp-git": "0123456789abcdef"},
		Stale: []environment.StaleItem{
			{Item: environment.StaleSandbox},
			{Item: environment.StaleConfiguration},
			{Item: environment.StaleVolume + "demo@cache", Reason: "dir on the Host, the file declares disk 512 MiB"},
		},
	}
	Status(New(&out, &out, "never"), s)

	expected := `demo  stopped

! Sandbox            stopped    its configuration changed: start recreates it
! Volume  demo@cache changed    dir on the Host, the file declares disk 512 MiB
! Config             changed    the file changed since the start
┌ Daemon · not running
└─
┌ Images · 2
│ ! sandbox  stale       its inputs changed
│   mcp-git  up to date  0123456789ab
└─

  la-boiste plan demo   show the changes
  la-boiste start demo  apply them
`
	if got := out.String(); got != expected {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}

func TestList(t *testing.T) {
	var out bytes.Buffer
	List(New(&out, &out, "never"), []environment.Summary{
		{Name: "a", Status: "running", Uptime: 2 * time.Hour, File: "/x/Boistefile"},
		{Name: "bb", Status: "stopped", Changes: 3},
		{Name: "c", Status: "stopped", Changes: -1},
		{Name: "d", Status: "never-started", Changes: -1},
	})

	expected := `NAME  STATUS         CHANGES     FILE
a     Up 2 hours     up to date  /x/Boistefile
bb    Stopped        3 to apply
c     Stopped        file gone
d     Never started  -
`
	if got := out.String(); got != expected {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}

// A step shows the time it took or the uptime, then its detail.
func TestEnvironmentStepExtra(t *testing.T) {
	tests := []struct {
		name     string
		step     environment.Step
		expected string
	}{
		{"detail only", environment.Step{Detail: "replaced"}, "replaced"},
		{"short time", environment.Step{Took: 300 * time.Millisecond}, "0.3s"},
		{"long time and detail", environment.Step{Took: 76*time.Second + 400*time.Millisecond, Detail: "9aab", Bytes: 307 << 20}, "1m16s   9aab · 307.0 MiB"},
		{"size only", environment.Step{Bytes: 10 << 20}, "10.0 MiB"},
		{"uptime", environment.Step{Uptime: 12*time.Minute + 5*time.Second}, "already, up 12 minutes"},
		{"one hour", environment.Step{Uptime: time.Hour}, "already, up 1 hour"},
		{"days", environment.Step{Uptime: 50 * time.Hour}, "already, up 2 days"},
		{"under a second", environment.Step{Uptime: time.Millisecond}, "already, up less than a second"},
		{"unknown uptime", environment.Step{Uptime: environment.UptimeUnknown}, "already, up a moment"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EnvironmentStep(tt.step).Extra; got != tt.expected {
				t.Errorf("Extra = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestBuildReason(t *testing.T) {
	for reason, expected := range map[environment.BuildReason]string{
		environment.ReasonMissing: "not built yet",
		environment.ReasonStale:   "its inputs changed",
		environment.ReasonRebuild: "rebuild",
		environment.ReasonAll:     "--all",
	} {
		if got := BuildReason(reason); got != expected {
			t.Errorf("BuildReason(%d) = %q, want %q", reason, got, expected)
		}
	}
}

func TestBuilt(t *testing.T) {
	tests := []struct {
		name     string
		result   environment.BuildResult
		expected string
	}{
		{"one image", environment.BuildResult{Skipped: 1}, "\n0 image(s) built, 1 up to date. la-boiste start uses it.\n"},
		{"several images", environment.BuildResult{Built: 2, Skipped: 1}, "\n2 image(s) built, 1 up to date. la-boiste start uses them.\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if Built(New(&out, &out, "never"), tt.result); out.String() != tt.expected {
				t.Errorf("Built = %q, want %q", out.String(), tt.expected)
			}
		})
	}
}

// Started gives the commands to use the environment; BuildFailed gives the
// end of the log and its path.
func TestStartedAndBuildFailed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		print func(*Terminal)
		want  string
	}{
		{
			name:  "started",
			print: func(u *Terminal) { Started(u, "demo", 1500*time.Millisecond, "/state/demo/ssh_config", nil) },
			want: "\ndemo is running (1.5s).\n  la-boiste ssh   open a shell in the sandbox\n" +
				"  la-boiste stop  stop it\n  ssh config: /state/demo/ssh_config\n",
		},
		{
			name: "started with MCP servers",
			print: func(u *Terminal) {
				Started(u, "demo", 1500*time.Millisecond, "/state/demo/ssh_config", []environment.MCPServer{{Name: "a", State: "idle"}, {Name: "b", State: "idle"}})
			},
			want: "┌ MCP servers · 2 on the Host · all idle\n│   a\n│   b\n└─ idle: one process starts for each connection.\n" +
				"\ndemo is running (1.5s).\n  la-boiste ssh   open a shell in the sandbox\n" +
				"  la-boiste stop  stop it\n  ssh config: /state/demo/ssh_config\n",
		},
		{
			name: "start steps",
			print: func(u *Terminal) {
				u.StartStep(EnvironmentStep(environment.Step{Outcome: environment.OutcomeDone, Kind: "Image", Name: "sandbox", Action: "Built", Took: 76 * time.Second}))
				u.StartStep(EnvironmentStep(environment.Step{Outcome: environment.OutcomeSkipped, Kind: "Sandbox", Name: "demo", Action: "Running"}))
				u.StartStep(EnvironmentStep(environment.Step{Outcome: environment.OutcomeWarned, Kind: "Volume", Name: "v", Action: "Kept"}))
			},
			want: "  Image   sandbox        Built      1m16s\n– Sandbox demo           Running\n! Volume  v              Kept\n",
		},
		{
			name:  "build failed",
			print: func(u *Terminal) { BuildFailed(u, "/state/demo/build.log", []string{"step 1", "exit 1"}) },
			want:  "    step 1\n        exit 1\n        full log: /state/demo/build.log\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer

			tt.print(New(&out, &out, "never"))

			if got := out.String(); got != tt.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

// A running environment: the services of the daemon, the images in msb, the
// MCP servers, and a verdict that counts the problems.
func TestStatusRunning(t *testing.T) {
	var out bytes.Buffer

	s := environment.Status{
		Name:       "demo",
		Ready:      true,
		Sandbox:    "running",
		Setup:      environment.SetupFailed,
		SetupError: "docker info: no answer\nmore",
		Uptime:     12 * time.Minute,
		Images: map[string]environment.ImageState{
			"sandbox": environment.ImageCurrent, "mcp-git": environment.ImageReference, "mcp-web": environment.ImageReference,
		},
		Built: map[string]string{"sandbox": "0123456789abcdef"},
		ImageRefs: map[string]environment.ImageRef{
			"sandbox": {Ref: "lb-demo-sandbox:0123", Present: true, Bytes: 300 << 20, Created: time.Now().Add(-8*time.Hour - time.Minute)},
			"mcp-git": {Ref: "alpine/git", Present: true, Bytes: 36 << 20},
			"mcp-web": {Ref: "web:1"},
		},
		Services: []environment.Service{
			{Name: "registry", State: environment.ServiceRunning, Detail: "127.0.0.1:5000", Requests: 87, Bytes: 1258291},
			{Name: "mcp", State: environment.ServiceRunning, Detail: "3 server(s), 2 stdio process(es)"},
		},
		MCP: []environment.MCPServer{
			{Name: "git", MicroVM: "running", State: "up", Processes: 2},
			{Name: "mem", State: "idle"},
			{Name: "web", MicroVM: "absent", HTTP: true, State: "dead"},
		},
		Stale: []environment.StaleItem{},
	}
	s.Daemon.Running, s.Daemon.PID = true, 42
	Status(New(&out, &out, "never"), s)

	expected := `demo  running, up 12 minutes, 2 problem(s)

✗ Sandbox  running    setup failed: docker info: no answer
┌ Daemon · 2 services running  pid 42
│   registry  running  127.0.0.1:5000, 1.2 MiB transferred, 87 requests
│   mcp       running  3 server(s), 2 stdio process(es)
└─
┌ Images · 3
│   sandbox  up to date  0123456789ab  300.0 MiB  8 hours ago
│   mcp-git  pulled      alpine/git    36.0 MiB
│   mcp-web  not pulled  web:1
└─
┌ MCP servers · 3 · 1 down
│   git  running      MicroVM running  2 processes
│   mem  idle         Host
│ ✗ web  down         MicroVM absent   see la-boiste logs, la-boiste start runs it again, image not pulled
└─
`
	if got := out.String(); got != expected {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}

// A stopped environment: its services and its MCP servers do not run, and
// that is not a problem.
func TestStatusStoppedServices(t *testing.T) {
	var out bytes.Buffer

	s := environment.Status{
		Name:     "demo",
		Sandbox:  "stopped",
		Services: []environment.Service{{Name: "mcp", State: environment.ServiceNotRunning}},
		MCP:      []environment.MCPServer{{Name: "git", MicroVM: "absent"}},
	}
	Status(New(&out, &out, "never"), s)

	expected := `demo  stopped

– Sandbox  stopped
┌ Daemon · not running
│   mcp  not running
└─
┌ MCP servers · 1
│   git  not running  MicroVM absent
└─

  la-boiste start demo
`
	if got := out.String(); got != expected {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}

// A daemon that answers in an unknown form is one problem, on the Daemon
// line.
func TestStatusUnreadable(t *testing.T) {
	s := environment.Status{Sandbox: "stopped"}
	s.Daemon.Running, s.Daemon.PID, s.Daemon.Unreadable = true, 42, true

	want := "✗ unreadable answer: restart the sandbox with la-boiste stop, then start"
	if got := daemonGrouped(Pen(false), s).Body; got[0] != want || s.Problems() != 1 {
		t.Errorf("got %+v and %d problem(s), want %+v and 1", got, s.Problems(), want)
	}
}

// The Sandbox line tells the setup of a running sandbox, and keeps the
// warning of a stale one.
func TestStatusSandboxSetup(t *testing.T) {
	tests := []struct {
		setup string
		stale bool
		want  Step
	}{
		{environment.SetupDone, false, Step{Sym: Done, Kind: "Sandbox", Verb: "running", Extra: "ready"}},
		{environment.SetupPending, false, Step{Sym: Warn, Kind: "Sandbox", Verb: "running", Extra: "preparing"}},
		{"", false, Step{Sym: Done, Kind: "Sandbox", Verb: "running"}},
		{environment.SetupDone, true, Step{Sym: Warn, Kind: "Sandbox", Verb: "running", Extra: "ready   its configuration changed: start recreates it"}},
	}

	for _, tt := range tests {
		s := environment.Status{Sandbox: "running", Ready: true, Setup: tt.setup}
		s.Daemon.Running = true

		if tt.stale {
			s.Stale = []environment.StaleItem{{Item: environment.StaleSandbox}}
		}

		if st := sandboxStep(s); st != tt.want {
			t.Errorf("setup %q, stale %v: %+v, want %+v", tt.setup, tt.stale, st, tt.want)
		}
	}
}

// A MicroVM that runs is not a sandbox that runs: the daemon must be ready.
func TestStatusSandboxWithoutReadyDaemon(t *testing.T) {
	for _, tt := range []struct {
		daemon bool
		setup  string
		want   Step
	}{
		{true, environment.SetupPending, Step{Sym: Warn, Kind: "Sandbox", Verb: "starting", Extra: "preparing"}},
		{true, "", Step{Sym: Warn, Kind: "Sandbox", Verb: "starting"}},
		{true, environment.SetupFailed, Step{Sym: Failed, Kind: "Sandbox", Verb: "starting", Extra: "setup failed: "}},
		{false, "", Step{Sym: Warn, Kind: "Sandbox", Verb: "down", Extra: "its MicroVM runs without the daemon: run la-boiste start"}},
	} {
		s := environment.Status{Sandbox: "running", Setup: tt.setup}
		s.Daemon.Running = tt.daemon

		if got := sandboxStep(s); got != tt.want {
			t.Errorf("daemon %v, setup %q: %+v, want %+v", tt.daemon, tt.setup, got, tt.want)
		}
	}
}
