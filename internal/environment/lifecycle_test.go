package environment

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/image"
	"la-boiste/internal/runtime/daemon"
	"la-boiste/internal/runtime/state"
)

// fakeReporter records what an operation reports.
type fakeReporter struct {
	headers     []string
	steps       []Step
	infos, warn []string
	failedLog   string   // the log file of BuildFailed
	failedTail  []string // the end of the log of BuildFailed
}

func (f *fakeReporter) Header(verb, name string) { f.headers = append(f.headers, verb+" "+name) }
func (f *fakeReporter) Step(s Step)              { f.steps = append(f.steps, s) }
func (f *fakeReporter) Info(text string)         { f.infos = append(f.infos, text) }
func (f *fakeReporter) Warn(text string)         { f.warn = append(f.warn, text) }
func (f *fakeReporter) Build(_ string, log io.Writer) (io.Writer, func()) {
	return log, func() {}
}
func (f *fakeReporter) BuildFailed(logFile string, tail []string) {
	f.failedLog, f.failedTail = logFile, tail
}
func (f *fakeReporter) Started(string, time.Duration, string, []MCPServer) {}

// With LB_TEST_DAEMON set, the test binary plays a daemon: it holds the lock of
// the state directory until SIGUSR1, as the real one does. At SIGUSR1, it
// writes the stop files named in LB_TEST_STOP_FILES ("file=content,..."), as a
// stop sequence that failed does.
func TestMain(m *testing.M) {
	if d := os.Getenv("LB_TEST_DAEMON"); d != "" {
		f, err := os.OpenFile(d+"/daemon.lock", os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil || syscall.Flock(int(f.Fd()), syscall.LOCK_EX) != nil {
			os.Exit(1)
		}

		f.WriteString(strconv.Itoa(os.Getpid())) //nolint:errcheck // test

		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGUSR1)
		os.Stdout.WriteString("ready\n") //nolint:errcheck // test
		<-sig

		for file := range strings.SplitSeq(os.Getenv("LB_TEST_STOP_FILES"), ",") {
			if name, content, ok := strings.Cut(file, "="); ok {
				os.WriteFile(d+"/"+name, []byte(content), 0o600) //nolint:errcheck // test
			}
		}

		os.Exit(0)
	}

	// No test reads the volumes of the real msb: a test that needs volumes
	// gives them with fakeVolumes.
	hostVolumes = func(context.Context, string) (map[string]hostVolume, error) { return nil, nil }

	os.Exit(m.Run())
}

// startDaemon runs a helper daemon (see TestMain) that holds the lock of dir
// until SIGUSR1 or the end of the test. env adds variables to the helper.
func startDaemon(t *testing.T, dir state.Dir, env ...string) {
	t.Helper()

	cmd := exec.Command(os.Args[0])

	cmd.Env = append(append(os.Environ(), "LB_TEST_DAEMON="+string(dir)), env...)

	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}

	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = cmd.Process.Kill() }) // the helper may be gone already

	if line, _ := bufio.NewReader(out).ReadString('\n'); line != "ready\n" {
		t.Fatalf("helper: %q", line)
	}

	go cmd.Wait() //nolint:errcheck // reap the helper so that its lock goes

	if alive, _ := dir.Alive(); !alive {
		t.Fatal("the helper daemon is not alive")
	}
}

// Stop stops a running daemon and reports two steps, with no header.
func TestStop(t *testing.T) {
	dir := state.Dir(t.TempDir())
	startDaemon(t, dir)

	rep := &fakeReporter{}

	env := &Environment{Spec: &config.Spec{Name: "x"}, Dir: dir}
	if err := env.Stop(t.Context(), rep); err != nil {
		t.Fatal(err)
	}

	steps := rep.steps
	if len(steps) != 2 || steps[0].Kind != "Sandbox" || steps[0].Action != "Stopped" || steps[1].Kind != "Daemon" || steps[1].Outcome != OutcomeDone {
		t.Errorf("steps = %+v", steps)
	}

	if len(rep.headers)+len(rep.infos)+len(rep.warn) != 0 {
		t.Errorf("unexpected output: %q %q %q", rep.headers, rep.infos, rep.warn)
	}
}

