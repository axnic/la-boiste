package render

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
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
	case s.IsUp():
		var notes []string
		if n := s.Problems(); n > 0 {
			notes = append(notes, p.Error(fmt.Sprintf("%d problem(s)", n)))
		}

		if len(s.Stale) > 0 {
			notes = append(notes, p.Warning(fmt.Sprintf("%d change(s) to apply", len(s.Stale))))
		}

		if len(notes) == 0 {
			notes = append(notes, p.Good("up to date"))
		}

		verdict = p.Success("running") + ", up " + words(s.Uptime) + ", " + strings.Join(notes, ", ")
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
	steps := []Step{daemonStep(s)}
	for _, sv := range s.Services {
		steps = append(steps, serviceStep(sv))
	}

	steps = append(steps, sandboxStep(s))

	for _, name := range slices.Sorted(maps.Keys(s.Images)) {
		steps = append(steps, imageStep(s, name))
	}

	for _, m := range s.MCP {
		steps = append(steps, mcpStep(m, s.Daemon.Running))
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

// daemonStep is the line of the daemon.
func daemonStep(s environment.Status) Step {
	pid := fmt.Sprintf("pid %d", s.Daemon.PID)

	switch {
	case s.Daemon.Unreadable:
		return Step{Sym: Failed, Kind: "Daemon", Verb: "running", Extra: pid + "   unreadable answer: restart the environment with la-boiste stop, then start"}
	case s.Daemon.Running:
		return Step{Sym: Done, Kind: "Daemon", Verb: "running", Extra: pid}
	default:
		return Step{Sym: Skip, Kind: "Daemon", Verb: "not running"}
	}
}

// sandboxStep is the line of the sandbox: the state of its MicroVM, the setup
// of a running one, and a stale configuration.
func sandboxStep(s environment.Status) Step {
	sym, ok := sandboxSymbols[s.Sandbox]
	if !ok {
		sym = Warn
	}

	st := Step{Sym: sym, Kind: "Sandbox", Verb: s.Sandbox}
	if s.Sandbox == "running" {
		switch s.Setup {
		case environment.SetupDone:
			st.Extra = "ready"
		case environment.SetupPending:
			st.Sym, st.Extra = Warn, "preparing"
		case environment.SetupFailed:
			st.Sym, st.Extra = Failed, "setup failed: "+firstLine(s.SetupError)
		}
	}

	if hasStale(s, environment.StaleSandbox) {
		st.Extra = strings.TrimPrefix(st.Extra+"   its configuration changed: start recreates it", "   ")
		if st.Sym != Failed {
			st.Sym = Warn
		}
	}

	return st
}

// serviceStep is the line of a service of the daemon.
func serviceStep(sv environment.Service) Step {
	st := Step{Sym: Done, Kind: "Service", Name: sv.Name, Verb: "running", Extra: sv.Detail}
	if sv.Name == "registry" && sv.State == environment.ServiceRunning {
		st.Extra += fmt.Sprintf(", %s sent, %s", Bytes(sv.Bytes), plural(int(sv.Requests), "request", "requests"))
	}

	switch sv.State {
	case environment.ServiceStarting:
		st.Sym, st.Verb = Warn, "starting"
	case environment.ServiceFailed:
		st.Sym, st.Verb, st.Extra = Failed, "failed", firstLine(sv.Error)
	case environment.ServiceNotRunning:
		st.Sym, st.Verb = Skip, "not running"
	case environment.ServiceNoAnswer:
		st.Sym, st.Verb, st.Extra = Failed, "no answer", "the daemon did not answer: see la-boiste logs"
	}

	return st
}

// imageStep is the line of an image: its state, and its image in msb.
func imageStep(s environment.Status, name string) Step {
	ref := s.ImageRefs[name]
	size := ""

	if ref.Bytes > 0 {
		size = ", " + Bytes(ref.Bytes)
	}

	img := Step{Sym: Done, Kind: "Image", Name: name, Verb: "up to date", Extra: s.Built[name][:min(12, len(s.Built[name]))] + size}

	switch s.Images[name] {
	case environment.ImageCurrent:
		// keep the "up to date" step
	case environment.ImageReference:
		img.Verb, img.Extra = "pulled", ref.Ref+size
		if !ref.Present {
			img.Sym, img.Verb, img.Extra = Skip, "not pulled", ref.Ref+": msb pulls it at the first start"
		}
	case environment.ImageMissing:
		img.Sym, img.Verb, img.Extra = Skip, "not built", "start builds it"
	case environment.ImageStale:
		img.Sym, img.Verb, img.Extra = Warn, "stale", "its inputs changed"
	}

	return img
}

// mcpStep is the line of an MCP server: what the aggregator tells of it, and
// the state of its MicroVM. daemon tells that the daemon runs.
func mcpStep(m environment.MCPServer, daemon bool) Step {
	vm := "MicroVM " + m.MicroVM
	st := Step{Kind: "MCP", Name: m.Name}

	switch m.Aggregator {
	case "up":
		st.Sym, st.Verb, st.Extra = Done, "connected", vm
		st.Extra += ", " + mcpNumbers(m)
	case "idle":
		st.Sym, st.Verb, st.Extra = Skip, "idle", "starts at the first client"
	case "starting":
		st.Sym, st.Verb, st.Extra = Warn, "starting", vm
	case "dead":
		st.Sym, st.Verb, st.Extra = Failed, "down", vm+", "+mcpNumbers(m)+": see la-boiste logs"
	default:
		st.Sym, st.Verb = Skip, "not running"
		if daemon {
			st.Sym, st.Verb, st.Extra = Warn, "unknown", vm
		}
	}

	return st
}

// mcpNumbers is the tools and the calls of an MCP server. The tools of a
// server that is not up are not known: "–".
func mcpNumbers(m environment.MCPServer) string {
	tools := "–"
	if m.Aggregator == "up" && m.Tools > 0 {
		tools = strconv.Itoa(m.Tools)
	}

	s := tools + " tools, " + plural(int(m.Calls), "call", "calls")
	if m.Errors > 0 {
		s += " (" + plural(int(m.Errors), "error", "errors") + ")"
	}

	return s
}

// firstLine is the first line of s.
func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")

	return line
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
