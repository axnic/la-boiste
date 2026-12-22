// Package plan computes what `start` will do: the entries of a configuration
// (images, volumes, network, values, host keys), each compared with the last
// start, and the diagram of the same configuration. It returns typed values
// only; it never formats text, so it never holds a secret value in a printable
// form: a value is its source (an environment variable, a file, a command) or
// "literal". The package render turns these values into text and diagrams.
package plan

import (
	"maps"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/netrule"
)

// Mark says what happened to an entry, a node or an edge since the last start.
// The zero value is Unchanged.
type Mark int

// The marks, in the order of terraform's plan: nothing, "+", "~", "-".
const (
	Unchanged Mark = iota // the same as at the last start
	Added                 // new
	Changed               // not the same value, or a stale image
	Removed               // gone
)

// Section is the part of the plan that an entry belongs to. Approvals are
// given by section, so its name is part of the change ID.
type Section string

// The sections of the plan.
const (
	SectionImages   Section = "images"
	SectionVolumes  Section = "volumes"
	SectionNetwork  Section = "network"
	SectionValues   Section = "values"
	SectionHostKeys Section = "hostkeys"
)

// ResourceType is the kind of resource that owns an entry.
type ResourceType string

// The resources that own entries.
const (
	ResourceSandbox   ResourceType = "sandbox"
	ResourceMCP       ResourceType = "mcp"
	ResourceVolume    ResourceType = "volume"
	ResourceRegistry  ResourceType = "registry"
	ResourceKnownHost ResourceType = "known_host"
)

// Owner is the resource that an entry belongs to: the sandbox, an MCP server,
// a volume, a registry or a known host. Name is empty for the sandbox.
type Owner struct {
	Type ResourceType
	Name string
}

// Shape is how an attribute is laid out: the entries of one attribute share it.
type Shape int

// The shapes of an attribute.
const (
	ShapeScalar Shape = iota // one value on one line
	ShapeList                // the key is the element
	ShapeMap                 // the key names the entry
	ShapeBlock               // an attribute that holds attributes: Sub names them, SubShape lays them out
	ShapeNested              // a map whose entries have sub-attributes
)

// ValueKind says what a Value holds. The zero value is ValueNone.
type ValueKind int

// The kinds of value.
const (
	ValueNone          ValueKind = iota // no value: the key says it all (an element of a list)
	ValueText                           // a string of the file: Text
	ValueHash                           // the hash of an image: Text, in full
	ValueSource                         // a value read on the Host: Source
	ValueLiteral                        // a literal of the file: never kept, so never shown
	ValueVolume                         // a mount of a named volume: Text is the volume
	ValueHostFile                       // a mount of a Host file: Text is its path
	ValueUnknown                        // known after start (a command or a host key to resolve)
	ValueGiven                          // a host key given in the file
	ValueWholeInternet                  // an image build with no list of outbound rules
	ValueStrings                        // a list of strings: Items
)

// Value is the value of an entry. Only the field that Kind names is set.
type Value struct {
	Kind   ValueKind
	Text   string
	Source config.Source
	Items  []string
}

func text(v string) Value { return Value{Kind: ValueText, Text: v} }

func fromSource(s config.Source) Value { return Value{Kind: ValueSource, Source: s} }

// equal compares two values by what they hold.
func (v Value) equal(o Value) bool {
	return v.Kind == o.Kind && v.Text == o.Text && v.Source == o.Source && slices.Equal(v.Items, o.Items)
}

// MountMode is how a MicroVM mounts a volume.
type MountMode string

// The modes of a mount.
const (
	ModeReadOnly MountMode = "readonly"
	ModeWritable MountMode = "writable"
)

// Note is the reason of a change that the value does not tell. The zero value
// is NoteNone.
type Note int

