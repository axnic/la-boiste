// Package plan prints what `start` will do. It never prints a secret value: a
// value is shown as its name and its source only, and a literal as "literal".
package plan

import (
	"fmt"
	"io"
	"maps"
	"net/netip"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/lock"
)

// An entry of the plan: one value of one attribute of a resource (the sandbox, an
// MCP server, a volume, a registry, a known host). The plan is a list of them,
// compared with the list of the last start.
type entry struct {
	kind   string // the section of the plan, for the change IDs: images, volumes, network, values, hostkeys
	rtype  string // the resource: sandbox, mcp, volume, registry, known_host
	rname  string // its name ("" for the sandbox)
	attr   string // its attribute
	shape  string // scalar, list (key: the element), map (key: the entry), nested (a map whose entries have sub-attributes)
	key    string
	mode   string // a mount: readonly or writable
	sub    string // the sub-attribute of a nested entry
	val    string
	tag    string     // a remark on the value: it opens the local network
	cmd    string     // the command that gives val, if any: its approval is a remark
	note   string     // why an image is built
	mark   string     // "+" new, "~" changed, "-" gone, "" the same
	was    string     // the value of the last start, for "~"
	sshape string     // for a block: the shape of its sub-attribute (scalar, list, map)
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
	add := func(kind string, w vm, attr, shape, key, sub, val string) *entry {
		out = append(out, entry{kind: kind, rtype: w.rtype, rname: w.rname, attr: attr, shape: shape, key: key, sub: sub, val: val})
		return &out[len(out)-1]
	}
	// from adds an entry whose value comes from a source on the Host.
	from := func(kind string, w vm, attr, shape, key, sub string, src config.Source) {
		add(kind, w, attr, shape, key, sub, source(src)).cmd = src.Command
	}

	img := func(w vm, name string, i config.Image) {
		blk := func(sub, shape, key, val string) *entry {
			e := add("images", w, "image", "block", key, sub, val)
			e.sshape = shape
			return e
		}
		q := func(v string) string { return fmt.Sprintf("%q", v) }
		switch {
		case i.Ref != "": // an existing image is used as it is
			add("images", w, "image", "scalar", "", "", q(i.Ref))
			return
		case i.Dockerfile != nil:
			d := i.Dockerfile
			blk("source", "scalar", "", q("dockerfile"))
			if d.Path != "" {
				blk("dockerfile", "scalar", "", q(relPath(dir, d.Path)))
			} else {
				blk("dockerfile", "scalar", "", q("inline"))
			}
			if d.Context != "" && d.Context != filepath.Dir(d.Path) {
				blk("context", "scalar", "", q(relPath(dir, d.Context)))
			}
			if d.Target != "" {
				blk("target", "scalar", "", q(d.Target))
			}
			for _, k := range slices.Sorted(maps.Keys(d.Args)) {
				blk("args", "map", k, q(d.Args[k]))
			}
		case i.Mise != nil:
			m := i.Mise
			blk("source", "scalar", "", q("managed"))
			for _, h := range m.Harness {
				blk("harness", "list", h, "")
			}
			if m.Shell != "" {
				blk("shell", "scalar", "", q(m.Shell))
			}
			if ce := m.ContainerEngine; ce != nil {
				switch {
				case ce.Docker != nil:
					blk("container_engine", "scalar", "", q("docker"))
				case ce.Podman != nil && ce.Podman.Rootless:
					blk("container_engine", "scalar", "", q("podman (rootless)"))
				case ce.Podman != nil:
					blk("container_engine", "scalar", "", q("podman"))
				}
			}
			for _, k := range slices.Sorted(maps.Keys(m.Tools)) {
				blk("tools", "map", k, q(m.Tools[k]))
			}
			for _, p := range m.Packages {
				blk("packages", "list", p, "")
			}
			for _, k := range slices.Sorted(maps.Keys(m.Aliases)) {
				blk("aliases", "map", k, q(m.Aliases[k]))
			}
			if d := m.Dotfiles; d != nil {
				t := d.Repository
				if d.Ref != "" {
					t += "@" + d.Ref
				}
				blk("dotfiles", "scalar", "", q(t))
			}
			for _, k := range slices.Sorted(maps.Keys(m.KnownHosts)) {
				v := "key given in the file"
				if m.KnownHosts[k] == "auto" {
					v = "auto"
				}
				blk("known_hosts", "map", k, q(v))
			}
			if g := m.Git; g != nil {
				blk("git_name", "scalar", "", q(g.Name))
				blk("git_email", "scalar", "", q(g.Email))
				if g.Sign != nil {
					if g.Sign.From != nil {
						blk("git_sign", "scalar", "", source(*g.Sign.From)).cmd = g.Sign.From.Command
					} else {
						blk("git_sign", "scalar", "", "literal")
					}
				}
			}
		}
		if h, ok := hashes[name]; ok {
			e := blk("hash", "scalar", "", q(short(h.Now)))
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
		add("volumes", vm{"volume", n}, "kind", "scalar", "", "", fmt.Sprintf("%q", v.Kind))
		if v.Kind == "disk" {
			add("volumes", vm{"volume", n}, "size", "scalar", "", "", fmt.Sprintf("%q", v.Size))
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
			add("volumes", w, "mounts", "map", p, "", src).mode = mode
		}
	}

	// Network: the rules of the MicroVM, as the daemon applies them (the common
	// lists are merged in); the build has its own list.
	open := func(w vm, attr string, rs []string) {
		for _, r := range rs {
			e := add("network", w, attr, "list", r, "", "")
			if Local(r) {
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
			add("network", w, "build_allow_outbound", "scalar", "", "", "the whole public Internet (no list)")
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
				from("values", w, "env", "map", n, "", *v.From)
			} else {
				add("values", w, "env", "map", n, "", "literal")
			}
		}
		for _, n := range slices.Sorted(maps.Keys(wl.Secrets)) {
			sec := wl.Secrets[n]
			from("values", w, "secrets", "nested", n, "from", sec.From)
			add("values", w, "secrets", "nested", n, "send_to", fmt.Sprintf("[%s]", strings.Join(quoted(sec.SendTo), ", ")))
		}
	}
	for _, h := range slices.Sorted(maps.Keys(s.Toolset.Registries)) {
		r := s.Toolset.Registries[h]
		w := vm{"registry", h}
		add("values", w, "username", "scalar", "", "", fmt.Sprintf("%q", r.Username))
		from("values", w, "password_from", "scalar", "", "", r.Password.From)
	}
	buildSecrets := func(w vm, i config.Image) {
		if i.Build != nil {
			for _, n := range slices.Sorted(maps.Keys(i.Build.Secrets)) {
				from("values", w, "build_secrets", "map", n, "", i.Build.Secrets[n].From)
			}
		}
	}
	buildSecrets(who[0], s.Sandbox.Image)
	for _, n := range servers {
		buildSecrets(vm{"mcp", n}, s.Toolset.MCP.Servers[n].Image)
	}

	kh := KnownHosts(s)
	for _, d := range slices.Sorted(maps.Keys(kh)) {
		w := vm{"known_host", d}
		switch ks := lk.KnownHosts[d]; {
		case kh[d] != "auto":
			add("hostkeys", w, "key", "scalar", "", "", "given in the file")
		case len(ks) == 0:
			add("hostkeys", w, "key", "scalar", "", "", "(known after start)").note = "la-boiste start or la-boiste lock resolves it"
		default:
			for _, k := range ks {
				add("hostkeys", w, "key", "list", k.Type+" "+k.Fingerprint, "", "")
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

// Options of Render.
type Options struct {
	Color  bool                 // ANSI colours
	All    bool                 // the entries that did not change too
	Images bool                 // only the images (build): what start would build, nothing else
	Dir    string               // the folder of the Boistefile: paths are shown relative to it
	Hashes map[string]ImageHash // the images: "sandbox", "mcp-<server>"
}

// Render writes the plan as the changes since the last start (old; nil: never
// started, so everything is new), in the style of terraform plan: one block per
// resource, "+" new, "~" changed (old -> new), "-" gone. A stale image is a
// change: start rebuilds it.
func Render(w io.Writer, s, old *config.Spec, lk *lock.Lock, approved map[string]bool, o Options) {
	r := &renderer{w: w, o: o, approved: approved}
	all := diff(s, old, lk, approved, o.Hashes, o.Dir)
	if o.Images {
		var keep []entry
		for _, e := range all {
			if e.kind == "images" {
				keep = append(keep, e)
			}
		}
		all = keep
	}

	// The resources, in the order of terraform: by type, then by name.
	rank := map[string]int{"volume": 0, "registry": 1, "known_host": 2, "sandbox": 3, "mcp": 4}
	byRes := map[string][]entry{}
	var order []string
	for _, e := range all {
		if _, ok := byRes[e.resource()]; !ok {
			order = append(order, e.resource())
		}
		byRes[e.resource()] = append(byRes[e.resource()], e)
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := byRes[order[i]][0], byRes[order[j]][0]
		if a.rtype != b.rtype {
			return rank[a.rtype] < rank[b.rtype]
		}
		return a.rname < b.rname
	})

	var add, chg, del, build int
	for _, e := range all {
		if e.ih != nil && e.mark != "" {
			build++
		}
	}
	var blocks []string
	for _, k := range order {
		es := byRes[k]
		m := resMark(es)
		switch m {
		case "+":
			add++
		case "~":
			chg++
		case "-":
			del++
		}
		if m != "" || o.All {
			blocks = append(blocks, k)
		}
	}
	if add+chg+del+build == 0 && !o.All {
		if o.Images {
			fmt.Fprintf(w, "No image changes: the images of %s are up to date.\n", s.Name)
		} else {
			fmt.Fprintf(w, "No changes: %s is as at the last start.\n", s.Name)
		}
		return
	}
	fmt.Fprintf(w, "%s\n%s %s  %s  %s\n", r.paint("1", "la-boiste will make these changes to "+s.Name+":"),
		r.paint("2", "Legend:"), r.paint("32", "+ add"), r.paint("33", "~ change"), r.paint("31", "- remove"))
	for _, k := range blocks {
		r.resource(byRes[k])
	}
	if o.Images {
		fmt.Fprintf(w, "\n%s %s.\n", r.paint("1", "Plan:"), r.paint("1;33", fmt.Sprintf("%d to build", build)))
		return
	}
	fmt.Fprintf(w, "\n%s %s, %s, %s, %s.\n", r.paint("1", "Plan:"), r.paint("1;32", fmt.Sprintf("%d to add", add)),
		r.paint("1;33", fmt.Sprintf("%d to change", chg)), r.paint("1;31", fmt.Sprintf("%d to remove", del)),
		r.paint("1;33", fmt.Sprintf("%d to build", build)))
}

// resMark is the mark of a resource (or of an attribute): "+" when all of its
// entries are new, "-" when all are gone, "~" when some changed, "" when none.
func resMark(es []entry) string {
	var n = map[string]int{}
	for _, e := range es {
		n[e.mark]++
	}
	switch {
	case n["+"] == len(es):
		return "+"
	case n["-"] == len(es):
		return "-"
	case n["+"]+n["~"]+n["-"] > 0:
		return "~"
	}
	return ""
}

type renderer struct {
	w        io.Writer
	o        Options
	approved map[string]bool
}

func (r *renderer) paint(code, text string) string {
	if !r.o.Color || text == "" {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func (r *renderer) mark(m string) string {
	return r.paint(map[string]string{"+": "32", "~": "33", "-": "31"}[m], m)
}

// line writes a line at a depth: the mark sits two columns before the text.
func (r *renderer) line(depth int, mark, text, comment string) {
	pad := strings.Repeat(" ", 2+4*depth)
	m := " "
	if mark != "" {
		m = r.mark(mark)
	}
	if comment != "" {
		text += "   " + comment
	}
	fmt.Fprintf(r.w, "%s%s %s\n", pad, m, text)
}

func (r *renderer) close(depth int, text string) {
	fmt.Fprintf(r.w, "%s%s\n", strings.Repeat(" ", 4+4*depth), text)
}

// remark is the comment at the end of the line of an entry.
func (r *renderer) remark(e entry) string {
	switch {
	case e.note != "":
		return r.paint("2", "# "+e.note)
	case e.tag != "":
		return r.paint("1;33", "# "+e.tag)
	case e.mode != "":
		return r.paint("2", "# "+e.mode)
	case e.cmd != "" && e.mark != "-" && !r.approved[e.cmd]:
		return r.paint("1;33", "# needs approval")
	}
	return ""
}

// scalar is the text of a value: "old -> new" for a change.
func (r *renderer) scalar(e entry) string {
	if e.mark == "~" && e.was != "" {
		return r.paint("1;31", e.was) + " -> " + r.paint("1;32", e.val)
	}
	switch e.mark {
	case "+":
		return r.paint("32", e.val)
	case "-":
		return r.paint("31", e.val)
	}
	return e.val
}

var attrOrder = map[string]int{"image": 0, "kind": 1, "size": 1, "username": 2, "password_from": 3, "key": 4, "env": 5, "secrets": 6, "mounts": 7,
	"allow_outbound": 8, "build_allow_outbound": 9, "build_secrets": 10, "git_sign": 11}

var blockOrder = map[string]int{"source": 0, "dockerfile": 1, "context": 2, "target": 3, "args": 4, "harness": 5, "shell": 6,
	"container_engine": 7, "tools": 8, "packages": 9, "aliases": 10, "dotfiles": 11, "known_hosts": 12, "git_name": 13,
	"git_email": 14, "git_sign": 15, "hash": 99}

func (r *renderer) resource(es []entry) {
	head := es[0]
	addr := head.rtype
	title := head.rtype
	if head.rname != "" {
		addr += "." + head.rname
		title += fmt.Sprintf(" %s", r.paint("1", fmt.Sprintf("%q", head.rname)))
	}
	m := resMark(es)
	why := map[string]string{"+": "will be created", "-": "will be destroyed", "~": "will be updated in-place", "": "is unchanged"}[m]
	if r.o.Images { // only its image is shown: the resource itself is not made by a build
		m, why = "~", "image"
		if resMark(es) == "" {
			m = ""
		}
	}
	fmt.Fprintf(r.w, "\n  %s\n", r.paint("1", "# "+addr+" "+why))
	r.line(0, m, title+" {", "")

	// Attributes, in a fixed order, then the entries of each.
	by := map[string][]entry{}
	var attrs []string
	for _, e := range es {
		if _, ok := by[e.attr]; !ok {
			attrs = append(attrs, e.attr)
		}
		by[e.attr] = append(by[e.attr], e)
	}
	sort.SliceStable(attrs, func(i, j int) bool { return attrOrder[attrs[i]] < attrOrder[attrs[j]] })
	width := 0
	hidden := 0
	var shown []string
	for _, a := range attrs {
		if resMark(by[a]) == "" && !r.o.All {
			hidden++
			continue
		}
		shown = append(shown, a)
		if len(a) > width {
			width = len(a)
		}
	}
	for _, a := range shown {
		r.attribute(1, a, by[a], width)
	}
	if hidden > 0 && m == "~" {
		r.line(1, "", r.paint("2", fmt.Sprintf("# (%d unchanged attribute(s) hidden)", hidden)), "")
	}
	r.close(0, "}")
}

// attribute writes one attribute: a scalar on one line, a list or a map as a block.
func (r *renderer) attribute(depth int, name string, es []entry, width int) {
	m := resMark(es)
	label := fmt.Sprintf("%-*s", width, name)
	switch es[0].shape {
	case "scalar":
		for _, e := range es {
			r.line(depth, e.mark, label+" = "+r.scalar(e), r.remark(e))
		}
	case "list":
		r.line(depth, m, label+" = [", "")
		sort.SliceStable(es, func(i, j int) bool {
			a, b := domain(es[i].key), domain(es[j].key)
			if a != b {
				return a < b
			}
			return es[i].key < es[j].key
		})
		hidden := 0
		for _, e := range es {
			if e.mark == "" && !r.o.All {
				hidden++
				continue
			}
			r.line(depth+1, e.mark, r.listItem(e), r.remark(e))
		}
		if hidden > 0 {
			r.line(depth+1, "", r.paint("2", fmt.Sprintf("# (%d unchanged element(s) hidden)", hidden)), "")
		}
		r.close(depth, "]")
	case "map":
		r.line(depth, m, label+" = {", "")
		kw := 0
		for _, e := range es {
			if (e.mark != "" || r.o.All) && len(e.key)+2 > kw {
				kw = len(e.key) + 2
			}
		}
		hidden := 0
		for _, e := range es {
			if e.mark == "" && !r.o.All {
				hidden++
				continue
			}
			r.line(depth+1, e.mark, fmt.Sprintf("%-*s", kw, fmt.Sprintf("%q", e.key))+" = "+r.scalar(e), r.remark(e))
		}
		if hidden > 0 {
			r.line(depth+1, "", r.paint("2", fmt.Sprintf("# (%d unchanged element(s) hidden)", hidden)), "")
		}
		r.close(depth, "}")
	case "block": // an attribute that holds attributes
		r.line(depth, m, label+" = {", "")
		by := map[string][]entry{}
		var subs []string
		for _, e := range es {
			if _, ok := by[e.sub]; !ok {
				subs = append(subs, e.sub)
			}
			e2 := e
			e2.attr, e2.shape, e2.sub = e.sub, e.sshape, ""
			by[e.sub] = append(by[e.sub], e2)
		}
		sort.SliceStable(subs, func(i, j int) bool { return blockOrder[subs[i]] < blockOrder[subs[j]] })
		sw, hidden := 0, 0
		var shown []string
		for _, sb := range subs {
			if resMark(by[sb]) == "" && !r.o.All {
				hidden++
				continue
			}
			shown = append(shown, sb)
			if len(sb) > sw {
				sw = len(sb)
			}
		}
		for _, sb := range shown {
			r.attribute(depth+1, sb, by[sb], sw)
		}
		if hidden > 0 {
			r.line(depth+1, "", r.paint("2", fmt.Sprintf("# (%d unchanged attribute(s) hidden)", hidden)), "")
		}
		r.close(depth, "}")
	case "nested":
		r.line(depth, m, label+" = {", "")
		var keys []string
		sub := map[string][]entry{}
		for _, e := range es {
			if _, ok := sub[e.key]; !ok {
				keys = append(keys, e.key)
			}
			sub[e.key] = append(sub[e.key], e)
		}
		hidden := 0
		for _, k := range keys {
			if resMark(sub[k]) == "" && !r.o.All {
				hidden++
				continue
			}
			r.line(depth+1, resMark(sub[k]), fmt.Sprintf("%q = {", k), "")
			sw := 0
			for _, e := range sub[k] {
				if len(e.sub) > sw {
					sw = len(e.sub)
				}
			}
			h := 0
			for _, e := range sub[k] {
				if e.mark == "" && !r.o.All {
					h++
					continue
				}
				r.line(depth+2, e.mark, fmt.Sprintf("%-*s", sw, e.sub)+" = "+r.scalar(e), r.remark(e))
			}
			if h > 0 {
				r.line(depth+2, "", r.paint("2", fmt.Sprintf("# (%d unchanged attribute(s) hidden)", h)), "")
			}
			r.close(depth+1, "}")
		}
		if hidden > 0 {
			r.line(depth+1, "", r.paint("2", fmt.Sprintf("# (%d unchanged element(s) hidden)", hidden)), "")
		}
		r.close(depth, "}")
	}
}

// listItem is an element of a list, as terraform writes it: quoted, with a comma.
func (r *renderer) listItem(e entry) string {
	t := fmt.Sprintf("%q,", e.key)
	switch e.mark {
	case "+":
		return r.paint("32", t)
	case "-":
		return r.paint("31", t)
	}
	return t
}

// localBlocks are the address ranges of the local network.
var localBlocks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("192.168.0.0/16"),
}

// Local reports whether a rule opens the local network: an address or a range
// that touches a private, loopback or link-local block, or a domain made for
// local use (.local, .internal...).
func Local(rule string) bool {
	t := strings.TrimSuffix(rule, "/udp")
	if i := strings.LastIndex(t, ":"); i >= 0 {
		t = t[:i]
	}
	host, bits, _ := strings.Cut(t, "/")
	if a, err := netip.ParseAddr(host); err == nil {
		if bits == "" {
			bits = "32"
		}
		pfx, err := netip.ParsePrefix(a.String() + "/" + bits)
		if err != nil {
			return false
		}
		for _, b := range localBlocks {
			if pfx.Overlaps(b) {
				return true
			}
		}
		return false
	}
	for _, suf := range []string{".local", ".internal", ".lan", ".home.arpa", ".localhost", ".localdomain"} {
		if strings.HasSuffix(t, suf) {
			return true
		}
	}
	return false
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

// KnownHosts is the knownHosts map of the sandbox image (domain -> "auto" or a key).
func KnownHosts(s *config.Spec) map[string]string {
	if m := s.Sandbox.Image.Mise; m != nil {
		return m.KnownHosts
	}
	return nil
}
