package plan

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/lock"
)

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