// The notes of an entry.
const (
	NoteNone          Note = iota
	NoteAlreadyBuilt       // an image that a first start finds already built
	NoteToBuild            // an image that is not built
	NoteInputsChanged      // an image built before, whose inputs changed since
	NoteRebuilds           // an image that the next start rebuilds
	NoteResolveKey         // a host key that start or lock resolves
)

// An Entry is one value of one attribute of one resource. The plan is a list of
// them, compared with the list of the last start.
type Entry struct {
	Owner
	Section  Section
	Attr     string // the attribute
	Shape    Shape  // how its entries are laid out
	Key      string // the element or the name of an entry of a list or a map
	Sub      string // the sub-attribute of a block or of a nested entry
	SubShape Shape  // for a block: the shape of its sub-attribute
	Value    Value
	Was      Value // the value of the last start, when Mark is Changed and the value changed

	Mount    MountMode // for a mount: how it is mounted
	WasMount MountMode // for a mount that changed only its mode: the last one

	OpensLocalNetwork bool   // a rule that opens the local network
	Command           string // the command that gives Value, if any: its approval is a remark
	Note              Note
	Mark              Mark
	Image             *ImageHash // set on the hash entry of an image
}

// ImageHash is what the plan knows of the hash of an image: the hash of its
// inputs now, the hash it was built with (empty: not built), and unknown when a
// command gives one of its inputs (a plan never runs a command).
type ImageHash struct {
	Now, Built string
	Unknown    bool
}

// Plan is the entries of a configuration, compared with the last start.
type Plan struct {
	Name    string // the name of the sandbox
	Entries []Entry
}

func (e Entry) id() string {
	return strings.Join([]string{string(e.Section), string(e.Type), e.Owner.Name, e.Attr, e.Key, e.Sub}, "\x00")
}

func ownerOf(m config.Machine) Owner {
	if m.Name == "" {
		return Owner{ResourceSandbox, ""}
	}
	return Owner{ResourceMCP, m.Name}
}

func (o Owner) entry(section Section, attr string, shape Shape, key, sub string, val Value) Entry {
	return Entry{Owner: o, Section: section, Attr: attr, Shape: shape, Key: key, Sub: sub, Value: val}
}

// fromHost is an entry whose value comes from a source on the Host.
func (o Owner) fromHost(section Section, attr string, shape Shape, key, sub string, src config.Source) Entry {
	e := o.entry(section, attr, shape, key, sub, fromSource(src))
	e.Command = src.Command
	return e
}

// sections lists the entries of s, section after section. hashes: the hash of
// each built image ("sandbox", "mcp-<server>"), nil when it is not known.
func sections(s *config.Spec, lk *lockfile.Lock, hashes map[string]ImageHash, dir string) []Entry {
	var out []Entry
	out = append(out, imageEntries(s, hashes, dir)...)
	out = append(out, volumeEntries(s)...)
	out = append(out, networkEntries(s)...)
	out = append(out, valueEntries(s)...)
	return append(out, hostKeyEntries(s, lk)...)
}

// imageEntries: the image of each MicroVM, and its hash when it is built (an
// image given by its reference has none).
func imageEntries(s *config.Spec, hashes map[string]ImageHash, dir string) []Entry {
	var out []Entry
	for m := range s.Machines() {
		owner := ownerOf(m)
		out = append(out, imageOf(owner, m.Image, dir)...)
		name := "sandbox"
		if m.Name != "" {
			name = "mcp-" + m.Name
		}
		if h, ok := hashes[name]; ok && m.Image.Ref == "" {
			value := Value{Kind: ValueHash, Text: h.Now}
			if h.Unknown {
				value = Value{Kind: ValueUnknown}
			}
			e := owner.entry(SectionImages, "image", ShapeBlock, "", "hash", value)
			e.SubShape = ShapeScalar
			e.Image = &h
			out = append(out, e)
		}
	}
	return out
}

