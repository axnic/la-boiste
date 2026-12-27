package plan

import (
	"fmt"
	"maps"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"la-boiste/internal/config"
)

// NodeKind is what a node of the diagram stands for. The zero value is
// NodeUnknown, which the diagram never holds.
type NodeKind int

// The nodes of the diagram.
const (
	NodeUnknown       NodeKind = iota
	NodeHost                   // the ADE or the ssh client, outside of la boiste
	NodeSandbox                // the MicroVM of the sandbox: Name is the name of the environment
	NodeRegistryProxy          // the registry proxy of the Daemon
	NodeRegistry               // a registry: Name is its host
	NodePushRules              // the push rules of a registry: Rules
	NodeSSHAgent               // the filter of the ssh agent
	NodeMCPService             // the MCP service of the Daemon
	NodeMCPServer              // a MicroVM that serves tools: Name is the server
	NodeMCPHost                // a server that runs on the Host: Name is the server
	NodeFolder                 // a volume of files: Name
	NodeDisk                   // a volume of disk: Name
	NodeHostFile               // a file of the Host: Name is its path
	NodeSecret                 // a secret: Name
	NodeBuilder                // the image builder, run by the CLI
	NodeNetwork                // a domain, an address or a range: Name, with the Rules that open it
	NodeLocalNetwork           // every opening of the local network: Name, with the Rules
	NodeInternet               // the whole public Internet
)

// Group is the part of the diagram that a node sits in.
type Group int

// The groups of the diagram, from the Host (with the Daemon in it) to the
// network.
const (
	GroupHost       Group = iota // the Host
	GroupDaemon                  // the Daemon, inside the Host
	GroupSandbox                 // the MicroVM of the sandbox
	GroupMCPServers              // the MicroVMs of the MCP servers
	GroupVolumes                 // disk storage
	GroupSecrets                 // data in transit
	GroupRegistries              // registries and their push rules
	GroupNetwork                 // what the MicroVMs reach outside
)

// Group is the group of a node of this kind.
func (k NodeKind) Group() Group {
	switch k {
	case NodeHost, NodeBuilder, NodeMCPHost:
		return GroupHost
	case NodeRegistryProxy, NodeSSHAgent, NodeMCPService:
		return GroupDaemon
	case NodeSandbox:
		return GroupSandbox
	case NodeMCPServer:
		return GroupMCPServers
	case NodeFolder, NodeDisk, NodeHostFile:
		return GroupVolumes
	case NodeSecret:
		return GroupSecrets
	case NodeRegistry, NodePushRules:
		return GroupRegistries
	case NodeUnknown, NodeNetwork, NodeLocalNetwork, NodeInternet:
		return GroupNetwork
	}

	return GroupNetwork
}

// A Node is a part of the environment: a process, a MicroVM, a volume, a
// secret, a registry or a network target.
type Node struct {
	ID    string // unique in the diagram, stable between two starts
	Kind  NodeKind
	Name  string   // what the kind says
	Rules []string // the rules a network node lists, the push rules of a registry
	Mark  Mark     // the change since the last start

	// signature holds what a change of the node is made of but the diagram does
	// not show (the content of a MicroVM).
	signature string
}

// EdgeKind is what an edge of the diagram carries. The zero value is
// EdgeUnknown, which the diagram never holds.
type EdgeKind int

// The edges of the diagram.
const (
	EdgeUnknown     EdgeKind = iota
	EdgeSSH                  // the Host reaches the sandbox through connect
	EdgeAllow                // a MicroVM may reach a target
	EdgeSend                 // a secret is sent only to a target
	EdgeBuild                // the image builder downloads for a MicroVM: Detail is the MCP server, empty for the sandbox
	EdgeMount                // a MicroVM mounts a volume: Detail is the path, ReadOnly the mode
	EdgePlaceholder          // a MicroVM holds the placeholder of a secret
	EdgeProxy                // the registry proxy listens in the sandbox
	EdgeLogin                // the registry proxy logs in a registry: Detail is the user
	EdgePush                 // the registry takes pushes under these rules
	EdgeAgent                // the ssh agent filter reaches the sandbox
	EdgeMCPService           // the sandbox reaches the MCP service
	EdgeServer               // the MCP service reaches a server: Detail is its port, empty for stdio
	EdgeDeny                 // a MicroVM may not reach a target, even when an allowed rule or a profile opens it
)

// Reach is how much of the network an edge opens, from the least to the most.
type Reach int

// The sizes of an opening.
const (
	ReachHost    Reach = iota // names and addresses, or an edge that opens nothing
	ReachRange                // at least one CIDR block of more than one address
	ReachProfile              // a whole network: the profile public or private, or an open build
)

