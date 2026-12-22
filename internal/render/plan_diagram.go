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
	plan.NodeSupervisor:    "lin-rect",  // a process of the Daemon
	plan.NodeRegistryProxy: "lin-rect",  // a process of the Daemon
	plan.NodeSSHAgent:      "lin-rect",  // a process of the Daemon
	plan.NodeAggregator:    "lin-rect",  // a process of the Daemon
	plan.NodeBuilder:       "lin-rect",  // run by the CLI, not by the Daemon
	plan.NodeSandbox:       "fr-rect",   // a MicroVM
	plan.NodeMCPServer:     "h-cyl",     // a MicroVM that serves tools through a channel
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

// nodeLabel is the text of a node, in the markdown of Mermaid: **bold** and new lines.
func nodeLabel(n plan.Node) string {
	switch n.Kind {
	case plan.NodeHost:
		return "**ADE** / ssh client"
	case plan.NodeSupervisor:
		return "**Supervisor**"
	case plan.NodeSandbox:
		return "**Sandbox**\n" + n.Name
	case plan.NodeRegistryProxy:
		return "**Registry proxy**"
	case plan.NodeRegistry:
		return "**registry** " + n.Name
	case plan.NodePushRules:
		return strings.Join(n.Rules, "\n")
	case plan.NodeSSHAgent:
		return "**SSH agent filter**"
	case plan.NodeAggregator:
		return "**MCP aggregator**"
	case plan.NodeMCPServer:
		return "**MCP** " + n.Name
	case plan.NodeFolder:
		return "**folder** " + n.Name
	case plan.NodeDisk:
		return "**disk** " + n.Name
	case plan.NodeHostFile:
		return "**file** " + n.Name + " (Host)"
	case plan.NodeSecret:
		return "**" + n.Name + "**"
	case plan.NodeBuilder:
		return "**Image builder**"
	case plan.NodeInternet:
		return "**Internet**"
	}
	// A network target: its domain, then its rules when they say more.
	label := "**" + n.Name + "**"
	if len(n.Rules) > 1 || len(n.Rules) == 1 && n.Rules[0] != n.Name {
		label += "\n" + strings.Join(n.Rules, "\n")
	}
	return label
}

// edgeBold is the bold word of an edge: it gets parentheses when rules follow.
var edgeBold = regexp.MustCompile(`^\*\*(\w+)\*\*`)

