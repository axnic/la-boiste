package render

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"la-boiste/internal/plan"
)

// groupTitles are the titles of the subgraphs of the diagram. The sandbox has
// none: it is the centre of the diagram, not a part of it.
var groupTitles = map[plan.Group]string{
	plan.GroupHost:       "Host",
	plan.GroupDaemon:     "Daemon",
	plan.GroupMCPServers: "MCP servers",
	plan.GroupVolumes:    "Volumes",
	plan.GroupSecrets:    "Secrets",
	plan.GroupRegistries: "Registries",
	plan.GroupNetwork:    "Network out",
}

// Mermaid shape of each kind of node (flowchart shapes, Mermaid 11.3 or later).
var nodeShapes = map[plan.NodeKind]string{
	plan.NodeHost:          "stadium",   // the ADE or ssh client, outside of la boiste
	plan.NodeRegistryProxy: "lin-rect",  // a process of the Daemon
	plan.NodeSSHAgent:      "lin-rect",  // a process of the Daemon
	plan.NodeMCPService:    "lin-rect",  // a process of the Daemon
	plan.NodeBuilder:       "lin-rect",  // run by the CLI, not by the Daemon
	plan.NodeSandbox:       "fr-rect",   // a MicroVM
	plan.NodeMCPServer:     "h-cyl",     // serves tools, from a MicroVM
	plan.NodeMCPHost:       "h-cyl",     // the same, from a process of the Host: its group and its label say it
	plan.NodeFolder:        "docs",      // a dir volume
	plan.NodeDisk:          "lin-cyl",   // a disk volume
	plan.NodeHostFile:      "doc",       // a Host file
	plan.NodeRegistry:      "cyl",       // a database
	plan.NodePushRules:     "curv-trap", // shaped like a network target
	plan.NodeSecret:        "lean-r",    // data in transit
	plan.NodeNetwork:       "curv-trap", // a target
	plan.NodeLocalNetwork:  "cloud",
	plan.NodeInternet:      "cloud",
}

// fixedLabel is the label of a node that always reads the same.
func fixedLabel(label string) func(plan.Node) string {
	return func(plan.Node) string { return label }
}

// boldPrefixLabel is the label of a node: a bold word, then its name.
func boldPrefixLabel(prefix string) func(plan.Node) string {
	return func(n plan.Node) string { return "**" + prefix + "** " + n.Name }
}

// nodeLabels is the text of each kind of node, in the markdown of Mermaid:
// **bold** and new lines. A kind that is not here is a network target.
var nodeLabels = map[plan.NodeKind]func(plan.Node) string{
	plan.NodeHost:          fixedLabel("**ADE** / ssh client"),
	plan.NodeSandbox:       func(n plan.Node) string { return "**Sandbox**\n" + n.Name },
	plan.NodeRegistryProxy: fixedLabel("**Registry proxy**"),
	plan.NodeRegistry:      boldPrefixLabel("registry"),
	plan.NodePushRules:     func(n plan.Node) string { return strings.Join(n.Rules, "\n") },
	plan.NodeSSHAgent:      fixedLabel("**SSH agent filter**"),
	plan.NodeMCPService:    fixedLabel("**MCP service**"),
	plan.NodeMCPServer:     boldPrefixLabel("MCP"),
	plan.NodeMCPHost:       func(n plan.Node) string { return "**MCP** " + n.Name + " (Host)" },
	plan.NodeFolder:        boldPrefixLabel("folder"),
	plan.NodeDisk:          boldPrefixLabel("disk"),
	plan.NodeHostFile:      func(n plan.Node) string { return "**file** " + n.Name + " (Host)" },
	plan.NodeSecret:        func(n plan.Node) string { return "**" + n.Name + "**" },
	plan.NodeBuilder:       fixedLabel("**Image builder**"),
	plan.NodeInternet:      fixedLabel("**Internet**"),
}

// nodeLabel is the text of a node, in the markdown of Mermaid.
func nodeLabel(n plan.Node) string {
	if label, ok := nodeLabels[n.Kind]; ok {
		return label(n)
	}

	return networkLabel(n)
}