// imageOf: what the image of one MicroVM is made of.
func imageOf(owner Owner, i config.Image, dir string) []Entry {
	var out []Entry
	block := func(sub string, shape Shape, key string, val Value) *Entry {
		e := owner.entry(SectionImages, "image", ShapeBlock, key, sub, val)
		e.SubShape = shape
		out = append(out, e)
		return &out[len(out)-1]
	}
	switch {
	case i.Ref != "": // an existing image is used as it is
		return []Entry{owner.entry(SectionImages, "image", ShapeScalar, "", "", text(i.Ref))}
	case i.Dockerfile != nil:
		d := i.Dockerfile
		block("source", ShapeScalar, "", text("dockerfile"))
		if d.Path != "" {
			block("dockerfile", ShapeScalar, "", text(relPath(dir, d.Path)))
		} else {
			block("dockerfile", ShapeScalar, "", text("inline"))
		}
		if d.Context != "" && d.Context != filepath.Dir(d.Path) {
			block("context", ShapeScalar, "", text(relPath(dir, d.Context)))
		}
		if d.Target != "" {
			block("target", ShapeScalar, "", text(d.Target))
		}
		for _, k := range slices.Sorted(maps.Keys(d.Args)) {
			block("args", ShapeMap, k, text(d.Args[k]))
		}
	case i.Mise != nil:
		m := i.Mise
		block("source", ShapeScalar, "", text("managed"))
		for _, h := range m.Harness {
			block("harness", ShapeList, h, Value{})
		}
		if m.Shell != "" {
			block("shell", ShapeScalar, "", text(m.Shell))
		}
		if ce := m.ContainerEngine; ce != nil {
			switch {
			case ce.Docker != nil:
				block("container_engine", ShapeScalar, "", text("docker"))
			case ce.Podman != nil && ce.Podman.Rootless:
				block("container_engine", ShapeScalar, "", text("podman (rootless)"))
			case ce.Podman != nil:
				block("container_engine", ShapeScalar, "", text("podman"))
			}
		}
		for _, k := range slices.Sorted(maps.Keys(m.Tools)) {
			block("tools", ShapeMap, k, text(m.Tools[k]))
		}
		for _, p := range m.Packages {
			block("packages", ShapeList, p, Value{})
		}
		for _, k := range slices.Sorted(maps.Keys(m.Aliases)) {
			block("aliases", ShapeMap, k, text(m.Aliases[k]))
		}
		if d := m.Dotfiles; d != nil {
			t := d.Repository
			if d.Ref != "" {
				t += "@" + d.Ref
			}
			block("dotfiles", ShapeScalar, "", text(t))
		}
		for _, k := range slices.Sorted(maps.Keys(m.KnownHosts)) {
			v := "key given in the file"
			if m.KnownHosts[k] == "auto" {
				v = "auto"
			}
			block("known_hosts", ShapeMap, k, text(v))
		}
		if g := m.Git; g != nil {
			block("git_name", ShapeScalar, "", text(g.Name))
			block("git_email", ShapeScalar, "", text(g.Email))
			if g.Sign != nil {
				if g.Sign.From != nil {
					block("git_sign", ShapeScalar, "", fromSource(*g.Sign.From)).Command = g.Sign.From.Command
				} else {
					block("git_sign", ShapeScalar, "", Value{Kind: ValueLiteral})
				}
			}
		}
	}
	return out
}

// volumeEntries: the volumes, then the mounts of each MicroVM.
func volumeEntries(s *config.Spec) []Entry {
	var out []Entry
	for _, name := range slices.Sorted(maps.Keys(s.Volumes)) {
		v, owner := s.Volumes[name], Owner{ResourceVolume, name}
		out = append(out, owner.entry(SectionVolumes, "kind", ShapeScalar, "", "", text(v.Kind)))
		if v.Kind == "disk" {
			out = append(out, owner.entry(SectionVolumes, "size", ShapeScalar, "", "", text(v.Size)))
		}
	}
	for m := range s.Machines() {
		for _, path := range slices.Sorted(maps.Keys(m.Workload.Mounts)) {
			v := m.Workload.Mounts[path]
			mode := ModeWritable
			if v.Mode == "ro" {
				mode = ModeReadOnly
			}
			source := Value{Kind: ValueVolume, Text: v.Name}
			if v.Kind == "file" {
				source = Value{Kind: ValueHostFile, Text: v.Path}
			}
			e := ownerOf(m).entry(SectionVolumes, "mounts", ShapeMap, path, "", source)
			e.Mount = mode
			out = append(out, e)
		}
	}
	return out
}