// reachOf is the size of what a rule opens.
func reachOf(rule string) Reach {
	if pfx, err := netip.ParsePrefix(ruleHost(rule)); err == nil && !pfx.IsSingleIP() {
		return ReachRange
	}

	return ReachHost
}

// An Edge is a flow between two nodes.
type Edge struct {
	From, To string // node IDs; From is the Host side, or the user of the other end
	Kind     EdgeKind
	Detail   string   // what the kind says
	ReadOnly bool     // for a mount
	Rules    []string // for a use of a target: the rules it uses, when it does not use all of them
	Both     bool     // the flow goes both ways
	Reach    Reach    // the widest opening of its rules
	Mark     Mark     // the change since the last start
}

// id identifies an edge between two starts.
func (e Edge) id() string {
	return strings.Join([]string{e.From, e.To, strconv.Itoa(int(e.Kind)), e.Detail, strconv.FormatBool(e.ReadOnly), strings.Join(e.Rules, "\x00")}, ">")
}

// A Diagram is the environment as nodes and flows, each with its change since
// the last start.
type Diagram struct {
	Nodes []Node // sorted by ID
	Edges []Edge // sorted by identity
}

// graph is the diagram of one configuration, before the comparison.
type graph struct {
	nodes map[string]Node
	edges map[string]Edge // by Edge.id
	uses  map[string]*use // network openings, merged by domain: see flush
}

// use is what one source opens in one domain: its rules.
type use struct {
	from   string
	kind   EdgeKind
	detail string
	group  string // the domain
	rules  map[string]bool
}

func newGraph() *graph {
	return &graph{map[string]Node{}, map[string]Edge{}, map[string]*use{}}
}

func (g *graph) node(id string, kind NodeKind, name string) {
	g.nodes[id] = Node{ID: id, Kind: kind, Name: name}
}

// withSignature records the hidden content of a node.
func (g *graph) withSignature(id, signature string) {
	n := g.nodes[id]
	n.signature = signature
	g.nodes[id] = n
}

// edge adds an edge. A profile and the rules of the same network can give the
// same edge: it keeps the widest opening.
func (g *graph) edge(e Edge) {
	e.Reach = max(e.Reach, g.edges[e.id()].Reach)
	g.edges[e.id()] = e
}

// localNetwork is the domain of every rule that opens the local network.
const localNetwork = "local network"

// Domain is the node of a rule: the last two labels of the host, so that a
// domain, its subdomains and its ports share one node. An address or a range
// keeps its own node, unless it opens the local network: one node for all of them.
// ponytail: "co.uk" would merge every site of the suffix; a public suffix list if it matters.
func Domain(rule string) string {
	if config.OpensLocalNetwork(rule) { // every opening of the local network shares one node
		return localNetwork
	}

	h := strings.TrimPrefix(ruleHost(rule), "*.")
	if _, err := netip.ParseAddr(strings.SplitN(h, "/", 2)[0]); err == nil {
		return rule
	}

	labels := strings.Split(strings.ToLower(h), ".")
	if len(labels) > 2 {
		labels = labels[len(labels)-2:]
	}

	return strings.Join(labels, ".")
}

// ruleHost is the target of a rule "target[:port][/udp]".
func ruleHost(rule string) string {
	h := strings.TrimSuffix(rule, "/udp")
	if i := strings.LastIndex(h, ":"); i >= 0 {
		h = h[:i]
	}

	return h
}

// use records that from opens rule, with an edge of this kind. flush draws it.
func (g *graph) use(from string, kind EdgeKind, detail, rule string) {
	domain := Domain(rule)

	key := strings.Join([]string{from, strconv.Itoa(int(kind)), detail, domain}, "|")
	if g.uses[key] == nil {
		g.uses[key] = &use{from, kind, detail, domain, map[string]bool{}}
	}

	g.uses[key].rules[rule] = true
}

// collect adds the rules of a use to the rules of its domain, and their hosts to
// hosts. A denied rule draws its domain but is not one of its rules; a send_to
// host shows only when no rule names it.
func collect(all map[string]map[string]bool, hosts map[string]bool, u *use, send bool) {
	if all[u.group] == nil {
		all[u.group] = map[string]bool{}
	}

	if u.kind == EdgeDeny {
		return
	}

	for r := range u.rules {
		if !send {
			all[u.group][r], hosts[ruleHost(r)] = true, true
		} else if !hosts[r] {
			all[u.group][r] = true
		}
	}
}