// networkLabel is the text of a network target: its domain, then its rules when
// they say more.
func networkLabel(n plan.Node) string {
	label := "**" + n.Name + "**"
	if len(n.Rules) > 1 || len(n.Rules) == 1 && n.Rules[0] != n.Name {
		label += "\n" + strings.Join(n.Rules, "\n")
	}

	return label
}

// edgeBold is the bold word of an edge: it gets parentheses when rules follow.
var edgeBold = regexp.MustCompile(`^\*\*(\w+)\*\*`)

// fixedEdge is the label of an edge that always reads the same.
func fixedEdge(label string) func(plan.Edge) string {
	return func(plan.Edge) string { return label }
}

// edgeLabels is the text of each kind of edge, in the markdown of Mermaid. A
// kind that is not here has no text.
var edgeLabels = map[plan.EdgeKind]func(plan.Edge) string{
	plan.EdgeSSH:         fixedEdge("ssh through connect"),
	plan.EdgeAllow:       fixedEdge("**allow**"),
	plan.EdgeSend:        fixedEdge("value sent only on"),
	plan.EdgeBuild:       func(e plan.Edge) string { return "**build** " + e.Detail }, // see groupBuilds
	plan.EdgeMount:       mountEdgeLabel,
	plan.EdgePlaceholder: fixedEdge("placeholder"),
	plan.EdgeProxy:       fixedEdge("localhost:5000"),
	plan.EdgeLogin:       func(e plan.Edge) string { return "login as " + e.Detail },
	plan.EdgePush:        fixedEdge("push"),
	plan.EdgeAgent:       fixedEdge("vsock 6000: one declared key"),
	plan.EdgeMCPService:  fixedEdge("vsock 7010: lbguest mcp"),
	plan.EdgeServer:      serverEdgeLabel,
	plan.EdgeDeny:        fixedEdge("✕ **deny**"),
}

// groupBuilds makes one edge of the builds that download the same from the same
// target, with the same change: a new server keeps its own green line. Detail
// then names all of them.
func groupBuilds(edges []plan.Edge) []plan.Edge {
	var out []plan.Edge

	at := map[string]int{}       // the place in out of each group
	builds := map[int][]string{} // the MCP servers of a group, "" for the sandbox

	for _, e := range edges {
		if e.Kind != plan.EdgeBuild {
			out = append(out, e)

			continue
		}

		key := fmt.Sprintf("%q %q %d %d", e.To, e.Rules, e.Mark, e.Reach)
		if _, ok := at[key]; !ok {
			at[key] = len(out)
			out = append(out, e)
		}

		builds[at[key]] = append(builds[at[key]], e.Detail)
	}

	for i, names := range builds {
		out[i].Detail = buildNames(names)
	}

	return out
}

// buildNames is "sandbox, MCP a, b": what the images are for.
func buildNames(names []string) string {
	slices.Sort(names)

	if names[0] != "" {
		return "MCP " + strings.Join(names, ", ")
	}

	if len(names) == 1 {
		return "sandbox"
	}

	return "sandbox, MCP " + strings.Join(names[1:], ", ")
}

// mountEdgeLabel gives the mode of a mount, then its path.
func mountEdgeLabel(e plan.Edge) string {
	if e.ReadOnly {
		return "**(RO)** " + e.Detail
	}

	return "**(RW)** " + e.Detail
}

// serverEdgeLabel gives the channel of an MCP server: Detail is its port,
// empty for stdio.
func serverEdgeLabel(e plan.Edge) string {
	if e.Detail != "" {
		return "**http** :" + e.Detail
	}

	return "**stdio**"
}

// edgeLabel is the text of an edge, in the markdown of Mermaid.
func edgeLabel(e plan.Edge) string {
	var label string
	if f, ok := edgeLabels[e.Kind]; ok {
		label = f(e)
	}

	if len(e.Rules) > 0 { // a partial use names its rules
		sep := " "
		if e.Kind == plan.EdgeBuild { // after a list of names
			sep = ": "
		}

		label = edgeBold.ReplaceAllString(label, "**($1)**") + sep + strings.Join(e.Rules, ", ")
	}

	return label
}

