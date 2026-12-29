package cli

import (
	"io"
	"time"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// feedback shows the progress of an operation on an environment on the
// terminal: it is the environment.Reporter of the commands.
type feedback struct {
	u     *render.Terminal
	start bool // the header says "Starting" or "Updating": the steps are a list in columns
}

func newFeedback(u *render.Terminal) *feedback { return &feedback{u: u} }

// Header shows the first line of the feedback: "[+] Starting quickstart".
func (f *feedback) Header(verb, name string) {
	f.start = verb == "Starting" || verb == "Updating"
	f.u.Info(f.u.Pen.Header(verb, name))
}

// Step shows one step, the name in a column of 14. A start shows a mark only on
// a step to look at.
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
	spinner.List = f.start

	return spinner, spinner.Run(image, time.Now())
}

// BuildFailed shows the end of the log and the path of the full log.
func (f *feedback) BuildFailed(logFile string, tail []string) { render.BuildFailed(f.u, logFile, tail) }

// Started shows the commands to use the environment.
func (f *feedback) Started(name string, took time.Duration, sshConfig string, mcp []environment.MCPServer) {
	render.Started(f.u, name, took, sshConfig, mcp)
}
