package cli

import (
	"context"
	"io"
	"time"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// feedback shows the progress of an operation on an environment on the
// terminal: it is the environment.Reporter of the commands.
type feedback struct {
	u     *render.Terminal
	start bool   // the header is not "Building": each line of a step has its mark
	ready func() // shows that the environment runs: held until the reminders
}

func newFeedback(u *render.Terminal) *feedback { return &feedback{u: u} }

// Header shows the first line of the feedback: "[+] Starting quickstart".
func (f *feedback) Header(verb, name string) {
	f.start = verb != "Building"
	f.u.Info(f.u.Pen.Header(verb, name))
}

// Step shows one step, the name in a column of 14.
func (f *feedback) Step(s environment.Step) {
	if f.start {
		f.u.StartStep(render.EnvironmentStep(s))

		return
	}

	f.u.Step(render.EnvironmentStep(s))
}

// Info shows a line on the standard output.
func (f *feedback) Info(text string) { f.u.Info(text) }

// Warn shows a line on the standard error.
func (f *feedback) Warn(text string) { f.u.Warn(text) }

// Build draws a spinner with the current step of the build, on a terminal.
func (f *feedback) Build(image string, log io.Writer) (io.Writer, func()) {
	spinner := f.u.Spinner(log)

	return spinner, spinner.Run(image, time.Now())
}

// BuildFailed shows the end of the log and the path of the full log.
func (f *feedback) BuildFailed(logFile string, tail []string) { render.BuildFailed(f.u, logFile, tail) }

// Started keeps what tells that the environment runs, for finish: the
// reminders come before it, and a rebuild still holds its lock here, so that no
// ssh connection can run a check.
func (f *feedback) Started(name string, took time.Duration, sshConfig string, mcp []environment.MCPServer) {
	f.ready = func() { render.Started(f.u, name, took, sshConfig, mcp) }
}

// finish ends a start or a rebuild that returned err: the reminders, then the
// commands to use the environment.
func (f *feedback) finish(ctx context.Context, env *environment.Environment, err error) error {
	if err != nil {
		return err
	}

	reminders, rerr := env.Reminders(ctx)
	render.Reminders(f.u, reminders)

	if rerr != nil {
		f.u.Warn("the reminders are not recorded: " + rerr.Error())
	}

	if f.ready != nil { // nil: the sandbox ran already, and nothing changed
		f.ready()
	}

	return nil
}
