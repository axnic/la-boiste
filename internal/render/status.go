package render

import (
	"fmt"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/environment"
	"la-boiste/internal/runtime/state"
)

// statusMarks is the mark of a line of status. A line that works has none: a
// mark is there to tell what needs a look.
var statusMarks = [...]string{Skip: "–", Done: " ", Failed: "✗", Warn: "!"}

// statusLines prints the core lines of status as a list in columns: the mark
// takes the place of the first indent, the kind, the name and the verb are
// aligned, and the detail is grey.
func (u *Terminal) statusLines(steps []Step) {
	nameW := 0
	for _, s := range steps {
		nameW = max(nameW, len(s.Name))
	}

	for _, s := range steps {
		writeln(u.Out, u.Pen.columns(s, nameW))
	}
}

// StartStep prints one step of a start, in the columns of status: the steps
// come one at a time, so the name has the width of 14.
func (u *Terminal) StartStep(s Step) { writeln(u.Out, u.Pen.columns(s, 14)) }

// columns is the line of a step: the mark (a space for a step that worked), the
// kind, the name, the verb and the detail.
func (p Pen) columns(s Step, nameW int) string {
	mark := p.paint(s.Sym.code(), statusMarks[s.Sym])
	line := fmt.Sprintf("%s %s %s %s %s", mark, p.Bold(fmt.Sprintf("%-7s", s.Kind)), fmt.Sprintf("%-*s", nameW, s.Name), p.pad(s.Sym.code(), s.Verb, 10), p.Dim(s.Extra))

	return strings.TrimRight(line, " ")
}

// mcpWhere says where a server runs, in 16 columns: "Host", in the colour of a
// warning when it has no sandbox there, or "MicroVM" and its state.
func mcpWhere(p Pen, m environment.MCPServer) string {
	if m.MicroVM == "" {
		code := ""
		if m.Unsandboxed {
			code = "33"
		}

		return p.pad(code, "Host", 16)
	}

	code := "33"
	if m.MicroVM == "running" {
		code = "32"
	}

	return "MicroVM " + p.pad(code, m.MicroVM, 8)
}

// mcpUniform reports servers that share everything but their name: all on the
// Host, with the same state (idle, or no daemon) and the same sandbox. The box
// says it once and lists the names.
func mcpUniform(servers []environment.MCPServer) bool {
	first := servers[0]
	if first.MicroVM != "" || first.State != state.ServerIdle && first.State != "" {
		return false
	}

	for _, m := range servers {
		if m.MicroVM != "" || m.State != first.State || m.Unsandboxed != first.Unsandboxed {
			return false
		}
	}

	return true
}

// mcpCounts counts the servers that are down and that run on the Host
// unsandboxed.
func mcpCounts(servers []environment.MCPServer) (down, unsandboxed int) {
	for _, m := range servers {
		if m.Down() {
			down++
		}

		if m.Unsandboxed {
			unsandboxed++
		}
	}

	return down, unsandboxed
}

// mcpGrouped is the box of the MCP servers: a title that says what they share,
// one line for each server, and a footer for what to do about the Host ones.
// The frame has no colour: the words of the lines carry the state.
func mcpGrouped(p Pen, s environment.Status) Grouped {
	servers, daemon := s.MCP, s.Daemon.Running
	down, unsandboxed := mcpCounts(servers)
	g := Grouped{Title: "MCP servers"}

	if mcpUniform(servers) {
		mcpShared(p, servers, daemon, &g, unsandboxed > 0)

		return g
	}

	g.Detail = fmt.Sprint(len(servers))
	if down > 0 {
		g.Detail += " · " + p.Bad(fmt.Sprintf("%d down", down))
	}

	nameW := 0
	for _, m := range servers {
		nameW = max(nameW, len(m.Name))
	}

	for _, m := range servers {
		g.Body = append(g.Body, mcpLine(p, s, m, nameW))
	}

	switch {
	case unsandboxed == 1:
		g.Footer = p.Warning("⚠") + " 1 server on the Host runs unsandboxed"
	case unsandboxed > 1:
		g.Footer = p.Warning("⚠") + fmt.Sprintf(" %d servers on the Host run unsandboxed", unsandboxed)
	}

	return g
}

