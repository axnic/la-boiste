package experiment

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"runtime/debug"
	"strings"
	"time"
)

// E is handed to Run, Setup and Teardown. It records steps and measures, and
// it logs to the <ID>_<name>.txt file.
type E struct {
	steps       []step
	measures    []measure
	h           *lineHandler // knows the current step
	logger      *slog.Logger
	execTimeout time.Duration
}

// newE returns the E of one experimentation, logging to w.
func newE(w io.Writer, o options, domain, id string) *E {
	h := newLineHandler(w, o.logLevel, o.epoch, domain, id)
	return &E{h: h, logger: slog.New(h), execTimeout: o.execTimeout}
}

// Logger returns the structured logger of the experimentation. It writes to
// the <ID>_<name>.txt file, one line per message line, in the format
// [+S][lvl][domain][tx][step] message key=value (the domain, the ID and the
// current step are set by the library; see lineHandler).
// Attributes given to the logger become the key=value data.
func (e *E) Logger() *slog.Logger { return e.logger }

// Log writes a line at level INFO. A message with several lines gives one
// log line per message line.
func (e *E) Log(format string, args ...any) { e.logger.Info(fmt.Sprintf(format, args...)) }

// Debug writes a line at level DEBUG. It is written only with --log-level debug.
func (e *E) Debug(format string, args ...any) { e.logger.Debug(fmt.Sprintf(format, args...)) }

// Warn writes a line at level WARN.
func (e *E) Warn(format string, args ...any) { e.logger.Warn(fmt.Sprintf(format, args...)) }

// levelOf maps a status to the level of its log line.
func levelOf(s status) slog.Level {
	switch s {
	case statusFail:
		return slog.LevelError
	case statusPartial:
		return slog.LevelWarn
	}
	return slog.LevelInfo
}

// add records a step and logs its end, under the name of the step.
func (e *E) add(s step) {
	e.steps = append(e.steps, s)
	defer e.h.setStep(e.h.setStep(s.Name))
	attrs := []any{"status", s.Status, "duration_ms", s.DurationMS}
	if s.Error != "" {
		attrs = append(attrs, "error", s.Error)
	}
	if s.Reason != "" {
		attrs = append(attrs, "reason", s.Reason)
	}
	e.logger.Log(context.Background(), levelOf(s.Status), "step end", attrs...)
}

// call runs fn and turns a panic into an error. The panic is logged at
// LevelFatal, with its stack: the experimentation is then FAIL.
func (e *E) call(phase string, fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			e.logger.Log(context.Background(), LevelFatal, fmt.Sprintf("panic in %s: %v\n%s", phase, r, debug.Stack()))
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return fn()
}

// Step runs fn and records PASS (nil) or FAIL (error or panic). It returns
// the error so that the author can stop the experimentation.
func (e *E) Step(name string, fn func() error) error {
	start := time.Now()
	restore := e.h.setStep(name)
	err := e.call(name, fn)
	e.h.setStep(restore)
	s := step{Name: name, Status: statusPass, DurationMS: time.Since(start).Milliseconds()}
	if err != nil {
		s.Status, s.Error = statusFail, err.Error()
	}
	e.add(s)
	return err
}

// Partial records a step that is only partly satisfied.
func (e *E) Partial(name, reason string) {
	e.add(step{Name: name, Status: statusPartial, Reason: reason})
}

// Skip records a step that is not applicable.
func (e *E) Skip(name, reason string) { e.add(step{Name: name, Status: statusSkip, Reason: reason}) }

// Measure records a numeric value in the JSON file and in the log.
func (e *E) Measure(name string, value float64, unit string) {
	e.measures = append(e.measures, measure{name, value, unit})
	e.logger.Info("measure", "name", name, "value", value, "unit", unit)
}

// lineLogger is an io.Writer that logs each complete line as it arrives.
type lineLogger struct {
	log func(line string)
	buf []byte
}

func (w *lineLogger) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			return len(p), nil
		}
		w.log(string(w.buf[:i]))
		w.buf = w.buf[i+1:]
	}
}

func (w *lineLogger) flush() {
	if len(w.buf) > 0 {
		w.log(string(w.buf))
		w.buf = nil
	}
}

// Exec runs a command and returns its stdout. name labels the command in the
// log. The command line, exit code and duration are logged at INFO (WARN when
// the exit code is not 0); stdout and stderr are logged at DEBUG, line by
// line, while the command runs. A non-zero exit code gives a non-nil error.
// The flag --exec-timeout stops commands that run too long.
func (e *E) Exec(name, cmd string, args ...string) (string, error) {
	ctx := context.Background()
	if e.execTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, e.execTimeout)
		defer cancel()
	}
	e.logger.Info("exec start", "name", name, "cmd", strings.Join(append([]string{cmd}, args...), " "))
	var out bytes.Buffer
	stdout := &lineLogger{log: func(l string) { e.logger.Debug(l, "stream", "stdout", "name", name) }}
	stderr := &lineLogger{log: func(l string) { e.logger.Debug(l, "stream", "stderr", "name", name) }}
	c := exec.CommandContext(ctx, cmd, args...)
	c.Stdout, c.Stderr = io.MultiWriter(&out, stdout), stderr
	c.WaitDelay = time.Second // do not hang on pipes kept open by child processes
	start := time.Now()
	err := c.Run()
	stdout.flush()
	stderr.flush()
	code := 0
	if err != nil {
		code = -1
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		}
		if ctx.Err() != nil {
			err = fmt.Errorf("exec %s: timeout after %s: %w", name, e.execTimeout, err)
		}
	}
	level := slog.LevelInfo
	if code != 0 {
		level = slog.LevelWarn
	}
	e.logger.Log(context.Background(), level, "exec end", "name", name, "exit", code, "duration_ms", time.Since(start).Milliseconds())
	return out.String(), err
}

// protect runs fn as the phase called name (setup, run, teardown). It logs
// the start and the end of the phase and records a FAIL step on error or panic.
func (e *E) protect(name string, fn func() error) error {
	start := time.Now()
	defer e.h.setStep(e.h.setStep(name))
	e.logger.Info("phase start")
	err := e.call(name, fn)
	ms := time.Since(start).Milliseconds()
	if err != nil {
		e.add(step{Name: name, Status: statusFail, Error: err.Error(), DurationMS: ms})
		e.logger.Error("phase end", "status", statusFail, "duration_ms", ms)
		return err
	}
	e.logger.Info("phase end", "status", statusPass, "duration_ms", ms)
	return nil
}
