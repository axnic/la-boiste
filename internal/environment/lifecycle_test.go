package environment

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"testing"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/state"
)

// fakeReporter records what an operation reports.
type fakeReporter struct {
	headers     []string
	steps       []Step
	infos, warn []string
}

func (f *fakeReporter) Header(verb, name string) { f.headers = append(f.headers, verb+" "+name) }
func (f *fakeReporter) Step(s Step)              { f.steps = append(f.steps, s) }
func (f *fakeReporter) Info(text string)         { f.infos = append(f.infos, text) }
func (f *fakeReporter) Warn(text string)         { f.warn = append(f.warn, text) }
func (f *fakeReporter) Build(_ string, log io.Writer) (io.Writer, func()) {
	return log, func() {}
}
func (f *fakeReporter) BuildFailed(string, []string)          {}
func (f *fakeReporter) Started(string, time.Duration, string) {}

// With LB_TEST_DAEMON set, the test binary plays a daemon: it holds the lock of
// the state directory until SIGUSR1, as the real one does.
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
		os.Exit(0)
	}

	os.Exit(m.Run())
}

// Stop stops a running daemon and reports two steps, with no header.
func TestStop(t *testing.T) {
	dir := state.Dir(t.TempDir())
	cmd := exec.Command(os.Args[0])

	cmd.Env = append(os.Environ(), "LB_TEST_DAEMON="+string(dir))

	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}

	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill() //nolint:errcheck // test

	if line, _ := bufio.NewReader(out).ReadString('\n'); line != "ready\n" {
		t.Fatalf("helper: %q", line)
	}

	go cmd.Wait() //nolint:errcheck // reap the helper so that its lock goes

	if alive, _ := dir.Alive(); !alive {
		t.Fatal("the helper daemon is not alive")
	}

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
