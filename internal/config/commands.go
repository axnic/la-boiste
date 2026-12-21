package config

import "sort"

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
	work(s.Sandbox.Workload)
	build(s.Sandbox.Image)
	for _, r := range s.Toolset.Registries {
		src(r.Password.From)
	}
	for _, m := range s.Toolset.MCP.Servers {
		work(m.Workload)
		build(m.Image)
	}
	out := make([]string, 0, len(set))
	for c := range set {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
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