// networkEntries: the rules of each MicroVM, as the daemon applies them (the
// common lists are merged in); the build has its own list.
func networkEntries(s *config.Spec) []Entry {
	var out []Entry
	open := func(owner Owner, attr string, rules []string) {
		for _, rule := range rules {
			e := owner.entry(SectionNetwork, attr, ShapeList, rule, "", Value{})
			e.OpensLocalNetwork = netrule.Local(rule)
			out = append(out, e)
		}
	}
	for m := range s.Machines() {
		if m.Name == "" {
			open(ownerOf(m), "allow_outbound", s.Allow())
		} else {
			open(ownerOf(m), "allow_outbound", s.AllowMCP(m.Name))
		}
	}
	for m := range s.Machines() {
		switch b := m.Image.Build; {
		case b == nil:
		case len(b.AllowOutbound) == 0:
			out = append(out, ownerOf(m).entry(SectionNetwork, "build_allow_outbound", ShapeScalar, "", "", Value{Kind: ValueWholeInternet}))
		default:
			open(ownerOf(m), "build_allow_outbound", b.AllowOutbound)
		}
	}
	return out
}

// valueEntries: the values that come from the Host (the environment, the
// secrets, the registries logins, the build secrets).
func valueEntries(s *config.Spec) []Entry {
	var out []Entry
	for m := range s.Machines() {
		owner, workload := ownerOf(m), m.Workload
		for _, name := range slices.Sorted(maps.Keys(workload.Env)) {
			if v := workload.Env[name]; v.From != nil {
				out = append(out, owner.fromHost(SectionValues, "env", ShapeMap, name, "", *v.From))
			} else {
				out = append(out, owner.entry(SectionValues, "env", ShapeMap, name, "", Value{Kind: ValueLiteral}))
			}
		}
		for _, name := range slices.Sorted(maps.Keys(workload.Secrets)) {
			secret := workload.Secrets[name]
			out = append(out, owner.fromHost(SectionValues, "secrets", ShapeNested, name, "from", secret.From),
				owner.entry(SectionValues, "secrets", ShapeNested, name, "send_to", Value{Kind: ValueStrings, Items: secret.SendTo}))
		}
	}
	for _, host := range slices.Sorted(maps.Keys(s.Toolset.Registries)) {
		r, owner := s.Toolset.Registries[host], Owner{ResourceRegistry, host}
		out = append(out, owner.entry(SectionValues, "username", ShapeScalar, "", "", text(r.Username)),
			owner.fromHost(SectionValues, "password_from", ShapeScalar, "", "", r.Password.From))
	}
	for m := range s.Machines() {
		if b := m.Image.Build; b != nil {
			for _, name := range slices.Sorted(maps.Keys(b.Secrets)) {
				out = append(out, ownerOf(m).fromHost(SectionValues, "build_secrets", ShapeMap, name, "", b.Secrets[name].From))
			}
		}
	}
	return out
}

