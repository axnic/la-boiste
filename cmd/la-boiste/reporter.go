package main

import (
	"fmt"
	"io"
	"strings"
	"time"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// feedback shows the progress of an operation on an environment on the
// terminal: it is the environment.Reporter of the commands.
type feedback struct{ u *render.Terminal }

func (f feedback) Header(verb, name string) { f.u.Info(f.u.Pen.Header(verb, name)) }
func (f feedback) Step(s environment.Step)  { f.u.Step(render.EnvironmentStep(s)) }
func (f feedback) Info(text string)         { f.u.Info(text) }
func (f feedback) Warn(text string)         { f.u.Warn(text) }

// Build draws a spinner with the current step of the build, on a terminal.
func (f feedback) Build(image string, log io.Writer) (io.Writer, func()) {
	spinner := f.u.Spinner(log)

	return spinner, spinner.Run(image, time.Now())
}

// BuildFailed shows the end of the log, in grey, and the path of the full log.
func (f feedback) BuildFailed(logFile string, tail []string) {
	p := f.u.Pen
	f.u.Info(fmt.Sprintf("%s\n        %s", p.S("2", "    "+strings.Join(tail, "\n        ")), p.S("2", "full log: "+render.Home(logFile))))
}

// Started shows the commands to use the environment.
func (f feedback) Started(name, took, sshConfig string) {
	p := f.u.Pen
	f.u.Info(fmt.Sprintf("\n%s is running (%s).\n  %s   open a shell in the sandbox\n  %s  stop it\n  %s",
		p.S("1;32", name), took, p.S("1;34", "la-boiste ssh"), p.S("1;34", "la-boiste stop"), p.S("2", "ssh config: "+render.Home(sshConfig))))
}
