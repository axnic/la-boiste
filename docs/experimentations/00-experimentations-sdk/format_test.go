package experiment

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

var lineFormat = regexp.MustCompile(`^\[\+\d+\.\d{3}s\]\[(D|I|W|E|F)\]\[[^\]]+\]\[[^\]]+\]\[[^\]]+\] .*$`)

func newTestHandler(buf *bytes.Buffer, domain, tx string) (*slog.Logger, *lineHandler) {
	h := newLineHandler(buf, slog.LevelDebug, time.Now(), domain, tx)
	return slog.New(h), h
}

// everything uses every kind of line: levels, steps, Exec, panic, skip, partial.
var everything = named("T7", "everything", func(e *E) {
	e.Debug("debug")
	e.Log("two\nlines")
	e.Warn("warn")
	e.Step("exec", func() error { _, err := e.Exec("echo", "echo", "a b"); return err })
	e.Step("fails", func() error { return errors.New(`bad "value" = 1`) })
	e.Step("panics", func() error { panic("boom") })
	e.Partial("partial", "half")
	e.Skip("skipped", "n/a")
	e.Measure("m", 1.5, "s")
})

func TestEveryLineMatchesTheFormat(t *testing.T) {
	dir := t.TempDir()
	dep := fake{Info{ID: "T8", Name: "dependent", Domain: "log", DependsOn: []string{"T7"}}, pass}
	run(t, options{results: dir, logLevel: slog.LevelDebug}, everything, dep)
	for _, name := range []string{"T7_everything.txt", "T8_dependent.txt", "run.txt"} {
		lines := strings.Split(strings.TrimRight(readFile(t, filepath.Join(dir, name)), "\n"), "\n")
		if len(lines) < 3 {
			t.Errorf("%s: only %d lines", name, len(lines))
		}
		for _, l := range lines {
			if !lineFormat.MatchString(l) {
				t.Errorf("%s: line does not match the format: %q", name, l)
			}
		}
	}
	log := readFile(t, filepath.Join(dir, "T7_everything.txt"))
	for _, want := range []string{
		"][log][T7][exec] step end status=PASS duration_ms=",
		`][E][log][T7][fails] step end status=FAIL duration_ms=0 error="bad \"value\" = 1"`,
		"][F][log][T7][panics] panic in panics: boom",
		"][W][log][T7][partial] step end status=PARTIAL duration_ms=0 reason=half",
		"][log][T7][-] experimentation end status=FAIL",
	} {
		if !strings.Contains(log, want) {
			t.Errorf("log lacks %q:\n%s", want, log)
		}
	}
	if !strings.Contains(readFile(t, filepath.Join(dir, "T8_dependent.txt")), `][log][T8][dependencies] step end status=SKIP duration_ms=0 reason="dependency T7 not PASS"`) {
		t.Error("dependency skip line missing")
	}
}

func TestMultiLineMessageGivesOneLinePerLine(t *testing.T) {
	var buf bytes.Buffer
	log, _ := newTestHandler(&buf, "d", "T1")
	log.Info("first\nsecond\n", "k", "v")
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %q", lines)
	}
	p1, p2 := lines[0][:strings.Index(lines[0], "] first")], lines[1][:strings.Index(lines[1], "] second")]
	if p1 != p2 {
		t.Errorf("prefixes differ: %q and %q", p1, p2)
	}
	if !strings.HasSuffix(lines[0], " first") || !strings.HasSuffix(lines[1], " second k=v") {
		t.Errorf("data must follow the last line: %q", lines)
	}
}

func TestDataValuesAreQuoted(t *testing.T) {
	var buf bytes.Buffer
	log, _ := newTestHandler(&buf, "d", "T1")
	log.Info("m", "plain", "ok", "space", "a b", "quote", `a"b`, "eq", "a=b", "empty", "", "n", 12.5, "ms", int64(3))
	want := ` plain=ok space="a b" quote="a\"b" eq="a=b" empty="" n=12.5 ms=3`
	if !strings.HasSuffix(strings.TrimSpace(buf.String()), strings.TrimSpace(want)) {
		t.Errorf("data = %q, want suffix %q", buf.String(), want)
	}
	buf.Reset()
	log.Info("no data")
	if !strings.HasSuffix(buf.String(), "] no data\n") {
		t.Errorf("a message without data has trailing text: %q", buf.String())
	}
}

