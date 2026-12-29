package render

import (
	"fmt"
	"maps"
	"slices"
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

// StartStep prints one step of a start: each line has its mark in the same
// column, a line that worked too. The steps come one at a time, so the name has
// the width of 14.
func (u *Terminal) StartStep(s Step) {
	mark := u.Pen.Symbol(s.Sym)
	if s.Sym == Done {
		mark = u.Pen.Good("✔")
	}

	line := u.Pen.layout(mark, s.Kind, s.Name, 14, s.Sym.code(), s.Verb, u.Pen.Dim(s.Extra))
	writeln(u.Out, strings.TrimRight(line, " "))
}

// columns is the line of a step: the mark (a space for a step that worked), the
// kind, the name, the verb and the detail.
func (p Pen) columns(s Step, nameW int) string {
	mark := p.paint(s.Sym.code(), statusMarks[s.Sym])

	return strings.TrimRight(p.row(mark, s.Kind, s.Name, nameW, s.Sym.code(), s.Verb, p.Dim(s.Extra)), " ")
}

// row is the columns of a line of the list of status: mark and rest are
// painted.
func (p Pen) row(mark, kind, name string, nameW int, verbCode, verb, rest string) string {
	return fmt.Sprintf("%s %s %s %s %s", mark, p.Bold(fmt.Sprintf("%-7s", kind)), fmt.Sprintf("%-*s", nameW, name), p.pad(verbCode, verb, 10), rest)
}

// daemonTree is the daemon: a line for its process, and under it a branch for
// each of its services, which run inside it. A mark keeps the first column.
func daemonTree(p Pen, s environment.Status) []string {
	detail := "not running"

	running, nameW, verbW := 0, 0, 0
	for _, sv := range s.Services {
		nameW = max(nameW, len(sv.Name))
		verbW = max(verbW, len(serviceStep(sv).Verb))

		if sv.State == environment.ServiceRunning {
			running++
		}
	}

	if s.Daemon.Running {
		count := plural(running, "service", "services")
		if running != len(s.Services) {
			count = fmt.Sprintf("%d of %s", running, plural(len(s.Services), "service", "services"))
		}

		detail = fmt.Sprintf("%s running  pid %d", count, s.Daemon.PID)
	}

	if s.Daemon.Unreadable {
		detail = fmt.Sprintf("pid %d", s.Daemon.PID)
	}

	lines := []string{"  " + p.Bold("Daemon") + " " + p.Dim("· "+detail)}

	if s.Daemon.Unreadable {
		return append(lines, p.Error("✗")+" "+p.Dim("└─")+" unreadable answer: restart the sandbox with la-boiste stop, then start")
	}

	for i, sv := range s.Services {
		st := serviceStep(sv)

		mark, branch := " ", "├─"
		if st.Sym == Warn || st.Sym == Failed {
			mark = p.paint(st.Sym.code(), statusMarks[st.Sym])
		}

		if i == len(s.Services)-1 {
			branch = "└─"
		}

		line := fmt.Sprintf("%s %s %-*s  %s  %s", mark, p.Dim(branch), nameW, sv.Name, p.pad(st.Sym.code(), st.Verb, verbW), p.Dim(st.Extra))
		lines = append(lines, strings.TrimRight(line, " "))
	}

	return lines
}

// imagesGrouped is the box of the images: the one of the sandbox first, then the
// ones of the MCP servers, each with its state, its ID, its size and its age.
func imagesGrouped(p Pen, s environment.Status) Grouped {
	names := slices.Sorted(maps.Keys(s.Images))
	if i := slices.Index(names, config.SandboxImage); i > 0 {
		names = slices.Insert(slices.Delete(names, i, i+1), 0, config.SandboxImage)
	}

	nameW, idW := 0, 0
	rows := make([]Step, len(names))

	for i, name := range names {
		rows[i] = imageStep(s, name)
		nameW = max(nameW, len(name))

		// A built image shows its hash, an existing one its reference.
		switch s.Images[name] {
		case environment.ImageCurrent:
			rows[i].Extra = s.Built[name][:min(12, len(s.Built[name]))]
		case environment.ImageReference:
			rows[i].Extra = s.ImageRefs[name].Ref
		case environment.ImageMissing, environment.ImageStale:
			continue // the extra is a sentence, not an ID
		}

		idW = max(idW, len(rows[i].Extra))
	}

	g := Grouped{Title: "Images", Detail: fmt.Sprint(len(names)), Gutter: true}

	for i, name := range names {
		row, ref := rows[i], s.ImageRefs[name]

		mark, code := " ", Done.code()

		switch row.Sym {
		case Warn:
			mark, code = p.Warning("!"), row.Sym.code()
		case Skip:
			code = row.Sym.code()
		case Done, Failed:
		}

		extra := p.Dim(row.Extra)

		if ref.Present && (s.Images[name] == environment.ImageCurrent || s.Images[name] == environment.ImageReference) {
			age := ""
			if !ref.Created.IsZero() {
				age = ago(ref.Created)
			}

			extra = p.Dim(fmt.Sprintf("%-*s  %-9s  %s", idW, row.Extra, Bytes(ref.Bytes), age))
		}

		line := fmt.Sprintf("%s %-*s  %s  %s", mark, nameW, name, p.pad(code, row.Verb, 10), extra)
		g.Body = append(g.Body, strings.TrimRight(line, " "))
	}

	return g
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
		code = Done.code()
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

	g.Detail, g.Gutter = fmt.Sprint(len(servers)), true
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

		code = Done.code()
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
		g.Footer = p.Dim(fmt.Sprintf("%s transferred, %s since the daemon started (all registries)", Bytes(proxy.Bytes), plural(int(proxy.Requests), "request", "requests")))
	} else if proxy != nil && proxy.State != environment.ServiceNotRunning {
		g.Detail = fmt.Sprintf("%d declared · %s", len(s.Registries), p.Caution("the proxy does not answer"))
	}

	hostW := 0
	for _, r := range s.Registries {
		hostW = max(hostW, len(r.Host))
	}

	// The source of the password is not here: plan shows it.
	for _, r := range s.Registries {
		line := fmt.Sprintf("%-*s  %s", hostW, r.Host, p.Dim("user "+r.Username))
		if len(r.Push) == 0 {
			line += "  " + p.Dim("no push")
		}

		g.Body = append(g.Body, line)

		for i, repo := range r.Push {
			branch := "├─"
			if i == len(r.Push)-1 {
				branch = "└─"
			}

			g.Body = append(g.Body, p.Dim(branch)+" "+p.Caution("push")+"  "+repo)
		}
	}

	return g
}