// mcpShared fills the box of servers that share everything but their name:
// the title says it once, and the body lists the names.
func mcpShared(p Pen, servers []environment.MCPServer, daemon bool, g *Grouped, unsandboxed bool) {
	// The title is grey: "idle" keeps that colour.
	host := "Host"
	if unsandboxed {
		host = p.Caution(host)
	}

	g.Detail = fmt.Sprintf("%d on the %s", len(servers), host)

	switch {
	case !daemon:
		g.Detail = fmt.Sprintf("%d declared on the %s", len(servers), host)
		if unsandboxed {
			g.Detail += ", unsandboxed"
		}

		g.Detail += " · not started"
	case unsandboxed:
		g.Detail += " · all idle, all unsandboxed"
		g.Footer = "idle: one process starts for each connection. " + p.Warning("⚠") + " la-boiste plan shows how to sandbox them."
	default:
		g.Detail += " · all idle"
		g.Footer = "idle: one process starts for each connection."
	}

	for _, m := range servers {
		g.Body = append(g.Body, m.Name)
	}
}

// mcpLine is the line of one server in a box that lists its state: a mark
// only for a server that is down, that the daemon does not answer for, or that
// has a stale image. A server that waits for its image shows only that.
func mcpLine(p Pen, s environment.Status, m environment.MCPServer, nameW int) string {
	image, hasImage := mcpImage(s, m)
	if hasImage && image.Sym == Skip && m.State == "" {
		return fmt.Sprintf("  %-*s  %-11s  %s", nameW, m.Name, image.Verb, p.Dim(image.Extra))
	}

	mark, verb, code, extra := " ", "not running", "2", ""

	switch m.State {
	case state.ServerUp:
		verb = "running"

		if m.HTTP {
			extra = "HTTP, one process"
		} else {
			extra = plural(m.Processes, "process", "processes")
		}

		code = "32"
	case state.ServerIdle:
		verb, code = "idle", "2"
	case state.ServerStarting:
		mark, verb, code = p.Warning("!"), "starting", "1;33"
	case state.ServerDead:
		mark, verb, code, extra = p.Error("✗"), "down", "1;31", p.Error("see la-boiste logs")
		if m.HTTP {
			extra += p.Error(", la-boiste start runs it again")
		}
	default:
		if s.Daemon.Running {
			mark, verb, code = p.Warning("!"), "unknown", "1;33"
		}
	}

	if hasImage && image.Sym != Done {
		extra = strings.TrimPrefix(extra+", image "+image.Verb, ", ")

		if mark == " " {
			mark = p.Warning("!")
		}
	}

	line := fmt.Sprintf("%s %-*s  %s  %s %s", mark, nameW, m.Name, p.pad(code, verb, 11), mcpWhere(p, m), p.Dim(extra))

	return strings.TrimRight(line, " ")
}

// mcpImage is the step of the image of a server. A Host server has none.
func mcpImage(s environment.Status, m environment.MCPServer) (Step, bool) {
	name := config.MCPImageName(m.Name)
	if _, ok := s.Images[name]; !ok {
		return Step{}, false
	}

	return imageStep(s, name), true
}

// registriesGrouped is the box of the registries of the proxy: what the file
// declares for each one, and what the proxy sent since the daemon started.
func registriesGrouped(p Pen, s environment.Status) Grouped {
	g := Grouped{Title: "Registries", Detail: fmt.Sprintf("%d declared · not started", len(s.Registries))}

	var proxy *environment.Service

	for i := range s.Services {
		if s.Services[i].Name == "registry" {
			proxy = &s.Services[i]
		}
	}

	if proxy != nil && proxy.State == environment.ServiceRunning {
		g.Detail = fmt.Sprintf("%d %s", len(s.Registries), p.Good("through the proxy"))
		g.Footer = p.Dim(fmt.Sprintf("%s sent, %s since the daemon started (all registries)", Bytes(proxy.Bytes), plural(int(proxy.Requests), "request", "requests")))
	} else if proxy != nil && proxy.State != environment.ServiceNotRunning {
		g.Detail = fmt.Sprintf("%d declared · %s", len(s.Registries), p.Caution("the proxy does not answer"))
	}

	hostW, userW, pushW := 0, 0, 0
	rows := make([][3]string, len(s.Registries))

	for i, r := range s.Registries {
		push := "none"
		if len(r.Push) > 0 {
			push = strings.Join(r.Push, ", ")
		}

		rows[i] = [3]string{r.Host, "user " + r.Username, "push " + push}
		hostW, userW, pushW = max(hostW, len(r.Host)), max(userW, len(rows[i][1])), max(pushW, len(rows[i][2]))
	}

	for i, r := range s.Registries {
		line := fmt.Sprintf("%-*s  %-*s  %-*s", hostW, rows[i][0], userW, rows[i][1], pushW, rows[i][2])
		if r.Password != (config.Source{}) {
			line += "  password " + formatSource(r.Password)
		}

		g.Body = append(g.Body, line)
	}

	return g
}
