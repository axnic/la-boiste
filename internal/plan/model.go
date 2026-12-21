// Package plan prints what `start` will do. It never prints a secret value: a
// value is shown as its name and its source only, and a literal as "literal".
package plan

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/lock"
	"la-boiste/internal/netrule"
)

// attrShape is how the text plan writes an attribute.
type attrShape int

const (
	shScalar attrShape = iota // one value on one line
	shList                    // key: the element
	shMap                     // key: the entry
	shBlock                   // an attribute that holds attributes: sub, with the shape sshape
	shNested                  // a map whose entries have sub-attributes
)

// An entry of the plan: one value of one attribute of a resource (the sandbox, an
// MCP server, a volume, a registry, a known host). The plan is a list of them,
// compared with the list of the last start.
type entry struct {
	kind   string    // the section of the plan, for the change IDs: images, volumes, network, values, hostkeys
	rtype  string    // the resource: sandbox, mcp, volume, registry, known_host
	rname  string    // its name ("" for the sandbox)
	attr   string    // its attribute
	shape  attrShape // see attrShape
	key    string
	mode   string // a mount: readonly or writable
	sub    string // the sub-attribute of a nested entry
	val    string
	tag    string     // a remark on the value: it opens the local network
	cmd    string     // the command that gives val, if any: its approval is a remark
	note   string     // why an image is built
	mark   string     // "+" new, "~" changed, "-" gone, "" the same
	was    string     // the value of the last start, for "~"
	sshape attrShape  // for a block: the shape of its sub-attribute (scalar, list, map)
	ih     *ImageHash // the hash entry of an image
}

// ImageHash is what the plan knows of the hash of an image: the hash of its
// inputs now, the hash it was built with (empty: not built), and unknown when a
// command gives one of its inputs (a plan never runs a command).
type ImageHash struct {
	Now, Built string
	Unknown    bool
}