// arrow gives the line of an edge by what it carries: thick for a volume,
// dotted for a secret, plain for the network and the rest.
func arrow(e plan.Edge, kinds map[string]plan.NodeKind) string {
	l, r := "-->", "<-->"

	switch from, to := kinds[e.From], kinds[e.To]; {
	case to == plan.NodeFolder || to == plan.NodeDisk || to == plan.NodeHostFile:
		l, r = "==>", "<==>"
	case from == plan.NodeSecret || to == plan.NodeSecret:
		l, r = "-.->", "<-.->"
	}

	if e.Kind == plan.EdgeDeny {
		return "-.->"
	}

	if e.Both {
		return r
	}

	return l
}

var nonID = regexp.MustCompile(`[^A-Za-z0-9]`)

// mermaidID is the identifier of a node in the Mermaid text.
func mermaidID(id string) string { return "n_" + nonID.ReplaceAllString(id, "_") }

// quote makes a markdown string of Mermaid: **bold**, _italic_ and real new lines.
func quote(s string) string {
	return "\"`" + strings.ReplaceAll(strings.ReplaceAll(s, "`", "'"), `"`, "'") + "`\""
}

// palette is the fill colour of a node by change, for a light or a dark background.
type palette struct{ theme, added, changed, removed string }

var (
	lightPalette = palette{"default", "#dafbe1", "#fff1d6", "#ffebe9"}
	darkPalette  = palette{"dark", "#0f3d24", "#4a3412", "#4a1a1d"}
)

// reachWidths is the width in pixels of the line of an edge that opens more than
// some hosts: the wider the line, the more the MicroVM reaches.
var reachWidths = map[plan.Reach]int{
	plan.ReachRange:   7,
	plan.ReachProfile: 14,
}

// linkStyle is the line style of an edge: its change, and what it opens. A kept
// edge to some hosts has none.
func linkStyle(e plan.Edge) string {
	var style []string

	width, dash := reachWidths[e.Reach], "5 3"
	if width > 0 {
		dash = fmt.Sprintf("%d %d", 2*width, width)
	} else if e.Mark == plan.Added || e.Mark == plan.Removed {
		width = 3
	}

	switch {
	case e.Mark == plan.Added:
		style = append(style, "stroke:#2da44e")
	case e.Mark == plan.Removed || e.Kind == plan.EdgeDeny: // a kept deny is a dotted red line, to tell it from an allow
		style = append(style, "stroke:#cf222e")
	}

	if width > 0 {
		style = append(style, fmt.Sprintf("stroke-width:%dpx", width))
	}

	if e.Mark == plan.Removed {
		style = append(style, "stroke-dasharray:"+dash)
	}

	return strings.Join(style, ",")
}

// nodeClasses is the Mermaid class of a node by change. A kept node has none.
var nodeClasses = map[plan.Mark]string{
	plan.Added:   "added",
	plan.Changed: "changed",
	plan.Removed: "removed",
}

// mermaidWriter writes one diagram.
type mermaidWriter struct {
	w     io.Writer
	d     plan.Diagram
	kinds map[string]plan.NodeKind // the kind of each node, by ID
}

func (m mermaidWriter) line(format string, a ...any) { writef(m.w, format+"\n", a...) }

// Mermaid writes the diagram as a Mermaid flowchart. An addition is green, a
// change orange and a removal red. dark: the colours and the theme for a dark background.
func Mermaid(w io.Writer, d plan.Diagram, dark bool) {
	m := mermaidWriter{w: w, d: d, kinds: map[string]plan.NodeKind{}}
	for _, n := range d.Nodes {
		m.kinds[n.ID] = n.Kind
	}

	colors := lightPalette
	if dark {
		colors = darkPalette
	}

	m.header(colors.theme)
	m.groups()
	linkStyles := m.links()
	m.classes(colors)

	for _, c := range linkStyles {
		m.line("%s", c)
	}
}

