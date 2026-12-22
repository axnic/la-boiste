package main

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/render"
	"la-boiste/internal/runtime/state"
)

// fakeReporter records what an action reports.
type fakeReporter struct {
	steps       []render.Step
	infos, warn []string
}

func (f *fakeReporter) Step(s render.Step)     { f.steps = append(f.steps, s) }
func (f *fakeReporter) Steps(s ...render.Step) { f.steps = append(f.steps, s...) }
func (f *fakeReporter) Info(s string)          { f.infos = append(f.infos, s) }
func (f *fakeReporter) Warn(s string)          { f.warn = append(f.warn, s) }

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

// stopSteps stops a running daemon and reports the two steps, without printing.
func TestStopStepsReports(t *testing.T) {
	dir := state.Dir(t.TempDir())
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "LB_TEST_DAEMON="+string(dir))
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill() //nolint:errcheck // test
	if l, _ := bufio.NewReader(out).ReadString('\n'); l != "ready\n" {
		t.Fatalf("helper: %q", l)
	}
	go cmd.Wait() //nolint:errcheck // reap the helper so that its lock goes

	if alive, _ := dir.Alive(); !alive {
		t.Fatal("the helper daemon is not alive")
	}
	rep := &fakeReporter{}
	e := &environment{spec: &config.Spec{Name: "x"}, dir: dir, rep: rep}
	if err := e.stopSteps(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(rep.steps) != 2 || rep.steps[0].Kind != "Sandbox" || rep.steps[0].Verb != "Stopped" || rep.steps[1].Kind != "Daemon" || rep.steps[1].Sym != render.Done {
		t.Errorf("steps = %+v", rep.steps)
	}
	if len(rep.infos)+len(rep.warn) != 0 {
		t.Errorf("unexpected output: %q %q", rep.infos, rep.warn)
	}
}