// hostKeyEntries: the known hosts, with their keys from the lock.
func hostKeyEntries(s *config.Spec, lk *lockfile.Lock) []Entry {
	var out []Entry
	known := s.KnownHosts()
	for _, domain := range slices.Sorted(maps.Keys(known)) {
		owner := Owner{ResourceKnownHost, domain}
		switch keys := lk.KnownHosts[domain]; {
		case known[domain] != "auto":
			out = append(out, owner.entry(SectionHostKeys, "key", ShapeScalar, "", "", Value{Kind: ValueGiven}))
		case len(keys) == 0:
			e := owner.entry(SectionHostKeys, "key", ShapeScalar, "", "", Value{Kind: ValueUnknown})
			e.Note = NoteResolveKey
			out = append(out, e)
		default:
			for _, k := range keys {
				out = append(out, owner.entry(SectionHostKeys, "key", ShapeList, k.Type+" "+k.Fingerprint, "", Value{}))
			}
		}
	}
	return out
}

// relPath shows p relative to dir when it lies under it.
func relPath(dir, p string) string {
	if r, err := filepath.Rel(dir, p); dir != "" && err == nil && !strings.HasPrefix(r, "..") {
		return r
	}
	return p
}

// Diff marks the entries of s against old (the configuration of the last start;
// nil: none, so all are new), and adds the entries that are gone, marked
// Removed. hashes: the hash of each image built from a file, by "sandbox" or
// "mcp-<server>"; dir: the folder of the Boistefile, to show paths relative to it.
func Diff(s, old *config.Spec, lk *lockfile.Lock, hashes map[string]ImageHash, dir string) Plan {
	return Plan{Name: s.Name, Entries: diff(s, old, lk, hashes, dir)}
}

func diff(s, old *config.Spec, lk *lockfile.Lock, hashes map[string]ImageHash, dir string) []Entry {
	prev := map[string]Entry{}
	if old != nil {
		for _, e := range sections(old, lk, nil, dir) {
			prev[e.id()] = e
		}
	}
	seen := map[string]bool{}
	var out []Entry
	for _, e := range sections(s, lk, hashes, dir) {
		seen[e.id()] = true
		p, had := prev[e.id()]
		if h := e.Image; h != nil { // an image is built when it is not, or its hash changed
			switch {
			case old == nil && h.Built != "" && (h.Unknown || h.Built == h.Now): // a first start with an image already built
				e.Mark, e.Note = Added, NoteAlreadyBuilt
			case old == nil && h.Built != "" && h.Built != h.Now:
				e.Mark, e.Note = Added, NoteInputsChanged
			case h.Built == "":
				e.Mark, e.Note = Added, NoteToBuild
			case !h.Unknown && h.Built != h.Now:
				e.Mark, e.Was, e.Note = Changed, Value{Kind: ValueHash, Text: h.Built}, NoteRebuilds
			case h.Unknown:
				e.Value = Value{Kind: ValueHash, Text: h.Built}
			}
			out = append(out, e)
			continue
		}
		switch {
		case !had:
			e.Mark = Added
		case !p.Value.equal(e.Value):
			e.Mark, e.Was = Changed, p.Value
		case p.Mount != e.Mount:
			e.Mark, e.WasMount = Changed, p.Mount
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
		p.Mark = Removed
		out = append(out, p)
	}
	return out
}

// A Change is what the user must validate in one section of the plan: its new,
// changed and gone entries. A stale image is not one: it is a build.
type Change struct {
	Section Section
	Entries []Entry
}

// Changes lists the changes of the plan since the last start (old; nil: none, so
// everything is new), by section in alphabetical order. Commands and host keys
// are validated apart, so their entries are left out.
func Changes(s, old *config.Spec, lk *lockfile.Lock) []Change {
	bySection := map[Section]*Change{}
	for _, e := range diff(s, old, lk, nil, "") {
		if e.Mark == Unchanged || e.Section == SectionHostKeys {
			continue
		}
		if bySection[e.Section] == nil {
			bySection[e.Section] = &Change{Section: e.Section}
		}
		bySection[e.Section].Entries = append(bySection[e.Section].Entries, e)
	}
	var out []Change
	for _, k := range slices.Sorted(maps.Keys(bySection)) {
		out = append(out, *bySection[k])
	}
	return out
}
