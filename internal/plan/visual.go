package plan

import (
	"encoding/json"
	"fmt"
	"io"
	"net/netip"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"la-boiste/internal/config"
)

// item is a node of the diagram. group is the subgraph that holds it ("" for
// none). sig holds what a change of the node is made of but the diagram does
// not show (the content of a MicroVM).
type item struct{ label, group, sig, shape string }

// edge: from is the Host side or the user of the other end. both: the flow
// goes both ways. The Host stays on the left because it is always "from".
type edge struct {
	from, to, label string
	both            bool
}

type graph struct {
	nodes map[string]item
	edges map[string]edge // by "from>to>label"
	uses  map[string]*use // network openings, merged by domain: see flush
}

// use is what one source opens in one domain: its rules.
type use struct {
	from, label, group string
	rules              map[string]bool
}

func newGraph() *graph {
	return &graph{map[string]item{}, map[string]edge{}, map[string]*use{}}
}

// Mermaid shape of each group (flowchart shapes, Mermaid 11.3 or later).
var shapes = map[string]string{
	"Host":        "stadium",   // the ADE or ssh client, outside of la boiste
	"Daemon":      "lin-rect",  // a process of the Daemon
	"":            "fr-rect",   // the sandbox: a MicroVM
	"MCP servers": "h-cyl",     // a MicroVM that serves tools through a channel
	"Volumes":     "lin-cyl",   // disk storage
	"Registries":  "cyl",       // a database
	"Secrets":     "lean-r",    // data in transit
	"Network out": "curv-trap", // a target
}

// shortImage is image() with a Dockerfile named by its file name only.
func shortImage(i config.Image) string {
	if i.Dockerfile != nil && i.Dockerfile.Path != "" {
		return "Dockerfile " + filepath.Base(i.Dockerfile.Path)
	}
	return imageText(i)
}

func (g *graph) node(id, group, label string) {
	g.nodes[id] = item{label, group, "", shapes[group]}
}

// withSig records the hidden content of a node.
func (g *graph) withSig(id, sig string) {
	it := g.nodes[id]
	it.sig = sig
	g.nodes[id] = it
}

const (
	allowLabel = "**allow**"
	sentLabel  = "value sent only on" // always followed by its target
)

// buildLabel says which image the image builder downloads for.
func buildLabel(who string) string {
	if who == "sandbox" {
		return "**build** sandbox"
	}
	return "**build** MCP " + who
}

// domain is the node of a rule: the last two labels of the host, so that a
// domain, its subdomains and its ports share one node. An address or a range
// keeps its own node, unless it opens the local network: one node for all of them.
// ponytail: "co.uk" would merge every site of the suffix; a public suffix list if it matters.
func domain(rule string) string {
	if Local(rule) { // every opening of the local network shares one node
		return "local network"
	}
	h := strings.TrimSuffix(rule, "/udp")
	if i := strings.LastIndex(h, ":"); i >= 0 {
		h = h[:i]
	}
	h = strings.TrimPrefix(h, "*.")
	if _, err := netip.ParseAddr(strings.SplitN(h, "/", 2)[0]); err == nil {
		return rule
	}
	l := strings.Split(strings.ToLower(h), ".")
	if len(l) > 2 {
		l = l[len(l)-2:]
	}
	return strings.Join(l, ".")
}

// use records that from opens rule, with an edge named label. flush draws it.
func (g *graph) use(from, label, rule string) {
	k := from + "|" + label + "|" + domain(rule)
	if g.uses[k] == nil {
		g.uses[k] = &use{from, label, domain(rule), map[string]bool{}}
	}
	g.uses[k].rules[rule] = true
}

// flush draws the targets: one node by domain that lists its rules, and one edge by source that
// lists its rules when the source uses only a part of the rules of the node.
func (g *graph) flush() {
	all := map[string]map[string]bool{}
	for _, u := range g.uses {
		if all[u.group] == nil {
			all[u.group] = map[string]bool{}
		}
		for r := range u.rules {
			all[u.group][r] = true
		}
	}
	for d, rules := range all {
		rs := sortedKeys(rules)
		label := "**" + d + "**"
		if len(rs) > 1 || rs[0] != d {
			label += "\n" + strings.Join(rs, "\n")
		}
		g.node("net_"+d, "Network out", label)
		if d == "local network" {
			g.shape("net_"+d, "cloud")
		}
	}
	for _, u := range g.uses {
		label := u.label
		if u.label == sentLabel || len(u.rules) != len(all[u.group]) { // a partial use names its rules
			label = rePart.ReplaceAllString(label, "**($1)**") + " " + strings.Join(sortedKeys(u.rules), ", ") // (allow) rules
		}
		g.edge(u.from, "net_"+u.group, label)
	}
}

