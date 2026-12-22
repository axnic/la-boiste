package environment

import (
	"io"
	"os"
	"time"

	"la-boiste/internal/runtime/state"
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

// UptimeUnknown is the uptime of a daemon that runs but is not ready yet: the
// time it became ready is not known.
const UptimeUnknown time.Duration = -1

// Step is one thing that an operation did or skipped, for example
// {OutcomeDone, "Image", "sandbox", "Built", 76 * time.Second, 0, "9aab", 322961408}.
type Step struct {
	Outcome Outcome
	Kind    string        // what the thing is: "Sandbox", "Daemon", "Image", "Volume", "State"
	Name    string        // which one; "" when the kind is enough
	Action  string        // what happened, in the past tense: "Created", "Stopped"
	Took    time.Duration // how long the step took; 0 for none
	// Uptime is set on a step about a daemon that already runs: how long it
	// has been ready, or UptimeUnknown. 0 for none.
	Uptime time.Duration
	Detail string // plain text: a hash, a reason; "" for none
	Bytes  int64  // the size of an image; 0 for none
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
	Started(name string, took time.Duration, sshConfig string)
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

// say sends one step with a plain detail, after the header.
func (o *operation) say(outcome Outcome, kind, name, action, detail string) {
	o.send(Step{Outcome: outcome, Kind: kind, Name: name, Action: action, Detail: detail})
}

// send sends one step, after the header.
func (o *operation) send(s Step) {
	o.head()
	o.rep.Step(s)
}

// uptime is how long the daemon of d has been ready, or UptimeUnknown.
func uptime(d state.Dir) time.Duration {
	info, err := os.Stat(d.Path(state.Ready))
	if err != nil {
		return UptimeUnknown
	}

	return time.Since(info.ModTime())
}