// flush draws the targets: one node by domain that lists its rules, and one edge by source that
// lists its rules when the source uses only a part of the rules of the node.
func (g *graph) flush() {
	all := map[string]map[string]bool{}
	hosts := map[string]bool{} // the targets of the rules
	add := func(u *use, send bool) { collect(all, hosts, u, send) }

	for _, u := range g.uses {
		if u.kind != EdgeSend {
			add(u, false)
		}
	}

	for _, u := range g.uses {
		if u.kind == EdgeSend {
			add(u, true)
		}
	}

	for domain, rules := range all {
		kind := NodeNetwork
		if domain == localNetwork {
			kind = NodeLocalNetwork
		}

		g.node("net_"+domain, kind, domain)
		n := g.nodes["net_"+domain]
		n.Rules = slices.Sorted(maps.Keys(rules))
		g.nodes[n.ID] = n
	}

	for _, u := range g.uses {
		e := Edge{From: u.from, To: "net_" + u.group, Kind: u.kind, Detail: u.detail}
		if u.kind == EdgeSend || u.kind == EdgeDeny || len(u.rules) != len(all[u.group]) { // a partial use names its rules
			e.Rules = slices.Sorted(maps.Keys(u.rules))
		}

		if u.kind != EdgeDeny { // a denied range opens nothing
			for r := range u.rules {
				e.Reach = max(e.Reach, reachOf(r))
			}
		}

		g.edge(e)
	}
}

// build draws a configuration: the Host, the Daemon with its processes, the
// sandbox, the MCP servers, the volumes, and every network opening with who
// uses it.
func build(s *config.Spec) *graph {
	g := newGraph()
	g.node("ade", NodeHost, "")
	g.node("sb", NodeSandbox, s.Name)
	g.withSignature("sb", s.SandboxHash()) // image, resources, mounts, env, secrets, network
	g.edge(Edge{From: "ade", To: "sb", Kind: EdgeSSH})

	g.outbound("sb", s.Sandbox.Workload)
	g.mounts("sb", s.Sandbox.Mounts)
	g.secrets("sb", s.Sandbox.Secrets)
	g.registryProxy(s)

	if s.Sandbox.SSHAgent != nil {
		g.node("agent", NodeSSHAgent, "")
		g.edge(Edge{From: "agent", To: "sb", Kind: EdgeAgent, Both: true})
	}

	g.mcpServers(s)
	g.builder(s)
	g.flush()

	return g
}

// outbound records what w may reach (the allowed rules and the profiles) and
// what it may not (the denied rules).
func (g *graph) outbound(who string, w config.Workload) {
	for _, r := range w.AllowOutbound {
		g.use(who, EdgeAllow, "", r)
	}

	for _, r := range w.DenyOutbound {
		g.use(who, EdgeDeny, "", r)
	}

	for _, p := range w.Profiles {
		if p == "private" {
			g.node("net_"+localNetwork, NodeLocalNetwork, localNetwork)
			g.edge(Edge{From: who, To: "net_" + localNetwork, Kind: EdgeAllow, Reach: ReachProfile})

			continue
		}

		g.node("net_*public", NodeInternet, "")
		g.edge(Edge{From: who, To: "net_*public", Kind: EdgeAllow, Reach: ReachProfile})
	}
}

// mounts draws the volumes that who mounts.
func (g *graph) mounts(who string, mounts map[string]config.Volume) {
	for path, v := range mounts {
		id, kind, name := "vol_"+v.Name, NodeFolder, v.Name
		switch v.Kind {
		case "file":
			id, kind, name = "file_"+path, NodeHostFile, v.Path
		case "disk":
			kind = NodeDisk
		}

		g.node(id, kind, name)
		g.withSignature(id, volumeSignature(v))
		g.edge(Edge{From: who, To: id, Kind: EdgeMount, Detail: path, ReadOnly: v.Mode == "ro"})
	}
}

// secrets draws the secrets that who holds, and where each one may go.
func (g *graph) secrets(who string, secrets map[string]config.Secret) {
	for name, secret := range secrets {
		id := who + "_secret_" + name
		g.node(id, NodeSecret, name)
		g.withSignature(id, fmt.Sprintf("%+v", secret.From))
		g.edge(Edge{From: who, To: id, Kind: EdgePlaceholder})

		for _, to := range secret.SendTo {
			g.use(id, EdgeSend, "", to)
		}
	}
}

// registryProxy draws the registry proxy and its registries, when the
// configuration has a registry or a container engine to serve.
func (g *graph) registryProxy(s *config.Spec) {
	if len(s.Toolset.Registries) == 0 && s.Sandbox.ContainerEngine == "" {
		return
	}

	g.node("regproxy", NodeRegistryProxy, "")
	g.edge(Edge{From: "regproxy", To: "sb", Kind: EdgeProxy, Both: true})

	for host, r := range s.Toolset.Registries {
		g.node("reg_"+host, NodeRegistry, host)
		g.edge(Edge{From: "regproxy", To: "reg_" + host, Kind: EdgeLogin, Detail: r.Username})

		if len(r.Push) > 0 { // the push rules, next to it
			g.node("push_"+host, NodePushRules, "")
			n := g.nodes["push_"+host]
			n.Rules = r.Push
			g.nodes[n.ID] = n
			g.edge(Edge{From: "reg_" + host, To: "push_" + host, Kind: EdgePush})
		}
	}
}

