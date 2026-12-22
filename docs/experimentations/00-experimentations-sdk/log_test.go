package experiment

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func named(id, name string, run func(*E)) fake {
	return fake{Info{ID: id, Name: name, Domain: "log"}, run}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var levels = named("T1", "levels", func(e *E) {
	e.Debug("debug line")
	e.Log("info line")
	e.Warn("warn line")
	e.Logger().Error("error line")
	e.Measure("size", 2.5, "MiB")
	e.Step("ok", func() error { return nil })
})

func TestLoggerAttributesLevelsAndLifecycle(t *testing.T) {
	dir := t.TempDir()
	run(t, options{results: dir}, levels)
	log := readFile(t, filepath.Join(dir, "T1_levels.txt"))
	for _, want := range []string{
		"][I][log][T1][-] experimentation start name=levels",
		"][I][log][T1][run] info line\n",
		"][W][log][T1][run] warn line\n",
		"][E][log][T1][run] error line\n",
		"][I][log][T1][run] measure name=size value=2.5 unit=MiB",
		"][I][log][T1][ok] step end status=PASS duration_ms=",
		"][I][log][T1][run] phase start",
		"][I][log][T1][-] experimentation end status=PASS duration_ms=",
	} {
		if !strings.Contains(log, want) {
			t.Errorf("log lacks %q:\n%s", want, log)
		}
	}
	if strings.Contains(log, "debug line") {
		t.Error("DEBUG line written at the default level")
	}
	dir = t.TempDir()
	run(t, options{results: dir, logLevel: -4}, levels)
	if !strings.Contains(readFile(t, filepath.Join(dir, "T1_levels.txt")), "][D][log][T1][run] debug line") {
		t.Error("DEBUG line missing at level debug")
	}
}

func TestExecStreamsOutputWhileRunning(t *testing.T) {
	dir := t.TempDir()
	stream := named("T2", "stream", func(e *E) {
		done := make(chan struct{})
		go func() {
			defer close(done)
			e.Exec("slow", "sh", "-c", "echo first; sleep 2; echo second")
		}()
		seen := false
		for deadline := time.Now().Add(1500 * time.Millisecond); time.Now().Before(deadline) && !seen; time.Sleep(20 * time.Millisecond) {
			b, _ := os.ReadFile(filepath.Join(dir, "T2_stream.txt"))
			seen = strings.Contains(string(b), "][D][log][T2][run] first stream=stdout name=slow")
		}
		finished := false
		select {
		case <-done:
			finished = true
		default:
		}
		<-done
		e.Step("first line logged while the command runs", func() error {
			if !seen || finished {
				return errors.New("first line not visible before the command ended")
			}
			return nil
		})
	})
	rs := run(t, options{results: dir, logLevel: -4}, stream)
	if rs[0].Status != statusPass {
		t.Fatalf("status = %s, steps = %+v", rs[0].Status, rs[0].Steps)
	}
	log := readFile(t, filepath.Join(dir, "T2_stream.txt"))
	if !strings.Contains(log, "exec end name=slow exit=0 duration_ms=") {
		t.Errorf("exec end missing:\n%s", log)
	}
}

func TestExecTimeout(t *testing.T) {
	dir := t.TempDir()
	hang := named("T3", "timeout", func(e *E) {
		_, err := e.Exec("hang", "sleep", "5")
		e.Step("timeout error", func() error {
			if err == nil || !strings.Contains(err.Error(), "timeout") {
				return errors.New("no timeout error")
			}
			return nil
		})
	})
	rs := run(t, options{results: dir, execTimeout: 200 * time.Millisecond}, hang)
	if rs[0].Status != statusPass {
		t.Fatalf("status = %s, steps = %+v", rs[0].Status, rs[0].Steps)
	}
	if !strings.Contains(readFile(t, filepath.Join(dir, "T3_timeout.txt")), "][W][log][T3][run] exec end name=hang") {
		t.Error("non-zero exit code not logged at WARN")
	}
}

func TestRunLogAndVerbose(t *testing.T) {
	dir := t.TempDir()
	var out, errb bytes.Buffer
	run(t, options{results: dir, verbose: true, out: &out, stderr: &errb}, levels)
	runLog := readFile(t, filepath.Join(dir, "run.txt"))
	for _, want := range []string{"[-][-][select] selection", "[-][-][order] order ids=[T1]", "[-][-][summary] summary written"} {
		if !strings.Contains(runLog, want) {
			t.Errorf("run.txt lacks %q:\n%s", want, runLog)
		}
	}
	if !strings.Contains(errb.String(), "[log][T1][-] experimentation start") || !strings.Contains(errb.String(), "[-][-][select]") {
		t.Errorf("verbose output lacks the log lines:\n%s", errb.String())
	}
	if !strings.HasPrefix(out.String(), "PASS    T1 levels ") || !strings.Contains(out.String(), "PASS: 1, FAIL: 0") {
		t.Errorf("progress output = %q", out.String())
	}
	// Without Verbose, the console stream stays empty.
	errb.Reset()
	run(t, options{stderr: &errb}, levels)
	if errb.Len() != 0 {
		t.Errorf("stderr written without --verbose: %q", errb.String())
	}
}