// edgeLabel is the text of an edge, in the markdown of Mermaid.
func edgeLabel(e plan.Edge) string {
	var label string
	switch e.Kind {
	case plan.EdgeSSH:
		label = "ssh through connect"
	case plan.EdgeSupervises:
		label = "supervises"
	case plan.EdgeAllow:
		label = "**allow**"
	case plan.EdgeSend:
		label = "value sent only on"
	case plan.EdgeBuild:
		label = "**build** sandbox"
		if e.Detail != "" {
			label = "**build** MCP " + e.Detail
		}
	case plan.EdgeMount:
		mode := "**(RW)**"
		if e.ReadOnly {
			mode = "**(RO)**"
		}
		label = mode + " " + e.Detail
	case plan.EdgePlaceholder:
		label = "placeholder"
	case plan.EdgeProxy:
		label = "localhost:5000"
	case plan.EdgeLogin:
		label = "login as " + e.Detail
	case plan.EdgePush:
		label = "push"
	case plan.EdgeAgent:
		label = "vsock 6000: one declared key"
	case plan.EdgeAggregator:
		label = "**http** 127.0.0.1:4483/mcp"
	case plan.EdgeServer:
		label = "**stdio**"
		if e.Detail != "" {
			label = "**http** :" + e.Detail
		}
	}
	if len(e.Rules) > 0 { // a partial use names its rules
		label = edgeBold.ReplaceAllString(label, "**($1)**") + " " + strings.Join(e.Rules, ", ")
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
	if e.Both {
		return r
	}
	return l
}

var nonID = regexp.MustCompile(`[^A-Za-z0-9]`)

// Mermaid writes the diagram as a Mermaid flowchart. An addition is green, a
// change orange and a removal red. dark: the colours and the theme for a dark background.
func Mermaid(w io.Writer, d plan.Diagram, dark bool) {
	nodes := map[string]plan.Node{}
	kinds := map[string]plan.NodeKind{}
	for _, n := range d.Nodes {
		nodes[n.ID] = n
		kinds[n.ID] = n.Kind
	}
	mermaidID := func(id string) string { return "n_" + nonID.ReplaceAllString(id, "_") }
	p := func(format string, a ...any) { fmt.Fprintf(w, format+"\n", a...) }
	// A markdown string of Mermaid: **bold**, _italic_ and real new lines.
	quote := func(s string) string {
		return "\"`" + strings.ReplaceAll(strings.ReplaceAll(s, "`", "'"), `"`, "'") + "`\""
	}
	// group writes the nodes of a group, in a subgraph when it has a title; nested
	// writes the group that sits inside.
	group := func(g plan.Group, indent string, nested func()) {
		var in []plan.Node
		for _, n := range d.Nodes {
			if n.Kind.Group() == g {
				in = append(in, n)
			}
		}
		if len(in) == 0 && nested == nil {
			return
		}
		title := groupTitles[g]
		if title != "" {
			p("%ssubgraph %s[%s]", indent, mermaidID("g_"+title), quote(title))
			indent += "  "
		}
		for _, n := range in {
			p("%s%s@{ shape: %s, label: %s }", indent, mermaidID(n.ID), nodeShapes[n.Kind], quote(nodeLabel(n)))
		}
		if nested != nil {
			nested()
		}
		if title != "" {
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
	group(plan.GroupHost, "  ", func() { group(plan.GroupDaemon, "    ", nil) })
	group(plan.GroupSandbox, "  ", nil)
	for _, g := range []plan.Group{plan.GroupMCPServers, plan.GroupVolumes, plan.GroupSecrets, plan.GroupRegistries, plan.GroupNetwork} {
		group(g, "  ", nil)
	}

	// The links come in the order of their text: their number in linkStyle
	// must not depend on how the diagram holds them.
	type link struct {
		edge  plan.Edge
		label string
	}
	links := make([]link, len(d.Edges))
	for i, e := range d.Edges {
		links[i] = link{e, edgeLabel(e)}
	}
	sortKey := func(l link) string { return l.edge.From + ">" + l.edge.To + ">" + l.label }
	slices.SortFunc(links, func(a, b link) int { return strings.Compare(sortKey(a), sortKey(b)) })

	var colors []string
	for i, l := range links {
		p("  %s %s|%s| %s", mermaidID(l.edge.From), arrow(l.edge, kinds), quote(l.label), mermaidID(l.edge.To))
		switch l.edge.Mark {
		case plan.Added:
			colors = append(colors, fmt.Sprintf("  linkStyle %d stroke:#2da44e,stroke-width:3px", i))
		case plan.Removed:
			colors = append(colors, fmt.Sprintf("  linkStyle %d stroke:#cf222e,stroke-width:3px,stroke-dasharray:5 3", i))
		}
	}
	p("  classDef net font-size:12px") // compact targets
	p("  classDef added fill:%s,stroke:#2da44e,stroke-width:2px", added)
	p("  classDef changed fill:%s,stroke:#d97706,stroke-width:2px", changed)
	p("  classDef removed fill:%s,stroke:#cf222e,stroke-width:2px,stroke-dasharray:5 3", removed)
	for _, n := range d.Nodes {
		switch n.Mark {
		case plan.Added:
			p("  class %s added", mermaidID(n.ID))
		case plan.Changed:
			p("  class %s changed", mermaidID(n.ID))
		case plan.Removed:
			p("  class %s removed", mermaidID(n.ID))
		}
	}
	var targets []string
	for _, n := range d.Nodes {
		if n.Kind.Group() == plan.GroupNetwork {
			targets = append(targets, mermaidID(n.ID))
		}
	}
	if len(targets) > 0 {
		p("  class %s net", strings.Join(targets, ","))
	}
	for _, n := range d.Nodes {
		if n.Kind == plan.NodeSandbox { // the sandbox is the centre of the diagram
			p("  style %s font-size:28px,stroke-width:4px", mermaidID(n.ID))
		}
	}
	for _, c := range colors {
		p("%s", c)
	}
}
