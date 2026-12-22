package render

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"la-boiste/internal/environment"
)

// outcomeSymbols gives the mark of each outcome of a step.
var outcomeSymbols = map[environment.Outcome]Symbol{
	environment.OutcomeSkipped: Skip,
	environment.OutcomeDone:    Done,
	environment.OutcomeFailed:  Failed,
	environment.OutcomeWarned:  Warn,
}

// EnvironmentStep is the line of feedback of a step of an environment.
func EnvironmentStep(s environment.Step) Step {
	return Step{Sym: outcomeSymbols[s.Outcome], Kind: s.Kind, Name: s.Name, Verb: s.Action, Extra: s.Detail}
}

// Home shows a path under the home folder with "~".
func Home(path string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(path, home+"/") {
		return "~" + path[len(home):]
	}

	return path
}

// sandboxSymbols gives the mark of the status of a sandbox; another status
// is a warning.
var sandboxSymbols = map[string]Symbol{"running": Done, "stopped": Skip, "absent": Skip}

// Status prints the status of an environment: a verdict, a line for the
// daemon, the sandbox, each image and the configuration, then the commands to
// run next.
func Status(u *Terminal, s environment.Status) {
	p := u.Pen
	verdict := p.S("2", "stopped")

	switch {
	case s.IsUp() && len(s.Stale) == 0:
		verdict = p.S("1;32", "running") + ", up " + s.Uptime + ", " + p.S("32", "up to date")
	case s.IsUp():
		verdict = p.S("1;32", "running") + ", up " + s.Uptime + ", " + p.S("1;33", fmt.Sprintf("%d change(s) to apply", len(s.Stale)))
	case s.Daemon.Running:
		verdict = p.S("1;33", "starting")
	}

	writef(u.Out, "%s  %s\n\n", p.S("1", s.Name), verdict)
	u.Steps(statusSteps(s)...)

	switch {
	case len(s.Stale) > 0:
		writef(u.Out, "\n  %s   show the changes\n  %s  apply them\n", p.S("1;34", "la-boiste plan "+s.Name), p.S("1;34", "la-boiste start "+s.Name))
	case !s.IsUp():
		writef(u.Out, "\n  %s\n", p.S("1;34", "la-boiste start "+s.Name))
	}
}

// statusSteps is the lines of Status under the verdict.
func statusSteps(s environment.Status) []Step {
	var steps []Step
	if s.Daemon.Running {
		steps = append(steps, Step{Sym: Done, Kind: "Daemon", Verb: "running", Extra: fmt.Sprintf("pid %d", s.Daemon.PID)})
	} else {
		steps = append(steps, Step{Sym: Skip, Kind: "Daemon", Verb: "not running"})
	}

	sym, ok := sandboxSymbols[s.Sandbox]
	if !ok {
		sym = Warn
	}

	sandbox := Step{Sym: sym, Kind: "Sandbox", Verb: s.Sandbox}
	if hasStale(s, environment.StaleSandbox) {
		sandbox.Sym, sandbox.Extra = Warn, "its configuration changed: start recreates it"
	}

	steps = append(steps, sandbox)

	for _, name := range slices.Sorted(maps.Keys(s.Images)) {
		img := Step{Sym: Done, Kind: "Image", Name: name, Verb: "up to date", Extra: s.Built[name][:min(12, len(s.Built[name]))]}
		switch s.Images[name] {
		case environment.ImageCurrent:
			// keep the "up to date" step
		case environment.ImageReference:
			img.Sym, img.Verb, img.Extra = Skip, "existing", "nothing to build"
		case environment.ImageMissing:
			img.Sym, img.Verb, img.Extra = Skip, "not built", "start builds it"
		case environment.ImageStale:
			img.Sym, img.Verb, img.Extra = Warn, "stale", "its inputs changed"
		}

		steps = append(steps, img)
	}

	if hasStale(s, environment.StaleConfiguration) {
		steps = append(steps, Step{Sym: Warn, Kind: "Config", Verb: "changed", Extra: "the file changed since the start"})
	}

	return steps
}

// hasStale reports a stale item of s.
func hasStale(s environment.Status, item string) bool {
	return slices.ContainsFunc(s.Stale, func(st environment.StaleItem) bool { return st.Item == item })
}

// listStatuses is the word of each status of an environment in List.
var listStatuses = map[string]string{"running": "Up", "starting": "Starting", "stopped": "Stopped", "never-started": "Never started"}

// List prints the environments as a table: name, status, changes, file.
func List(u *Terminal, summaries []environment.Summary) {
	rows := [][][2]string{{{"NAME", "1"}, {"STATUS", "1"}, {"CHANGES", "1"}, {"FILE", "1"}}}

	for _, s := range summaries {
		status := listStatuses[s.Status]
		if s.Status == "running" {
			status = "Up " + s.Uptime
		}

		changes := [2]string{"-", "2"}

		switch {
		case s.Status == "never-started":
		case s.Changes == 0:
			changes = [2]string{"up to date", "32"}
		case s.Changes > 0:
			changes = [2]string{fmt.Sprintf("%d to apply", s.Changes), "1;33"}
		default:
			changes = [2]string{"file gone", "31"}
		}

		rows = append(rows, [][2]string{{s.Name, ""}, {status, ""}, changes, {Home(s.File), ""}})
	}

	u.Table(rows)
}