// Stop gives the outcome of the stop sequence of the daemon: the processes
// it killed as a warning, its failure as the error.
func TestStopOutcome(t *testing.T) {
	tests := []struct {
		name  string
		files string
		err   string
		warn  []string
	}{
		{name: "killed processes", files: daemon.StopReportFile + "=msb", warn: []string{"killed, because they did not exit 30 s after TERM: msb"}},
		{name: "failed stop", files: daemon.StopErrorFile + "=sandbox did not stop", err: "sandbox did not stop"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := state.Dir(t.TempDir())
			startDaemon(t, dir, "LB_TEST_STOP_FILES="+tt.files)

			rep := &fakeReporter{}
			env := &Environment{Spec: &config.Spec{Name: "x"}, Dir: dir}

			err := env.Stop(t.Context(), rep)
			if tt.err == "" && err != nil || tt.err != "" && (err == nil || err.Error() != tt.err) {
				t.Errorf("Stop = %v, want %q", err, tt.err)
			}

			if !slices.Equal(rep.warn, tt.warn) || dir.Exists(daemon.StopReportFile) {
				t.Errorf("warnings %q, want %q; the report must be shown once", rep.warn, tt.warn)
			}
		})
	}
}

// Stop of an environment that does not run says so, and stops nothing.
func TestStopNotRunning(t *testing.T) {
	fakeSandbox(t, "stopped")

	rep := &fakeReporter{}
	env := &Environment{Spec: &config.Spec{Name: "demo"}, Dir: state.Dir(t.TempDir())}

	if err := env.Stop(t.Context(), rep); err != nil {
		t.Fatal(err)
	}

	want := []Step{{Outcome: OutcomeSkipped, Kind: "Sandbox", Name: "demo", Action: "Stopped", Detail: "it was not running"}}
	if !slices.Equal(rep.steps, want) || len(rep.headers) != 0 {
		t.Errorf("steps %+v, headers %q", rep.steps, rep.headers)
	}
}

// Remove refuses an environment whose daemon runs, and keeps its state.
func TestRemoveRunning(t *testing.T) {
	dir := state.Dir(t.TempDir())
	startDaemon(t, dir)

	env := &Environment{Spec: &config.Spec{Name: "x"}, Dir: dir}
	if steps, err := env.Remove(t.Context()); !errors.Is(err, ErrRunning) || len(steps) != 0 {
		t.Errorf("Remove = %+v, %v; want ErrRunning", steps, err)
	}

	if _, err := os.Stat(string(dir)); err != nil {
		t.Errorf("the state is gone: %v", err)
	}
}

// Start of an environment that runs its current configuration changes
// nothing: it tells how long the sandbox has been up.
func TestStartAlreadyRunning(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	fakeSandbox(t, "running")
	fakeImages(t, map[string]ImageState{})

	env := load(t)

	dir := mkState(t, env.Spec.Name, env.File)
	for name, content := range map[string][]byte{state.Frozen: env.json, state.Ready: nil} {
		if err := dir.WriteFile(name, content); err != nil {
			t.Fatal(err)
		}
	}

	startDaemon(t, dir)

	rep := &fakeReporter{}
	if err := env.Start(t.Context(), rep); err != nil {
		t.Fatal(err)
	}

	if len(rep.steps) != 1 || rep.steps[0].Action != "Running" || rep.steps[0].Uptime != sandboxUp || len(rep.headers) != 1 {
		t.Errorf("steps %+v, headers %q", rep.steps, rep.headers)
	}
}

// With no start before, there is nothing to start again.
func TestReviveNeverStarted(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	env := load(t)
	mkState(t, env.Spec.Name, env.File)

	if _, err := env.Revive(); err == nil || !strings.Contains(err.Error(), "run la-boiste start") {
		t.Errorf("Revive = %v, want a refusal", err)
	}
}

