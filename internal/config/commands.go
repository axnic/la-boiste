package config

import (
	"iter"
	"maps"
	"slices"
	"strconv"
)

// The fields of the configuration that name a Source.
const (
	FieldEnv          = "env"
	FieldSecrets      = "secrets"
	FieldBuildSecrets = "build secrets"
	FieldSSHAgent     = "ssh agent"
	FieldFiles        = "files"
	FieldPassword     = "password"
)

// HostSource is a Source and the place of the configuration that names it.
type HostSource struct {
	Owner string // "sandbox", "mcp <server>" or "registries"
	Field string // a Field constant
	Key   string // the variable, the secret, the registry host or "path#name" of a file value; "" for FieldSSHAgent
	From  Source
}

// String is the place, as `sandbox env "X"`.
func (h HostSource) String() string {
	switch h.Field {
	case FieldSSHAgent:
		return h.Owner + " " + h.Field
	case FieldPassword:
		return h.Owner + " " + strconv.Quote(h.Key) + " " + h.Field
	}

	return h.Owner + " " + h.Field + " " + strconv.Quote(h.Key)
}

// Sources yields the sources of each machine (env, secrets, build secrets), the
// ones of the sandbox (SSH agent key, values of files), then the registry
// passwords. Keys are in name order.
func (s *Spec) Sources() iter.Seq[HostSource] {
	return func(yield func(HostSource) bool) {
		for m := range s.Machines() {
			if !m.Workload.sources(m.Label(), yield) || !m.Image.sources(m.Label(), yield) {
				return
			}

			if m.Name == "" && !s.Sandbox.sources(m.Label(), yield) {
				return
			}
		}

		for _, n := range s.HostServers() { // not a Machine: only env
			if !s.Toolset.MCP.Servers[n].sources("mcp "+n, yield) {
				return
			}
		}

		for _, host := range slices.Sorted(maps.Keys(s.Toolset.Registries)) {
			h := HostSource{Owner: "registries", Field: FieldPassword, Key: host, From: s.Toolset.Registries[host].Password.From}
			if !yield(h) {
				return
			}
		}
	}
}

// sources yields the env and the secrets that come from the Host. It returns
// false when yield stops.
func (w Workload) sources(owner string, yield func(HostSource) bool) bool {
	for _, k := range slices.Sorted(maps.Keys(w.Env)) {
		f := w.Env[k].From
		if f != nil && !yield(HostSource{Owner: owner, Field: FieldEnv, Key: k, From: *f}) {
			return false
		}
	}

	for _, k := range slices.Sorted(maps.Keys(w.Secrets)) {
		if !yield(HostSource{Owner: owner, Field: FieldSecrets, Key: k, From: w.Secrets[k].From}) {
			return false
		}
	}

	return true
}

// sources yields the build secrets. It returns false when yield stops.
func (i Image) sources(owner string, yield func(HostSource) bool) bool {
	if i.Build != nil {
		for _, k := range slices.Sorted(maps.Keys(i.Build.Secrets)) {
			if !yield(HostSource{Owner: owner, Field: FieldBuildSecrets, Key: k, From: i.Build.Secrets[k].From}) {
				return false
			}
		}
	}

	return true
}

// sources yields the SSH agent key and the values of the files that come from
// the Host. It returns false when yield stops.
func (s Sandbox) sources(owner string, yield func(HostSource) bool) bool {
	if a := s.SSHAgent; a != nil && a.Key.From != nil {
		if !yield(HostSource{Owner: owner, Field: FieldSSHAgent, From: *a.Key.From}) {
			return false
		}
	}

	for _, p := range slices.Sorted(maps.Keys(s.Files)) {
		f := s.Files[p]
		for _, n := range slices.Sorted(maps.Keys(f.Values)) {
			if v := f.Values[n]; v.From != nil && !yield(HostSource{Owner: owner, Field: FieldFiles, Key: p + "#" + n, From: *v.From}) {
				return false
			}
		}
	}

	return true
}

// HostServers lists the MCP servers that run on the Host, sorted.
func (s *Spec) HostServers() []string {
	var out []string

	for _, n := range slices.Sorted(maps.Keys(s.Toolset.MCP.Servers)) {
		if s.Toolset.MCP.Servers[n].Host() {
			out = append(out, n)
		}
	}

	return out
}

// Commands lists the distinct command strings of the configuration that run
// on the Host, sorted: the "command" sources and the Host MCP servers.
func (s *Spec) Commands() []string {
	set := map[string]bool{}

	for _, n := range s.HostServers() {
		set[s.Toolset.MCP.Servers[n].Command] = true
	}

	for h := range s.Sources() {
		if h.From.Command != "" {
			set[h.From.Command] = true
		}
	}

	return slices.Sorted(maps.Keys(set))
}

// Machine is the sandbox or one MCP server, as the code that walks all of
// them sees it.
type Machine struct {
	Name     string // "" for the sandbox
	Workload Workload
	Image    Image
	Allow    []string // the effective outbound rules
}

// Label names the machine in a path of the configuration: "sandbox" or
// "mcp <server>".
func (m Machine) Label() string {
	if m.Name == "" {
		return "sandbox"
	}

	return "mcp " + m.Name
}

// SandboxImage is the name of the sandbox image.
const SandboxImage = "sandbox"

// MCPImageName is the name of the image of an MCP server.
func MCPImageName(server string) string {
	return "mcp-" + server
}

// ImageName is the name of the image of the machine: SandboxImage or
// MCPImageName.
func (m Machine) ImageName() string {
	if m.Name == "" {
		return SandboxImage
	}

	return MCPImageName(m.Name)
}

// Machines yields the sandbox, then each MCP server with a MicroVM, in name
// order.
func (s *Spec) Machines() iter.Seq[Machine] {
	return func(yield func(Machine) bool) {
		if !yield(Machine{"", s.Sandbox.Workload, s.Sandbox.Image, s.Allow()}) {
			return
		}

		for _, n := range slices.Sorted(maps.Keys(s.Toolset.MCP.Servers)) {
			m := s.Toolset.MCP.Servers[n]
			if m.Host() {
				continue
			}

			if !yield(Machine{n, m.Workload, m.Image, s.AllowMCP(n)}) {
				return
			}
		}
	}
}

// KnownHosts is the knownHosts map of the sandbox (domain -> "auto" or a key).
func (s *Spec) KnownHosts() map[string]string { return s.Sandbox.KnownHosts }

// AllowMCP is the effective outbound list of an MCP server: root, MCP-wide
// and the server's own rules.
func (s *Spec) AllowMCP(name string) []string {
	out := append([]string{}, s.AllowOutbound...)
	out = append(out, s.Toolset.MCP.AllowOutbound...)

	return append(out, s.Toolset.MCP.Servers[name].AllowOutbound...)
}
