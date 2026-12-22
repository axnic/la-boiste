package config

import (
	"iter"
	"maps"
	"slices"
)

// Commands lists the distinct command strings of the configuration, sorted.
func (s *Spec) Commands() []string {
	set := map[string]bool{}
	src := func(f Source) {
		if f.Command != "" {
			set[f.Command] = true
		}
	}
	val := func(v *Value) {
		if v != nil && v.From != nil {
			src(*v.From)
		}
	}
	work := func(w Workload) {
		for _, v := range w.Env {
			val(&v)
		}

		for _, sec := range w.Secrets {
			src(sec.From)
		}
	}
	build := func(i Image) {
		if i.Build != nil {
			for _, sec := range i.Build.Secrets {
				src(sec.From)
			}
		}

		if i.Mise != nil && i.Mise.Git != nil {
			val(i.Mise.Git.Sign)
		}
	}

	for m := range s.Machines() {
		work(m.Workload)
		build(m.Image)
	}

	for _, r := range s.Toolset.Registries {
		src(r.Password.From)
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

// Machines yields the sandbox, then each MCP server in name order.
func (s *Spec) Machines() iter.Seq[Machine] {
	return func(yield func(Machine) bool) {
		if !yield(Machine{"", s.Sandbox.Workload, s.Sandbox.Image, s.Allow()}) {
			return
		}

		for _, n := range slices.Sorted(maps.Keys(s.Toolset.MCP.Servers)) {
			m := s.Toolset.MCP.Servers[n]
			if !yield(Machine{n, m.Workload, m.Image, s.AllowMCP(n)}) {
				return
			}
		}
	}
}

// KnownHosts is the knownHosts map of the sandbox image (domain -> "auto" or a key).
func (s *Spec) KnownHosts() map[string]string {
	if m := s.Sandbox.Image.Mise; m != nil {
		return m.KnownHosts
	}

	return nil
}

// AllowMCP is the effective outbound list of an MCP server: root, MCP-wide
// and the server's own rules.
func (s *Spec) AllowMCP(name string) []string {
	out := append([]string{}, s.AllowOutbound...)
	out = append(out, s.Toolset.MCP.AllowOutbound...)

	return append(out, s.Toolset.MCP.Servers[name].AllowOutbound...)
}