func (g *graph) shape(id, shape string) {
	it := g.nodes[id]
	it.shape = shape
	g.nodes[id] = it
}

func (g *graph) edge(from, to, label string) {
	g.edges[from+">"+to+">"+label] = edge{from, to, label, false}
}

func (g *graph) both(from, to, label string) {
	g.edges[from+">"+to+">"+label] = edge{from, to, label, true}
}

// model draws a configuration: the Host, the Daemon with its processes, the
// sandbox, the MCP servers, the volumes, and every network opening with who
// uses it.
func model(s *config.Spec) *graph {
	g := newGraph()
	g.node("ade", "Host", "**ADE** / ssh client")
	g.node("supervisor", "Daemon", "**Supervisor**")
	g.node("sb", "", "**Sandbox**\n"+s.Name)
	g.withSig("sb", s.SandboxHash()) // image, resources, mounts, env, secrets, network
	g.edge("ade", "sb", "ssh through connect")
	g.edge("supervisor", "sb", "supervises")

	out := func(who string, rules []string) {
		for _, r := range rules {
			g.use(who, allowLabel, r)
		}
	}
	vols := func(who string, m map[string]config.Volume) {
		for path, v := range m {
			// folder: a dir volume, disk: a disk volume, file: a Host file
			id, label, shape := "vol_"+v.Name, "**folder** "+v.Name, "docs"
			switch v.Kind {
			case "file":
				id, label, shape = "file_"+path, "**file** "+v.Path+" (Host)", "doc"
			case "disk":
				label, shape = "**disk** "+v.Name, "lin-cyl"
			}
			mode := "**(RW)**"
			if v.Mode == "ro" {
				mode = "**(RO)**"
			}
			g.node(id, "Volumes", label)
			g.shape(id, shape)
			g.withSig(id, volume(v))
			g.edge(who, id, mode+" "+path)
		}
	}
	secrets := func(who string, m map[string]config.Secret) {
		for n, sec := range m {
			id := who + "_secret_" + n
			g.node(id, "Secrets", "**"+n+"**")
			g.withSig(id, source(sec.From))
			g.edge(who, id, "placeholder")
			for _, to := range sec.SendTo {
				g.use(id, sentLabel, to)
			}
		}
	}
	out("sb", s.Allow())
	vols("sb", s.Sandbox.Mounts)
	secrets("sb", s.Sandbox.Secrets)

	if len(s.Toolset.Registries) > 0 || s.Sandbox.Image.Mise != nil && s.Sandbox.Image.Mise.ContainerEngine != nil {
		g.node("regproxy", "Daemon", "**Registry proxy**")
		g.both("regproxy", "sb", "localhost:5000")
		for h, r := range s.Toolset.Registries {
			g.node("reg_"+h, "Registries", "**registry** "+h)
			g.edge("regproxy", "reg_"+h, "login as "+r.Username)
			if len(r.Push) > 0 { // the push rules, next to it, shaped like a network target
				g.node("push_"+h, "Registries", strings.Join(r.Push, "\n"))
				g.shape("push_"+h, "curv-trap")
				g.edge("reg_"+h, "push_"+h, "push")
			}
		}
	}
	if m := s.Sandbox.Image.Mise; m != nil && m.Git != nil && m.Git.Sign != nil {
		g.node("agent", "Daemon", "**SSH agent filter**")
		g.both("agent", "sb", "vsock 6000: one declared key")
	}
	if len(s.Toolset.MCP.Servers) > 0 {
		g.node("agg", "Daemon", "**MCP aggregator**")
		g.both("agg", "sb", "**http** 127.0.0.1:4483/mcp")
	}
	for n, srv := range s.Toolset.MCP.Servers {
		id := "mcp_" + n
		kind := "**stdio**"
		if srv.Port != 0 {
			kind = fmt.Sprintf("**http** :%d", srv.Port)
		}
		g.node(id, "MCP servers", "**MCP** "+n)
		b, _ := json.Marshal(srv)
		g.withSig(id, string(b)+strings.Join(s.AllowMCP(n), " ")) // all that defines the server
		g.both("agg", id, kind)
		out(id, s.AllowMCP(n))
		vols(id, srv.Mounts)
		secrets(id, srv.Secrets)
	}
	for _, who := range append([]string{"sandbox"}, keys(s.Toolset.MCP.Servers)...) {
		i := s.Sandbox.Image
		if who != "sandbox" {
			i = s.Toolset.MCP.Servers[who].Image
		}
		if i.Build != nil {
			g.node("builder", "Host", "**Image builder**")
			g.nodes["builder"] = item{"**Image builder**", "Host", "", "lin-rect"} // run by the CLI, not by the Daemon
			if len(i.Build.AllowOutbound) == 0 {
				g.node("net_*public", "Network out", "**Internet**")
				g.shape("net_*public", "cloud")
				g.edge("builder", "net_*public", buildLabel(who))
			}
			for _, r := range i.Build.AllowOutbound {
				g.use("builder", buildLabel(who), r)
			}
		}
	}
	g.flush()
	return g
}

