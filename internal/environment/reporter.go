package environment

import (
	"fmt"
	"io"
	"time"
)

// Outcome is how a step ended.
type Outcome int

// Outcomes of a step. The zero value is not a valid outcome.
const (
	OutcomeUnknown Outcome = iota
	OutcomeSkipped         // nothing to do
	OutcomeDone
	OutcomeFailed
	OutcomeWarned // done, or not done, with a problem to tell
)

// Step is one thing that an operation did or skipped, for example
// {OutcomeDone, "Image", "sandbox", "Built", "1m16s"}.
type Step struct {
	Outcome Outcome
	Kind    string // what the thing is: "Sandbox", "Daemon", "Image", "Volume", "State"
	Name    string // which one; "" when the kind is enough
	Action  string // what happened, in the past tense: "Created", "Stopped"
	Detail  string // plain text: a duration, a size, a reason; "" for none
}

// Reporter receives the progress of an operation. The package never prints:
// the caller shows these values, or records them in a test. Every text is
// plain: no colour, no symbol, no layout.
type Reporter interface {
	// Header opens the feedback of an operation that changes things. verb is
	// "Starting", "Updating", "Rebuilding" or "Building". It comes once, just
	// before the first step. Stop and Remove have no header.
	Header(verb, name string)
	// Step tells one step.
	Step(Step)
	// Info gives a plain line for the user, for example the fingerprint of a
	// host key that was just resolved.
	Info(text string)
	// Warn gives a plain line about a problem that does not stop the
	// operation.
	Warn(text string)
	// Build tells that the build of an image begins. The builder writes its
	// output to progress, which must copy it to log. The operation calls
	// finish when the build ends, before the next step.
	Build(image string, log io.Writer) (progress io.Writer, finish func())
	// BuildFailed gives the last lines of the log of a build that failed, and
	// the path of the full log.
	BuildFailed(logFile string, tail []string)
	// Started tells that the environment runs. took is the time that start
	// took; sshConfig is the SSH configuration file of the environment.
	Started(name, took, sshConfig string)
}

// operation is one call of Start, Stop, Rebuild or Build. It sends the
// header of its feedback once, before its first step.
type operation struct {
	*Environment
	rep      Reporter
	verb     string // the verb of the header; "" for no header
	isHeaded bool
}

// head sends the header, the first time only.
func (o *operation) head() {
	if o.isHeaded {
		return
	}

	o.isHeaded = true
	if o.verb != "" {
		o.rep.Header(o.verb, o.Spec.Name)
	}
}

// say sends one step, after the header.
func (o *operation) say(outcome Outcome, kind, name, action, detail string) {
	o.head()
	o.rep.Step(Step{Outcome: outcome, Kind: kind, Name: name, Action: action, Detail: detail})
}

// took is the time since a moment, for a step: "0.3s", "1m16s".
func took(since time.Time) string {
	d := time.Since(since)
	if d < 10*time.Second {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}

	return d.Round(time.Second).String()
}

// words is a duration in words, in its largest unit: "12 minutes".
func words(d time.Duration) string {
	n, unit := int(d.Seconds()), "second"
	switch {
	case d < time.Second:
		return "less than a second"
	case d >= 24*time.Hour:
		n, unit = int(d.Hours()/24), "day"
	case d >= time.Hour:
		n, unit = int(d.Hours()), "hour"
	case d >= time.Minute:
		n, unit = int(d.Minutes()), "minute"
	}

	if n != 1 {
		unit += "s"
	}

	return fmt.Sprintf("%d %s", n, unit)
}