// A start with no build applies all but the images: it keeps the sandbox when
// only its image changed.
func TestKeepImages(t *testing.T) {
	tests := []struct {
		name    string
		hash    string // of the sandbox; "": the one of the last start
		change  func(*config.Spec)
		created bool // the sandbox is created again
	}{
		{"only the image", "", func(s *config.Spec) { s.Sandbox.Image.Dockerfile = &config.Dockerfile{Inline: "FROM new"} }, false},
		{"the image and the memory", "", func(s *config.Spec) {
			s.Sandbox.Image.Dockerfile = &config.Dockerfile{Inline: "FROM new"}
			s.Sandbox.Resources.Memory = "8G"
		}, true},
		{"an existing image", "", func(s *config.Spec) { s.Sandbox.Image = config.Image{Ref: "alpine:3"} }, true},
		{"an image built since", "older image", func(*config.Spec) {}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := demo(t)

			frozen, err := json.Marshal(env.Spec)
			if err != nil {
				t.Fatal(err)
			}

			for name, content := range map[string]string{state.Frozen: string(frozen), state.SandboxHash: cmp.Or(tt.hash, env.Spec.SandboxHash())} {
				if err := env.Dir.WriteFile(name, []byte(content)); err != nil {
					t.Fatal(err)
				}
			}

			tt.change(env.Spec)

			created, err := env.keepImages(env.sandboxStale(sandboxRunning))
			if err != nil || created != tt.created {
				t.Errorf("keepImages = %v, %v; want %v", created, err, tt.created)
			}

			// A second start sees nothing to apply to the sandbox that stays.
			if env.sandboxStale(sandboxRunning) != tt.created {
				t.Errorf("the sandbox is stale after: %v", !tt.created)
			}
		})
	}
}

// With no image at all, a start with no build changes nothing.
func TestStartWithoutBuildNeedsImages(t *testing.T) {
	fakeSandbox(t, sandboxAbsent)
	fakeImages(t, map[string]ImageState{"sandbox": ImageStale, "mcp-git": ImageMissing})

	missing, ok := errors.AsType[*MissingImageError](demo(t).WithoutBuild().Start(t.Context(), &fakeReporter{}))
	if !ok || missing.Image != "mcp-git" {
		t.Errorf("Start = %v, want the missing image", missing)
	}
}

// build replaces the image of a sandbox that exists: the next start sees it,
// also when only the Dockerfile changed and not the configuration.
func TestBuildMarksTheSandbox(t *testing.T) {
	for _, after := range []string{"new", "old"} {
		fakeImages(t, map[string]ImageState{"sandbox": ImageStale, "mcp-git": ImageCurrent})

		env, built := demo(t), "old"
		images.built = func(state.Dir, string) string { return built }
		images.rebuild = func(context.Context, state.Dir, string, config.Image, image.Options) (string, error) {
			built = after

			return "lb-demo:1", nil
		}

		if err := env.Dir.WriteFile(state.SandboxHash, []byte(env.Spec.SandboxHash())); err != nil {
			t.Fatal(err)
		}

		if _, err := env.Build(t.Context(), &fakeReporter{}, false); err != nil {
			t.Fatal(err)
		}

		if got := env.sandboxStale(sandboxRunning); got != (after == "new") {
			t.Errorf("image old, then %s: stale %v", after, got)
		}
	}
}

