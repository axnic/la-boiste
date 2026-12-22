package render

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"la-boiste/internal/environment"
)

// outcomeSymbols gives the mark of each outcome of a step.
var outcomeSymbols = map[environment.Outcome]Symbol{
	environment.OutcomeSkipped: Skip,
	environment.OutcomeDone:    Done,
	environment.OutcomeFailed:  Failed,
	environment.OutcomeWarned:  Warn,
}

// EnvironmentStep is the line of feedback of a step of an environment: the
// time it took, or the uptime of a daemon that already runs, then the detail.
func EnvironmentStep(s environment.Step) Step {
	var extra []string
	if s.Took != 0 {
		extra = append(extra, took(s.Took))
	}

	if s.Uptime != 0 {
		extra = append(extra, "already, up "+words(s.Uptime))
	}

	detail := s.Detail
	if s.Bytes > 0 {
		detail = strings.TrimPrefix(detail+" · "+Bytes(s.Bytes), " · ")
	}

	if detail != "" {
		extra = append(extra, detail)
	}

	return Step{Sym: outcomeSymbols[s.Outcome], Kind: s.Kind, Name: s.Name, Verb: s.Action, Extra: strings.Join(extra, "   ")}
}

// took is the time that a step took: "0.3s", "1m16s".
func took(d time.Duration) string {
	if d < 10*time.Second {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}

	return d.Round(time.Second).String()
}

// words is a duration in words, in its largest unit: "12 minutes".
// environment.UptimeUnknown is "a moment".
func words(d time.Duration) string {
	n, unit := int(d.Seconds()), "second"
	switch {
	case d == environment.UptimeUnknown:
		return "a moment"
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

// buildReasons gives the words of each reason of a build.
var buildReasons = map[environment.BuildReason]string{
	environment.ReasonMissing: "not built yet",
	environment.ReasonStale:   "its inputs changed",
	environment.ReasonRebuild: "rebuild",
	environment.ReasonAll:     "--all",
}

// BuildReason is why an image is built, in words: "not built yet".
func BuildReason(r environment.BuildReason) string { return buildReasons[r] }

// BuildFailed shows the end of the log of a failed build, in grey, and the
// path of the full log.
func BuildFailed(u *Terminal, logFile string, tail []string) {
	p := u.Pen
	writef(u.Out, "%s\n        %s\n", p.Dim("    "+strings.Join(tail, "\n        ")), p.Dim("full log: "+Home(logFile)))
}

// Built sums up la-boiste build: the images built, the ones up to date, and
// that the next start uses them.
func Built(u *Terminal, r environment.BuildResult) {
	pronoun := "them"
	if r.Built+r.Skipped == 1 {
		pronoun = "it"
	}

	writef(u.Out, "\n%s built, %d up to date. la-boiste start uses %s.\n", u.Pen.Success(fmt.Sprintf("%d image(s)", r.Built)), r.Skipped, pronoun)
}

// Started tells that an environment runs, and gives the commands to use it.
func Started(u *Terminal, name string, d time.Duration, sshConfig string) {
	p := u.Pen
	writef(u.Out, "\n%s is running (%s).\n  %s   open a shell in the sandbox\n  %s  stop it\n  %s\n",
		p.Success(name), took(d), p.Command("la-boiste ssh"), p.Command("la-boiste stop"), p.Dim("ssh config: "+Home(sshConfig)))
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
	verdict := p.Dim("stopped")

	switch {
	case s.IsUp() && len(s.Stale) == 0:
		verdict = p.Success("running") + ", up " + words(s.Uptime) + ", " + p.Good("up to date")
	case s.IsUp():
		verdict = p.Success("running") + ", up " + words(s.Uptime) + ", " + p.Warning(fmt.Sprintf("%d change(s) to apply", len(s.Stale)))
	case s.Daemon.Running:
		verdict = p.Warning("starting")
	}

	writef(u.Out, "%s  %s\n\n", p.Bold(s.Name), verdict)
	u.Steps(statusSteps(s)...)

	switch {
	case len(s.Stale) > 0:
		writef(u.Out, "\n  %s   show the changes\n  %s  apply them\n", p.Command("la-boiste plan "+s.Name), p.Command("la-boiste start "+s.Name))
	case !s.IsUp():
		writef(u.Out, "\n  %s\n", p.Command("la-boiste start "+s.Name))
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

	for _, st := range s.Stale {
		if name, ok := strings.CutPrefix(st.Item, environment.StaleVolume); ok {
			steps = append(steps, Step{Sym: Warn, Kind: "Volume", Name: name, Verb: "changed", Extra: st.Reason})
		}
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
			status = "Up " + words(s.Uptime)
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

	u.table(rows)
}