func short(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

func (e entry) id() string {
	return strings.Join([]string{e.kind, e.rtype, e.rname, e.attr, e.key, e.sub}, "\x00")
}

func (e entry) resource() string { return e.rtype + "\x00" + e.rname }

// sections lists the entries of s. hashes: the hash of each built image
// ("sandbox", "mcp-<server>"), nil when it is not known.
func sections(s *config.Spec, lk *lock.Lock, approved map[string]bool, hashes map[string]ImageHash, dir string) []entry {
	servers := slices.Sorted(maps.Keys(s.Toolset.MCP.Servers))
	type vm struct{ rtype, rname string }
	who := []vm{{"sandbox", ""}} // the MicroVMs, with what each one has
	for _, n := range servers {
		who = append(who, vm{"mcp", n})
	}
	workload := func(w vm) config.Workload {
		if w.rtype == "sandbox" {
			return s.Sandbox.Workload
		}
		return s.Toolset.MCP.Servers[w.rname].Workload
	}
	var out []entry
	add := func(kind string, w vm, attr string, shape attrShape, key, sub, val string) *entry {
		out = append(out, entry{kind: kind, rtype: w.rtype, rname: w.rname, attr: attr, shape: shape, key: key, sub: sub, val: val})
		return &out[len(out)-1]
	}
	// from adds an entry whose value comes from a source on the Host.
	from := func(kind string, w vm, attr string, shape attrShape, key, sub string, src config.Source) {
		add(kind, w, attr, shape, key, sub, source(src)).cmd = src.Command
	}

	img := func(w vm, name string, i config.Image) {
		blk := func(sub string, shape attrShape, key, val string) *entry {
			e := add("images", w, "image", shBlock, key, sub, val)
			e.sshape = shape
			return e
		}
		q := func(v string) string { return fmt.Sprintf("%q", v) }
		switch {
		case i.Ref != "": // an existing image is used as it is
			add("images", w, "image", shScalar, "", "", q(i.Ref))
			return
		case i.Dockerfile != nil:
			d := i.Dockerfile
			blk("source", shScalar, "", q("dockerfile"))
			if d.Path != "" {
				blk("dockerfile", shScalar, "", q(relPath(dir, d.Path)))
			} else {
				blk("dockerfile", shScalar, "", q("inline"))
			}
			if d.Context != "" && d.Context != filepath.Dir(d.Path) {
				blk("context", shScalar, "", q(relPath(dir, d.Context)))
			}
			if d.Target != "" {
				blk("target", shScalar, "", q(d.Target))
			}
			for _, k := range slices.Sorted(maps.Keys(d.Args)) {
				blk("args", shMap, k, q(d.Args[k]))
			}
		case i.Mise != nil:
			m := i.Mise
			blk("source", shScalar, "", q("managed"))
			for _, h := range m.Harness {
				blk("harness", shList, h, "")
			}
			if m.Shell != "" {
				blk("shell", shScalar, "", q(m.Shell))
			}
			if ce := m.ContainerEngine; ce != nil {
				switch {
				case ce.Docker != nil:
					blk("container_engine", shScalar, "", q("docker"))
				case ce.Podman != nil && ce.Podman.Rootless:
					blk("container_engine", shScalar, "", q("podman (rootless)"))
				case ce.Podman != nil:
					blk("container_engine", shScalar, "", q("podman"))
				}
			}
			for _, k := range slices.Sorted(maps.Keys(m.Tools)) {
				blk("tools", shMap, k, q(m.Tools[k]))
			}
			for _, p := range m.Packages {
				blk("packages", shList, p, "")
			}
			for _, k := range slices.Sorted(maps.Keys(m.Aliases)) {
				blk("aliases", shMap, k, q(m.Aliases[k]))
			}
			if d := m.Dotfiles; d != nil {
				t := d.Repository
				if d.Ref != "" {
					t += "@" + d.Ref
				}
				blk("dotfiles", shScalar, "", q(t))
			}
			for _, k := range slices.Sorted(maps.Keys(m.KnownHosts)) {
				v := "key given in the file"
				if m.KnownHosts[k] == "auto" {
					v = "auto"
				}
				blk("known_hosts", shMap, k, q(v))
			}
			if g := m.Git; g != nil {
				blk("git_name", shScalar, "", q(g.Name))
				blk("git_email", shScalar, "", q(g.Email))
				if g.Sign != nil {
					if g.Sign.From != nil {
						blk("git_sign", shScalar, "", source(*g.Sign.From)).cmd = g.Sign.From.Command
					} else {
						blk("git_sign", shScalar, "", "literal")
					}
				}
			}
		}
		if h, ok := hashes[name]; ok {
			e := blk("hash", shScalar, "", q(short(h.Now)))
			if h.Unknown {
				e.val = "(known after start)"
			}
			e.ih = &h
		}
	}
	img(who[0], "sandbox", s.Sandbox.Image)
	for _, n := range servers {
		img(vm{"mcp", n}, "mcp-"+n, s.Toolset.MCP.Servers[n].Image)
	}

	for _, n := range slices.Sorted(maps.Keys(s.Volumes)) {
		v := s.Volumes[n]
		add("volumes", vm{"volume", n}, "kind", shScalar, "", "", fmt.Sprintf("%q", v.Kind))
		if v.Kind == "disk" {
			add("volumes", vm{"volume", n}, "size", shScalar, "", "", fmt.Sprintf("%q", v.Size))
		}
	}
	for _, w := range who {
		m := workload(w).Mounts
		for _, p := range slices.Sorted(maps.Keys(m)) {
			v := m[p]
			mode := "writable"
			if v.Mode == "ro" {
				mode = "readonly"
			}
			src := "volume." + v.Name
			if v.Kind == "file" {
				src = "host file " + v.Path
			}
			add("volumes", w, "mounts", shMap, p, "", src).mode = mode
		}
	}

	// Network: the rules of the MicroVM, as the daemon applies them (the common
	// lists are merged in); the build has its own list.
	open := func(w vm, attr string, rs []string) {
		for _, r := range rs {
			e := add("network", w, attr, shList, r, "", "")
			if netrule.Local(r) {
				e.tag = "opens the local network"
			}
		}
	}
	for _, w := range who {
		if w.rtype == "sandbox" {
			open(w, "allow_outbound", s.Allow())
		} else {
			open(w, "allow_outbound", s.AllowMCP(w.rname))
		}
	}
	build := func(w vm, i config.Image) {
		switch {
		case i.Build == nil:
		case len(i.Build.AllowOutbound) == 0:
			add("network", w, "build_allow_outbound", shScalar, "", "", "the whole public Internet (no list)")
		default:
			open(w, "build_allow_outbound", i.Build.AllowOutbound)
		}
	}
	build(who[0], s.Sandbox.Image)
	for _, n := range servers {
		build(vm{"mcp", n}, s.Toolset.MCP.Servers[n].Image)
	}

	for _, w := range who {
		wl := workload(w)
		for _, n := range slices.Sorted(maps.Keys(wl.Env)) {
			if v := wl.Env[n]; v.From != nil {
				from("values", w, "env", shMap, n, "", *v.From)
			} else {
				add("values", w, "env", shMap, n, "", "literal")
			}
		}
		for _, n := range slices.Sorted(maps.Keys(wl.Secrets)) {
			sec := wl.Secrets[n]
			from("values", w, "secrets", shNested, n, "from", sec.From)
			add("values", w, "secrets", shNested, n, "send_to", fmt.Sprintf("[%s]", strings.Join(quoted(sec.SendTo), ", ")))
		}
	}
	for _, h := range slices.Sorted(maps.Keys(s.Toolset.Registries)) {
		r := s.Toolset.Registries[h]
		w := vm{"registry", h}
		add("values", w, "username", shScalar, "", "", fmt.Sprintf("%q", r.Username))
		from("values", w, "password_from", shScalar, "", "", r.Password.From)
	}
	buildSecrets := func(w vm, i config.Image) {
		if i.Build != nil {
			for _, n := range slices.Sorted(maps.Keys(i.Build.Secrets)) {
				from("values", w, "build_secrets", shMap, n, "", i.Build.Secrets[n].From)
			}
		}
	}
	buildSecrets(who[0], s.Sandbox.Image)
	for _, n := range servers {
		buildSecrets(vm{"mcp", n}, s.Toolset.MCP.Servers[n].Image)
	}

	kh := s.KnownHosts()
	for _, d := range slices.Sorted(maps.Keys(kh)) {
		w := vm{"known_host", d}
		switch ks := lk.KnownHosts[d]; {
		case kh[d] != "auto":
			add("hostkeys", w, "key", shScalar, "", "", "given in the file")
		case len(ks) == 0:
			add("hostkeys", w, "key", shScalar, "", "", "(known after start)").note = "la-boiste start or la-boiste lock resolves it"
		default:
			for _, k := range ks {
				add("hostkeys", w, "key", shList, k.Type+" "+k.Fingerprint, "", "")
			}
		}
	}
	return out
}

func relPath(dir, p string) string {
	if r, err := filepath.Rel(dir, p); dir != "" && err == nil && !strings.HasPrefix(r, "..") {
		return r
	}
	return p
}

func quoted(l []string) []string {
	out := make([]string, len(l))
	for i, v := range l {
		out[i] = fmt.Sprintf("%q", v)
	}
	return out
}

// diff marks the entries of s against old (the configuration of the last start;
// nil: none, so all are new). It adds the entries that are gone, marked "-".
func diff(s, old *config.Spec, lk *lock.Lock, approved map[string]bool, hashes map[string]ImageHash, dir string) []entry {
	prev := map[string]entry{}
	if old != nil {
		for _, e := range sections(old, lk, approved, nil, dir) {
			prev[e.id()] = e
		}
	}
	seen := map[string]bool{}
	var out []entry
	for _, e := range sections(s, lk, approved, hashes, dir) {
		seen[e.id()] = true
		p, had := prev[e.id()]
		if h := e.ih; h != nil { // an image is built when it is not, or its hash changed
			switch {
			case old == nil && h.Built != "" && (h.Unknown || h.Built == h.Now): // a first start with an image already built
				e.mark, e.note = "+", "already built"
			case old == nil && h.Built != "" && h.Built != h.Now:
				e.mark, e.note = "+", "to build: its inputs changed since the last build"
			case h.Built == "":
				e.mark, e.note = "+", "to build"
			case !h.Unknown && h.Built != h.Now:
				e.mark, e.was, e.note = "~", fmt.Sprintf("%q", short(h.Built)), "start rebuilds it"
			case h.Unknown:
				e.val = fmt.Sprintf("%q", short(h.Built))
			}
			out = append(out, e)
			continue
		}
		switch {
		case !had:
			e.mark = "+"
		case p.val != e.val:
			e.mark, e.was = "~", p.val
		case p.mode != e.mode:
			e.mark, e.note = "~", e.mode+" (was "+p.mode+")"
		}
		out = append(out, e)
	}
	var gone []string
	for id := range prev {
		if !seen[id] {
			gone = append(gone, id)
		}
	}
	sort.Strings(gone)
	for _, id := range gone {
		p := prev[id]
		p.mark = "-"
		out = append(out, p)
	}
	return out
}

// A Change is what the user must validate in one section of the plan: its new,
// changed and gone entries, as lines. A stale image is not one: it is a build.
type Change struct {
	Key, Title string
	Lines      []string
}

// Changes lists the changes of the plan since the last start (old; nil: none, so
// everything is new). Commands and host keys are validated apart.
func Changes(s, old *config.Spec, lk *lock.Lock, approved map[string]bool) []Change {
	by := map[string]*Change{}
	var order []string
	for _, e := range diff(s, old, lk, approved, nil, "") {
		if e.mark == "" || e.kind == "hostkeys" {
			continue
		}
		if by[e.kind] == nil {
			by[e.kind] = &Change{Key: e.kind, Title: e.kind}
			order = append(order, e.kind)
		}
		text := strings.TrimSpace(strings.Join([]string{e.rtype, e.rname, e.attr, e.key, e.sub}, " "))
		if e.mode != "" {
			text += " (" + e.mode + ")"
		}
		if e.mark == "~" {
			text += ": " + e.was + " -> " + e.val
		} else if e.val != "" {
			text += " " + e.val
		}
		by[e.kind].Lines = append(by[e.kind].Lines, e.mark+" "+text)
	}
	sort.Strings(order)
	var out []Change
	for _, k := range order {
		sort.Strings(by[k].Lines)
		out = append(out, *by[k])
	}
	return out
}

func source(s config.Source) string {
	switch {
	case s.Env != "":
		return "env " + fmt.Sprintf("%q", s.Env)
	case s.File != "":
		return "file " + fmt.Sprintf("%q", s.File)
	}
	return "command " + fmt.Sprintf("%q", s.Command) // its approval is a remark on the line
}