// mcpNode is the ID of the node of the MCP service.
const mcpNode = "mcpsvc"

// mcpServers draws the MCP service and each server: its MicroVM, or its
// process on the Host.
func (g *graph) mcpServers(s *config.Spec) {
	if len(s.Toolset.MCP.Servers) == 0 {
		return
	}

	g.node(mcpNode, NodeMCPService, "")
	g.edge(Edge{From: mcpNode, To: "sb", Kind: EdgeMCPService, Both: true})

	for name, srv := range s.Toolset.MCP.Servers {
		id := "mcp_" + name

		detail := ""
		if srv.Port != 0 {
			detail = strconv.Itoa(srv.Port)
		}

		g.edge(Edge{From: mcpNode, To: id, Kind: EdgeServer, Detail: detail, Both: true})

		if srv.Host() { // no rule, no mount: the Host filters nothing
			g.node(id, NodeMCPHost, name)
			g.withSignature(id, srv.Signature())

			continue
		}

		g.node(id, NodeMCPServer, name)
		g.withSignature(id, srv.Signature()+strings.Join(s.AllowMCP(name), " ")+"|"+strings.Join(srv.DenyOutbound, " ")+"|"+strings.Join(srv.Profiles, " ")) // all that defines the server
		g.outbound(id, srv.Workload)
		g.mounts(id, srv.Mounts)
		g.secrets(id, srv.Secrets)
	}
}

// builder draws the image builder, with what each build may download.
func (g *graph) builder(s *config.Spec) {
	for m := range s.Machines() {
		imageBuild := m.Image.Build
		if imageBuild == nil {
			continue
		}

		g.node("builder", NodeBuilder, "")

		if len(imageBuild.AllowOutbound) == 0 {
			g.node("net_*public", NodeInternet, "")
			g.edge(Edge{From: "builder", To: "net_*public", Kind: EdgeBuild, Detail: m.Name, Reach: ReachProfile})
		}

		for _, r := range imageBuild.AllowOutbound {
			g.use("builder", EdgeBuild, m.Name, r)
		}
	}
}

// NewDiagram draws s with the change of each node and edge since old (the
// configuration of the last start; nil: none, so everything is new). stale: the
// images that changed since their build ("sandbox", "mcp-<server>"): an image
// can change with no change of the file, and its node changes with it.
func NewDiagram(s, old *config.Spec, stale map[string]bool) Diagram {
	cur := build(s)

	prev := newGraph()
	if old != nil {
		prev = build(old)
	}

	staleNode := map[string]bool{"sb": stale[config.SandboxImage]}
	for name := range s.Toolset.MCP.Servers {
		staleNode["mcp_"+name] = stale[config.MCPImageName(name)]
	}

	nodes := map[string]Node{} // the nodes of both, the current one first
	maps.Copy(nodes, prev.nodes)
	maps.Copy(nodes, cur.nodes)

	var d Diagram

	for _, id := range slices.Sorted(maps.Keys(nodes)) {
		n := nodes[id]
		now, inNew := cur.nodes[id]

		before, inOld := prev.nodes[id]
		switch {
		case !inOld:
			n.Mark = Added
		case !inNew:
			n.Mark = Removed
		case !sameShown(now, before) || now.signature != before.signature || staleNode[id]:
			n.Mark = Changed
		}

		d.Nodes = append(d.Nodes, n)
	}

	edges := map[string]Edge{}
	maps.Copy(edges, prev.edges)
	maps.Copy(edges, cur.edges)

	for _, id := range slices.Sorted(maps.Keys(edges)) {
		e := edges[id]
		_, inNew := cur.edges[id]

		_, inOld := prev.edges[id]
		switch {
		case !inNew:
			e.Mark = Removed
		case !inOld:
			e.Mark = Added
		}

		d.Edges = append(d.Edges, e)
	}

	return d
}

// sameShown reports whether two nodes look the same on the diagram.
func sameShown(a, b Node) bool {
	return a.Kind == b.Kind && a.Name == b.Name && slices.Equal(a.Rules, b.Rules)
}

// volumeSignature is what a volume is made of, for the comparison of two starts.
func volumeSignature(v config.Volume) string {
	if v.Kind == "disk" {
		return "disk " + v.Size
	}

	return v.Kind
}