// header opens the flowchart, with tight columns.
func (m mermaidWriter) header(theme string) {
	m.line("---\nconfig:\n  theme: %s\n  flowchart:\n    nodeSpacing: 12\n    padding: 6\n---\nflowchart LR", theme)
}

// groups writes the nodes. From left to right: the Host (with the Daemon in
// it), the MicroVMs, then what they use (volumes, secrets, registries, network).
func (m mermaidWriter) groups() {
	m.group(plan.GroupHost, "  ", func() { m.group(plan.GroupDaemon, "    ", nil) })
	m.group(plan.GroupSandbox, "  ", nil)

	for _, g := range []plan.Group{plan.GroupMCPServers, plan.GroupVolumes, plan.GroupSecrets, plan.GroupRegistries, plan.GroupNetwork} {
		m.group(g, "  ", nil)
	}
}

// group writes the nodes of a group, in a subgraph when it has a title; nested
// writes the group that sits inside.
func (m mermaidWriter) group(g plan.Group, indent string, nested func()) {
	var in []plan.Node

	for _, n := range m.d.Nodes {
		if n.Kind.Group() == g {
			in = append(in, n)
		}
	}

	if len(in) == 0 && nested == nil {
		return
	}

	title := groupTitles[g]
	if title != "" {
		m.line("%ssubgraph %s[%s]", indent, mermaidID("g_"+title), quote(title))
		indent += "  "
	}

	for _, n := range in {
		m.line("%s%s@{ shape: %s, label: %s }", indent, mermaidID(n.ID), nodeShapes[n.Kind], quote(nodeLabel(n)))
	}

	if nested != nil {
		nested()
	}

	if title != "" {
		m.line("%send", indent[:len(indent)-2])
	}
}

// links writes the edges and returns the linkStyle lines: the changes and the
// large openings. The edges come in the order of their text: their number
// in linkStyle must not depend on how the diagram holds them.
func (m mermaidWriter) links() []string {
	type link struct {
		edge  plan.Edge
		label string
	}

	edges := groupBuilds(m.d.Edges)

	links := make([]link, len(edges))
	for i, e := range edges {
		links[i] = link{e, edgeLabel(e)}
	}

	sortKey := func(l link) string { return l.edge.From + ">" + l.edge.To + ">" + l.label }

	slices.SortFunc(links, func(a, b link) int { return strings.Compare(sortKey(a), sortKey(b)) })

	var styles []string

	for i, l := range links {
		m.line("  %s %s|%s| %s", mermaidID(l.edge.From), arrow(l.edge, m.kinds), quote(l.label), mermaidID(l.edge.To))

		if style := linkStyle(l.edge); style != "" {
			styles = append(styles, fmt.Sprintf("  linkStyle %d %s", i, style))
		}
	}

	return styles
}

// classes writes the classes of the nodes: the change of each one, the compact
// size of the network targets, and the large sandbox at the centre.
func (m mermaidWriter) classes(colors palette) {
	m.line("  classDef net font-size:12px") // compact targets
	m.line("  classDef added fill:%s,stroke:#2da44e,stroke-width:2px", colors.added)
	m.line("  classDef changed fill:%s,stroke:#d97706,stroke-width:2px", colors.changed)
	m.line("  classDef removed fill:%s,stroke:#cf222e,stroke-width:2px,stroke-dasharray:5 3", colors.removed)

	for _, n := range m.d.Nodes {
		if class, ok := nodeClasses[n.Mark]; ok {
			m.line("  class %s %s", mermaidID(n.ID), class)
		}
	}

	var targets []string

	for _, n := range m.d.Nodes {
		if n.Kind.Group() == plan.GroupNetwork {
			targets = append(targets, mermaidID(n.ID))
		}
	}

	if len(targets) > 0 {
		m.line("  class %s net", strings.Join(targets, ","))
	}

	for _, n := range m.d.Nodes {
		if n.Kind == plan.NodeSandbox { // the sandbox is the centre of the diagram
			m.line("  style %s font-size:28px,stroke-width:4px", mermaidID(n.ID))
		}
	}
}