var (
	rePart = regexp.MustCompile(`^\*\*(\w+)\*\*`) // the bold word of an edge: it gets parentheses when rules follow
	nonID  = regexp.MustCompile(`[^A-Za-z0-9]`)
)

// Node and Edge are one element of the plan graph, with its change since the
// last start: Status is "added", "changed", "removed" or "" (unchanged).
type Node struct {
	ID, Label, Group, Shape, Status string
}
type Edge struct {
	From, To, Label string
	Both            bool
	Status          string
}

// Diff gives the nodes and the edges of s, with what changed since old (the
// configuration of the last start; nil: none, so everything is new). stale: the
// images changed since their build (an image can change with no change of the file).
func Diff(s, old *config.Spec, stale map[string]bool) ([]Node, []Edge) {
	cur := model(s)
	prev := newGraph()
	if old != nil {
		prev = model(old)
	}
	staleNode := map[string]bool{"sb": stale["sandbox"]}
	for n := range s.Toolset.MCP.Servers {
		staleNode["mcp_"+n] = stale["mcp-"+n]
	}
	all := map[string]item{} // the nodes of both, the current one first
	for id, it := range prev.nodes {
		all[id] = it
	}
	for id, it := range cur.nodes {
		all[id] = it
	}
	var nodes []Node
	for _, id := range sortedKeys(all) {
		it := all[id]
		st := ""
		a, inNew := cur.nodes[id]
		b, inOld := prev.nodes[id]
		switch {
		case !inOld:
			st = "added"
		case !inNew:
			st = "removed"
		case a.label != b.label || a.sig != b.sig || staleNode[id]:
			st = "changed"
		}
		nodes = append(nodes, Node{id, it.label, it.group, it.shape, st})
	}
	all2 := map[string]edge{}
	for _, g := range []*graph{prev, cur} {
		for id, e := range g.edges {
			all2[id] = e
		}
	}
	var edges []Edge
	for _, id := range sortedKeys(all2) {
		e := all2[id]
		st := ""
		_, inNew := cur.edges[id]
		_, inOld := prev.edges[id]
		switch {
		case !inNew:
			st = "removed"
		case !inOld:
			st = "added"
		}
		edges = append(edges, Edge{e.from, e.to, e.label, e.both, st})
	}
	return nodes, edges
}