func TestRunLevelLinesUseDashes(t *testing.T) {
	var buf bytes.Buffer
	log, h := newTestHandler(&buf, "", "")
	h.setStep("select")
	log.Info("selection")
	if !strings.Contains(buf.String(), "][I][-][-][select] selection\n") {
		t.Errorf("line = %q", buf.String())
	}
}

func TestStepNameChangesInsideStepAndReturns(t *testing.T) {
	dir := t.TempDir()
	body := named("T1", "steps", func(e *E) {
		e.Log("before")
		e.Step("check", func() error { e.Log("inside"); return nil })
		e.Log("after")
	})
	run(t, options{results: dir}, body)
	log := readFile(t, filepath.Join(dir, "T1_steps.txt"))
	for _, want := range []string{"[run] before\n", "[check] inside\n", "[check] step end status=PASS", "[run] after\n", "[run] phase end status=PASS"} {
		if !strings.Contains(log, want) {
			t.Errorf("log lacks %q:\n%s", want, log)
		}
	}
	if strings.Index(log, "[check] step end") > strings.Index(log, "[run] after") {
		t.Error("step end must come before the line that follows the step")
	}
}

func TestConcurrentWritesKeepLinesWhole(t *testing.T) {
	var buf bytes.Buffer
	log, h := newTestHandler(&buf, "d", "T1")
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 100 {
				h.setStep(fmt.Sprintf("s%d", g))
				log.Info(fmt.Sprintf("msg %d %d", g, i), "g", g)
			}
		}()
	}
	wg.Wait()
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 800 {
		t.Fatalf("%d lines, want 800", len(lines))
	}
	for _, l := range lines {
		if !lineFormat.MatchString(l) || !regexp.MustCompile(`\] msg \d+ \d+ g=\d$`).MatchString(l) {
			t.Fatalf("damaged line: %q", l)
		}
	}
}

func TestLevelLettersAndFatalAlwaysWritten(t *testing.T) {
	var buf bytes.Buffer
	h := newLineHandler(&buf, slog.LevelError, time.Now(), "d", "T1")
	log := slog.New(h)
	log.Info("hidden")
	log.Error("shown")
	log.Log(context.Background(), LevelFatal, "fatal")
	log.Log(context.Background(), LevelFatal+2, "above fatal")
	out := buf.String()
	if strings.Contains(out, "hidden") {
		t.Error("INFO written at level error")
	}
	for _, want := range []string{"][E][d][T1][-] shown\n", "][F][d][T1][-] fatal\n", "][F][d][T1][-] above fatal\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	for l, want := range map[slog.Level]string{slog.LevelDebug: "D", slog.LevelInfo: "I", slog.LevelWarn: "W", slog.LevelError: "E", LevelFatal: "F"} {
		if got := levelLetter(l); got != want {
			t.Errorf("levelLetter(%v) = %s, want %s", l, got, want)
		}
	}
}

func TestFatalLinesInRunLog(t *testing.T) {
	dir := t.TempDir()
	if _, err := execute([]Experimentation{mk("A", nil, "Z")}, options{results: dir, out: io.Discard}); err == nil {
		t.Fatal("expected a dependency error")
	}
	if !strings.Contains(readFile(t, filepath.Join(dir, "run.txt")), "][F][-][-][select] experimentation A depends on unknown experimentation Z") {
		t.Error("invalid configuration not logged at F")
	}
	dir = t.TempDir()
	execute([]Experimentation{mk("A", nil)}, options{results: dir, requires: []string{t.TempDir()}, out: io.Discard})
	if !strings.Contains(readFile(t, filepath.Join(dir, "run.txt")), "][F][-][-][requires] required experiment") {
		t.Error("failed Requires not logged at F")
	}
}

func TestRegisterReturnsItsArgument(t *testing.T) {
	defer func(old []Experimentation) { registry = old }(registry)
	x := mk("T1", nil)
	if got := Register(x); got.identity().ID != "T1" {
		t.Errorf("Register returned %+v", got)
	}
}