// A connection during a rebuild is refused: it would start the old sandbox.
func TestReviveDuringRebuild(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	env := load(t)
	dir := mkState(t, env.Spec.Name, env.File)

	unlock, err := dir.LockRebuild(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := env.Revive(); err == nil || !strings.Contains(err.Error(), "a rebuild of this sandbox runs") {
		t.Errorf("Revive during a rebuild = %v, want a refusal", err)
	}

	unlock()

	if unlock, err = dir.LockRevive(); err != nil {
		t.Fatalf("LockRevive after the rebuild: %v", err)
	}

	unlock()
}

// The environment runs and accepts connections during the build. Then the
// rebuild takes the lock and stops it. If it ends there, the sandbox is stale.
func TestRebuildBuildsBeforeStop(t *testing.T) {
	fakeSandbox(t, "absent")
	fakeImages(t, map[string]ImageState{"sandbox": ImageCurrent, "mcp-git": ImageCurrent})

	env := demo(t)
	startDaemon(t, env.Dir)

	probe := func() (alive, free bool) {
		alive, _ = env.Dir.Alive()

		unlock, err := env.Dir.LockRevive()
		if err == nil {
			unlock()
		}

		return alive, err == nil
	}

	builds := 0
	images.rebuild = func(context.Context, state.Dir, string, config.Image, image.Options) (string, error) {
		builds++

		if alive, free := probe(); !alive || !free {
			t.Errorf("during the build: daemon alive %v, lock free %v; want both", alive, free)
		}

		return "lb-demo:1", nil
	}

	// Read before the stop, then by the start: there it must fail, or the test
	// binary runs as daemon.
	stopped := errors.New("end of the test")
	images.state = func(state.Dir, string, config.Image) (string, error) {
		alive, free := probe()
		if alive && free {
			return string(ImageCurrent), nil
		}

		if alive || free {
			t.Errorf("at the start: daemon alive %v, lock free %v; want neither", alive, free)
		}

		return "", stopped
	}

	o := &operation{Environment: env, rep: &fakeReporter{}, verb: "Rebuilding"}
	if err := o.rebuild(t.Context(), nil, true, ""); !errors.Is(err, stopped) || builds == 0 {
		t.Fatalf("rebuild = %v after %d builds, want the error of the start", err, builds)
	}

	if _, free := probe(); !free {
		t.Error("the lock stays after the rebuild")
	}

	if !env.sandboxStale(sandboxRunning) {
		t.Error("the sandbox of the older image is not stale")
	}
}

// A stale sandbox is replaced also when the image of an MCP server is stale.
func TestStartStaleSandboxAndServer(t *testing.T) {
	fakeSandbox(t, "stopped")
	fakeImages(t, map[string]ImageState{"sandbox": ImageCurrent, "mcp-git": ImageStale})

	env := demo(t)
	for name, content := range map[string]string{state.SandboxHash: "older image", "known_hosts": "old key"} {
		if err := env.Dir.WriteFile(name, []byte(content)); err != nil {
			t.Fatal(err)
		}
	}

	images.rebuild = func(context.Context, state.Dir, string, config.Image, image.Options) (string, error) {
		fakeSandbox(t, sandboxAbsent) // nothing to remove from msb

		return "lb-demo:1", nil
	}

	stopped := errors.New("end of the test") // before the start: it would run the test binary
	images.state = func(state.Dir, string, config.Image) (string, error) {
		if env.Dir.Exists("known_hosts") {
			return string(ImageCurrent), nil
		}

		return "", stopped
	}

	if err := env.Start(t.Context(), &fakeReporter{}); !errors.Is(err, stopped) {
		t.Errorf("Start = %v, want a new sandbox", err)
	}
}

// failBuilds makes every build fail, and records the images built.
func failBuilds(t *testing.T, built *[]string) {
	t.Helper()

	images.rebuild = func(_ context.Context, _ state.Dir, name string, _ config.Image, _ image.Options) (string, error) {
		*built = append(*built, name)

		return "", errors.New("exit status 1")
	}
}

// Start and Rebuild build before they start anything: a failed build leaves
// no frozen copy, so no daemon can start with it.
func TestStartFailedBuild(t *testing.T) {
	tests := []struct {
		name    string
		states  map[string]ImageState
		run     func(*Environment, Reporter) error
		header  string
		builds  []string
		running bool   // a daemon runs before: it must still run after
		frozen  string // the configuration of the last start
	}{
		{
			name:   "start builds a missing image",
			states: map[string]ImageState{"sandbox": ImageMissing, "mcp-git": ImageCurrent},
			run:    func(e *Environment, rep Reporter) error { return e.Start(t.Context(), rep) },
			header: "Starting demo",
			builds: []string{"sandbox"},
		},
		{
			name:   "start rebuilds a stale image",
			states: map[string]ImageState{"sandbox": ImageCurrent, "mcp-git": ImageStale},
			run:    func(e *Environment, rep Reporter) error { return e.Start(t.Context(), rep) },
			header: "Updating demo",
			builds: []string{"mcp-git"},
		},
		{
			name:    "a new image that does not build leaves the daemon running",
			states:  map[string]ImageState{"sandbox": ImageCurrent, "mcp-git": ImageMissing},
			run:     func(e *Environment, rep Reporter) error { return e.Start(t.Context(), rep) },
			header:  "Updating demo",
			builds:  []string{"mcp-git"},
			running: true,
			frozen:  `{"name":"old"}`,
		},
		{
			name:    "a failed rebuild leaves the daemon running",
			states:  map[string]ImageState{"sandbox": ImageCurrent, "mcp-git": ImageCurrent},
			run:     func(e *Environment, rep Reporter) error { return e.Rebuild(t.Context(), rep) },
			header:  "Rebuilding demo",
			builds:  []string{"sandbox"},
			running: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeSandbox(t, "absent")
			fakeImages(t, tt.states)

			var built []string
			failBuilds(t, &built)

			env := demo(t)
			if tt.running {
				startDaemon(t, env.Dir)
			}

			if tt.frozen != "" {
				if err := env.Dir.WriteFile(state.Frozen, []byte(tt.frozen)); err != nil {
					t.Fatal(err)
				}
			}

			rep := &fakeReporter{}

			var buildErr *BuildError
			if err := tt.run(env, rep); !errors.As(err, &buildErr) {
				t.Fatalf("err = %v, want a BuildError", err)
			}

			frozen, _ := env.Dir.Read(state.Frozen)
			if !slices.Equal(built, tt.builds) || !slices.Equal(rep.headers, []string{tt.header}) || frozen != tt.frozen {
				t.Errorf("built %q, headers %q, frozen %q", built, rep.headers, frozen)
			}

			if alive, _ := env.Dir.Alive(); alive != tt.running {
				t.Errorf("daemon alive = %v, want %v", alive, tt.running)
			}
		})
	}
}