// Visual writes a Mermaid flowchart of s. With old, an addition is green, a
// change orange and a removal red. dark: the colours and the theme for a dark background.
func Visual(w io.Writer, s, old *config.Spec, stale map[string]bool, dark bool) {
	ns, es := Diff(s, old, stale)
	nodes := map[string]item{}
	status := map[string]string{}
	var ids []string
	for _, n := range ns {
		nodes[n.ID] = item{label: n.Label, group: n.Group, shape: n.Shape}
		status[n.ID] = n.Status
		ids = append(ids, n.ID)
	}
	mid := func(id string) string { return "n_" + nonID.ReplaceAllString(id, "_") }
	p := func(f string, a ...any) { fmt.Fprintf(w, f+"\n", a...) }
	// A markdown string of Mermaid: **bold**, _italic_ and real new lines.
	q := func(s string) string {
		return "\"`" + strings.ReplaceAll(strings.ReplaceAll(s, "`", "'"), `"`, "'") + "`\""
	}
	group := func(name, indent string, nested func()) {
		var in []string
		for _, id := range ids {
			if nodes[id].group == name {
				in = append(in, id)
			}
		}
		if len(in) == 0 && nested == nil {
			return
		}
		if name != "" {
			p("%ssubgraph %s[%s]", indent, mid("g_"+name), q(name))
			indent += "  "
		}
		for _, id := range in {
			it := nodes[id]
			p("%s%s@{ shape: %s, label: %s }", indent, mid(id), it.shape, q(it.label))
		}
		if nested != nil {
			nested()
		}
		if name != "" {
			p("%send", indent[:len(indent)-2])
		}
	}

	theme := "default"
	added, changed, removed := "#dafbe1", "#fff1d6", "#ffebe9"
	if dark {
		theme, added, changed, removed = "dark", "#0f3d24", "#4a3412", "#4a1a1d"
	}
	p("---\nconfig:\n  theme: %s\n  flowchart:\n    nodeSpacing: 12\n    padding: 6\n---\nflowchart LR", theme) // tight columns
	// Left to right: the Host (with the Daemon in it), the MicroVMs, then what
	// they use (volumes, secrets, registries, network).
	group("Host", "  ", func() { group("Daemon", "    ", nil) })
	group("", "  ", nil)
	for _, g := range []string{"MCP servers", "Volumes", "Secrets", "Registries", "Network out"} {
		group(g, "  ", nil)
	}

	var colors []string
	for i, x := range es {
		e := edge{x.From, x.To, x.Label, x.Both}
		p("  %s %s|%s| %s", mid(e.from), arrow(e), q(e.label), mid(e.to))
		switch x.Status {
		case "added":
			colors = append(colors, fmt.Sprintf("  linkStyle %d stroke:#2da44e,stroke-width:3px", i))
		case "removed":
			colors = append(colors, fmt.Sprintf("  linkStyle %d stroke:#cf222e,stroke-width:3px,stroke-dasharray:5 3", i))
		}
	}
	p("  classDef net font-size:12px") // compact targets
	p("  classDef added fill:%s,stroke:#2da44e,stroke-width:2px", added)
	p("  classDef changed fill:%s,stroke:#d97706,stroke-width:2px", changed)
	p("  classDef removed fill:%s,stroke:#cf222e,stroke-width:2px,stroke-dasharray:5 3", removed)
	for _, id := range ids {
		if st := status[id]; st != "" {
			p("  class %s %s", mid(id), st)
		}
	}
	var targets []string
	for _, id := range ids {
		if nodes[id].group == "Network out" {
			targets = append(targets, mid(id))
		}
	}
	if len(targets) > 0 {
		p("  class %s net", strings.Join(targets, ","))
	}
	p("  style n_sb font-size:28px,stroke-width:4px") // the sandbox is the centre of the diagram
	for _, c := range colors {
		p("%s", c)
	}
}

// arrow gives the line of an edge by what it carries: thick for a volume,
// dotted for a secret, plain for the network and the rest.
func arrow(e edge) string {
	l, r := "-->", "<-->"
	switch {
	case strings.HasPrefix(e.to, "vol_") || strings.HasPrefix(e.to, "file_"):
		l, r = "==>", "<==>"
	case strings.Contains(e.from, "_secret_") || strings.Contains(e.to, "_secret_"):
		l, r = "-.->", "<-.->"
	}
	if e.both {
		return r
	}
	return l
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// imageText describes an image in words, for a label.
func imageText(i config.Image) string {
	switch {
	case i.Dockerfile != nil:
		return "build of a Dockerfile"
	case i.Mise != nil:
		return fmt.Sprintf("managed image (harness %v, %d tools)", i.Mise.Harness, len(i.Mise.Tools))
	}
	return "image " + i.Ref
}

func volume(v config.Volume) string {
	if v.Kind == "disk" {
		return "disk " + v.Size
	}
	return v.Kind
}
