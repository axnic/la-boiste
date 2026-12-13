// Package motd is the login banner of the agent-sandbox: Render draws it from the checks the agent reports and the local
// facts. The layout is the one of docs/fr/reference/ux/motd.md, drawn by the ui package.
package motd

import (
	"fmt"
	"github.com/axnic/la-boiste/internal/i18n"
	"strings"

	"github.com/axnic/la-boiste/internal/agent"
	"github.com/axnic/la-boiste/internal/rpc"
	"github.com/axnic/la-boiste/internal/ui"
)

// Input is everything the banner shows: the user and host, the checks of the agent, and the local facts.
type Input struct {
	Color  bool
	User   string
	Host   string
	Checks []*rpc.Check
	Facts  agent.Facts
}

// Render returns the banner for in: the header, one line per check, then the facts after a gap, and the └ that closes it.
func Render(in Input) string {
	var buf strings.Builder

	u := ui.Plain(&buf, in.Color)
	u.Header(i18n.Sprintf("Welcome to"), i18n.Sprintf("the boiste agent-sandbox"))
	u.Line(ui.Line{State: ui.Info, Label: i18n.Sprintf("user"), Text: in.User + "@" + in.Host})

	for _, c := range in.Checks {
		u.Line(CheckLine(c))
	}

	info(u, in.Facts)
	gitCheck(u, in.Facts)
	u.Close()

	return buf.String()
}

// CheckLine is one check as a line: its name in the label column, its detail as the text, its hint under it.
// A check that never set its verdict reads as KO, never as OK.
func CheckLine(c *rpc.Check) ui.Line {
	return ui.Line{State: state(c.Verdict), Label: c.Name, Text: c.Detail, Hint: c.Hint}
}

func state(v rpc.Verdict) ui.State {
	switch v {
	case rpc.Verdict_VERDICT_OK:
		return ui.OK
	case rpc.Verdict_VERDICT_WARN:
		return ui.Warn
	case rpc.Verdict_VERDICT_SKIP:
		return ui.Skip
	default:
		return ui.KO
	}
}

// info prints the facts after a gap: the work volume with its bar and the repositories, when ~/work can be read, and
// the load. With none of them, not even the gap is printed.
func info(u *ui.UI, f agent.Facts) {
	if f.Disk == nil && f.Load == "" {
		return
	}

	u.Gap()

	if d := f.Disk; d != nil {
		u.Line(ui.Line{State: ui.Info, Label: i18n.Sprintf("repositories"), Text: i18n.Sprintf("%d in ~/work", f.Repos)})
	}

	if f.Load != "" {
		u.Line(ui.Line{State: ui.Info, Label: i18n.Sprintf("load"), Text: f.Load})
	}

	if d := f.Disk; d != nil {
		u.Line(ui.Line{
			State: ui.Info, Label: i18n.Sprintf("disk (~/work)"),
			Text: i18n.Sprintf("%s used, %s free", human(d.UsedKiB), human(d.AvailKiB)),
			More: []string{u.Bar(d.UsedKiB, d.SizeKiB, 20) + "  / " + human(d.SizeKiB)},
		})
	}
}

// gitCheck is the last line when the agent-sandbox has no git user or email: its commits would have no author. The seeds of
// .env fill them at the first start (see the entrypoint); the user sets them with git config otherwise.
func gitCheck(u *ui.UI, f agent.Facts) {
	if f.GitUser != "" && f.GitEmail != "" {
		return
	}

	u.Line(ui.Line{
		State: ui.Warn,
		Label: i18n.Sprintf("git"),
		Text:  i18n.Sprintf("git user and git email are not configured: git config --global user.name, user.email"),
	})
}

// human formats KiB as 1.5G, the way the shell banner does.
func human(kib int64) string {
	units := []string{"K", "M", "G", "T"}

	v, i := float64(kib), 0
	for v >= 1024 && i < len(units)-1 {
		v /= 1024
		i++
	}

	return fmt.Sprintf("%.1f%s", v, units[i])
}