// Revive waits for a daemon that runs and is ready.
func TestReviveRunning(t *testing.T) {
	dir := state.Dir(t.TempDir())
	if err := dir.WriteFile(state.Ready, nil); err != nil {
		t.Fatal(err)
	}

	startDaemon(t, dir)

	env := &Environment{Spec: &config.Spec{Name: "demo"}, Dir: dir}
	if _, err := env.Revive(); err != nil {
		t.Errorf("Revive = %v", err)
	}
}

// A wait written as a bare number is a count of nanoseconds: guard the units.
func TestWaitsAreInSeconds(t *testing.T) {
	for name, d := range map[string]time.Duration{"readyWait": readyWait, "stopWait": stopWait} {
		if d < time.Second {
			t.Errorf("%s = %v, want at least one second", name, d)
		}
	}
}

// Remove gives the size of each image that it removes: the sandbox, an MCP
// server, an image left by a rebuild.
func TestRemoveImageSizes(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	fakeSandbox(t, sandboxAbsent)
	fakeImages(t, map[string]ImageState{})
	fakeVolumes(t, nil)

	images.list = func() ([]image.Info, error) {
		return []image.Info{{Ref: "lb-x-sandbox:1", Bytes: 300 << 20}, {Ref: "lb-x-mcp-git:2", Bytes: 10 << 20}, {Ref: "lb-x-sandbox:0", Bytes: 5 << 20}}, nil
	}
	images.remove = func(state.Dir) ([]string, error) { return []string{"lb-x-sandbox:1", "lb-x-mcp-git:2"}, nil }
	images.prune = func(state.Dir) []string { return []string{"lb-x-sandbox:0"} }

	env := &Environment{Spec: &config.Spec{Name: "x"}, Dir: mkState(t, "x", "")}

	steps, err := env.Remove(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]int64{}

	for _, s := range steps {
		if s.Kind == "Image" {
			got[s.Name] = s.Bytes
		}
	}

	want := map[string]int64{"lb-x-sandbox:1": 300 << 20, "lb-x-mcp-git:2": 10 << 20, "lb-x-sandbox:0": 5 << 20}
	if !maps.Equal(got, want) {
		t.Errorf("image sizes %v; want %v", got, want)
	}
}
