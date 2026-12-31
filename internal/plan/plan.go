// Package plan computes what `start` will do: the entries of a configuration
// (images, volumes, network, values, host keys), each compared with the last
// start, and the diagram of the same configuration. It returns typed values
// and short labels (such as "podman"). The diff compares these
// labels; plan never lays out text. It never holds a secret value in a
// printable form: a value is its source (an environment variable, a file, a
// command), the text of the file for a literal environment variable (it is not
// a secret), the text of a content field (Entry.Content, as written, with its
// "{{name}}" not resolved), or "literal" for what the plan hides (the values of
// a file, the SSH agent key). The package render turns these values into text and
// diagrams.
package plan

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/ssh"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
)

// Mark says what happened to an entry, a node or an edge since the last start.
// The zero value is Unchanged.
type Mark int

// The marks, in the order of terraform's plan: nothing, "+", "~", "-".
// Their numbers are a part of the approval IDs (see Change.Canonical).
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
	SectionImages    Section = "images"
	SectionVolumes   Section = "volumes"
	SectionNetwork   Section = "network"
	SectionResources Section = "resources"
	SectionValues    Section = "values"
	SectionHostKeys  Section = "hostkeys"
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

// The kinds of value. Their numbers are a part of the approval IDs (see
// Change.Canonical).
const (
	ValueNone          ValueKind = iota // no value: the key says it all (an element of a list)
	ValueText                           // a string of the file: Text
	ValueHash                           // the hash of an image: Text, in full
	ValueSource                         // a value read on the Host: Source
	ValueLiteral                        // a literal of the file that the plan hides: a value of a file, a key that is not readable. Hidden tells two apart
	ValueVolume                         // a mount of a named volume: Text is the volume
	ValueHostFile                       // a mount of a Host file: Text is its path
	ValueUnknown                        // known after start (a command or a host key to resolve)
	ValueGiven                          // not used any more: it keeps the number of the next kinds
	ValueWholeInternet                  // an image build with no list of outbound rules
	ValueStrings                        // a list of strings: Items
	ValueRaw                            // a number or a boolean, shown as is: Text
)

// Value is the value of an entry. Only the field that Kind names is set.
type Value struct {
	Kind   ValueKind
	Text   string
	Source config.Source
	Items  []string
	Hidden string // the hash of a literal that the plan hides: never show it, a short secret can be guessed from it
}

func text(v string) Value { return Value{Kind: ValueText, Text: v} }

func raw(v string) Value { return Value{Kind: ValueRaw, Text: v} }

func literal(v string) Value { return Value{Kind: ValueLiteral, Hidden: fullHash(v)} }

// publicKey is the value of a public SSH key: its type and its fingerprint, or
// a hidden literal when the text is not a key.
func publicKey(v string) Value {
	k, _, _, _, err := ssh.ParseAuthorizedKey([]byte(v)) //nolint:dogsled // the key only
	if err != nil {
		return literal(v)
	}

	return text(k.Type() + " " + ssh.FingerprintSHA256(k))
}

func fromSource(s config.Source) Value { return Value{Kind: ValueSource, Source: s} }

// equal compares two values by what they hold.
func (v Value) equal(o Value) bool {
	return v.Kind == o.Kind && v.Text == o.Text && v.Source == o.Source && v.Hidden == o.Hidden && slices.Equal(v.Items, o.Items)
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
	NoteNoNetwork          // an empty allow_outbound: the MicroVM has no network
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
	Unsandboxed       bool   // a Host command with no known sandbox
	OpensInternet     bool   // the profile public: every public address and name
	Denied            bool   // the rule is denied: it wins over an allowed one
	NeedsRelaxed      bool   // a domain rule that works only with the strict mode off
	BlockedByStrict   bool   // the same rule, while the file forces the strict mode on: it does not work
	Command           string // the command that gives Value, if any: its approval is a remark
	Note              Note
	Mark              Mark
	Image             *ImageHash // set on the hash entry of an image
	Content           *Content   // the text of a content field, which Value stands for with a hash
}

// Content is the text of a field that holds the content of a file. The plan
// shows it for a new or a changed field, as a diff. It is the text of the file
// as written, never a resolved one: a "{{name}}" stays, so a value that comes
// from a secret is not in it. Its change is in Value, so it is not a part of
// the approval ID.
type Content struct {
	Text   string
	Was    string // the text at the last start, when the entry changed
	Binary bool   // not a text: the plan shows its size only
	Size   int
	Sum    string // a short hash of the content: it tells a binary that changed
	Name   string // the name that gives the language of its colours: a path, or "Dockerfile"
	NoDiff bool   // the text at the last start is not known: no line is marked

	// The content at the last start, when the entry changed.
	WasBinary bool
	WasSize   int
	WasSum    string
}

// contentOf is the Content of a text. A text with a NUL or with bytes that are
// not UTF-8 is binary: it holds no text.
func contentOf(name, s string) *Content {
	if strings.ContainsRune(s, 0) || !utf8.ValidString(s) {
		return &Content{Binary: true, Size: len(s), Sum: shortHash(s), Name: name}
	}

	return &Content{Text: s, Size: len(s), Sum: shortHash(s), Name: name}
}

// ImageHash is what the plan knows of the hash of an image: the hash of its
// inputs now, the hash it was built with (empty: not built), and unknown when a
// command gives one of its inputs (a plan never runs a command).
type ImageHash struct {
	Now, Built string
	Unknown    bool

	Dockerfile      string // its text now
	BuiltDockerfile string // its text at the last build; "": not known
	ContextChanged  bool   // a file of the build context changed since the build
}

// Plan is the entries of a configuration, compared with the last start.
type Plan struct {
	Name    string // the name of the sandbox
	Entries []Entry
	Shared  []config.SharedFile // the files that the Boistefile imports, with the values that they give
}

func (e Entry) id() string {
	return strings.Join([]string{string(e.Section), string(e.Type), e.Name, e.Attr, e.Key, e.Sub}, "\x00")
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
	out = append(out, resourceEntries(s)...)
	out = append(out, volumeEntries(s)...)
	out = append(out, networkEntries(s)...)
	out = append(out, valueEntries(s, dir)...)

	return append(out, hostKeyEntries(s, lk)...)
}

// imageEntries: the image of each MicroVM, and its hash when it is built (an
// image given by its reference has none).
func imageEntries(s *config.Spec, hashes map[string]ImageHash, dir string) []Entry {
	var out []Entry

	for m := range s.Machines() {
		owner := ownerOf(m)
		out = append(out, imageOf(owner, m.Image, dir)...)

		if m.Name == "" && s.Sandbox.ContainerEngine != "" {
			out = append(out, owner.entry(SectionImages, "container_engine", ShapeScalar, "", "", text(s.Sandbox.ContainerEngine)))
		}

		if h, ok := hashes[m.ImageName()]; ok && m.Image.Ref == "" {
			value := Value{Kind: ValueHash, Text: h.Now}
			if h.Unknown {
				value = Value{Kind: ValueUnknown}
			}

			e := owner.entry(SectionImages, "image", ShapeBlock, "", "hash", value)
			e.SubShape = ShapeScalar
			e.Image = &h

			if !h.Unknown && h.Dockerfile != "" {
				e.Content = contentOf("Dockerfile", h.Dockerfile)
				e.Content.Was, e.Content.NoDiff = h.BuiltDockerfile, h.BuiltDockerfile == ""
				e.Content.WasSum = shortHash(h.BuiltDockerfile)
			}

			out = append(out, e)
		}
	}

	return out
}

// imageBlock collects the sub-attributes of the "image" block of one MicroVM.
type imageBlock struct {
	owner   Owner
	entries []Entry
}

// add appends one sub-attribute and returns it, so the caller can complete it.
func (b *imageBlock) add(sub string, shape Shape, key string, val Value) *Entry {
	e := b.owner.entry(SectionImages, "image", ShapeBlock, key, sub, val)
	e.SubShape = shape
	b.entries = append(b.entries, e)

	return &b.entries[len(b.entries)-1]
}

// scalar appends a sub-attribute that holds one text.
func (b *imageBlock) scalar(sub, value string) {
	b.add(sub, ShapeScalar, "", text(value))
}

// sortedMap appends one entry per key of values, in key order.
func (b *imageBlock) sortedMap(sub string, values map[string]string) {
	for _, k := range slices.Sorted(maps.Keys(values)) {
		b.add(sub, ShapeMap, k, text(values[k]))
	}
}

// imageOf: what the image of one MicroVM is made of.
func imageOf(owner Owner, i config.Image, dir string) []Entry {
	block := &imageBlock{owner: owner}

	switch {
	case i.Ref != "": // an existing image is used as it is
		return []Entry{owner.entry(SectionImages, "image", ShapeScalar, "", "", text(i.Ref))}
	case i.Dockerfile != nil:
		block.dockerfile(i.Dockerfile, dir)
	}

	return block.entries
}

func (b *imageBlock) dockerfile(d *config.Dockerfile, dir string) {
	b.scalar("source", "dockerfile")

	if d.Path != "" {
		b.scalar("dockerfile", relPath(dir, d.Path))
	} else {
		b.scalar("dockerfile", "inline")
	}

	if d.Context != "" && d.Context != filepath.Dir(d.Path) {
		b.scalar("context", relPath(dir, d.Context))
	}

	if d.Target != "" {
		b.scalar("target", d.Target)
	}

	b.sortedMap("args", d.Args)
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

// resourceEntries: the CPUs, the memory and the disk of each MicroVM, as the
// daemon asks msb for them.
func resourceEntries(s *config.Spec) []Entry {
	var out []Entry

	for m := range s.Machines() {
		r := m.Workload.Resources
		add := func(sub string, v Value) {
			if v.Text != "" {
				e := ownerOf(m).entry(SectionResources, "resources", ShapeBlock, "", sub, v)
				e.SubShape = ShapeScalar
				out = append(out, e)
			}
		}

		add("cpus", raw(strconv.Itoa(r.CPUs)))
		add("memory", text(r.Memory))
		add("disk", text(r.Disk))
	}

	for m := range s.Machines() {
		if b := m.Image.Build; b != nil {
			for _, v := range []struct {
				sub string
				val Value
			}{{"cpus", raw(strconv.Itoa(b.Resources.CPUs))}, {"memory", text(b.Resources.Memory)}, {"disk", text(b.Resources.Disk)}} {
				if v.val.Text != "" {
					e := ownerOf(m).entry(SectionResources, "build_resources", ShapeBlock, "", v.sub, v.val)
					e.SubShape = ShapeScalar
					out = append(out, e)
				}
			}
		}
	}

	return out
}

// networkEntries: the rules of each MicroVM, as the daemon applies them (the
// common lists are merged in); the build has its own list.
func networkEntries(s *config.Spec) []Entry {
	var out []Entry

	open := func(owner Owner, attr string, rules []string, strict *bool) {
		for _, rule := range rules {
			e := owner.entry(SectionNetwork, attr, ShapeList, rule, "", Value{})
			e.OpensLocalNetwork = config.OpensLocalNetwork(rule)
			e.Denied = attr == "deny_outbound"

			if attr == "allow_outbound" && config.NeedsRelaxed(rule) {
				e.BlockedByStrict = strict != nil && *strict
				e.NeedsRelaxed = !e.BlockedByStrict
			}

			out = append(out, e)
		}
	}

	for m := range s.Machines() {
		open(ownerOf(m), "allow_outbound", m.Allow, m.Workload.Strict)
		open(ownerOf(m), "deny_outbound", m.Workload.DenyOutbound, nil)

		for _, g := range m.Workload.Profiles {
			e := ownerOf(m).entry(SectionNetwork, "outbound_profile", ShapeList, g, "", Value{})
			e.OpensInternet, e.OpensLocalNetwork = config.IsPublic([]string{g}), g == "private"
			out = append(out, e)
		}

		if len(m.Allow) == 0 && len(m.Workload.Profiles) == 0 { // deny by default: the line says it
			e := ownerOf(m).entry(SectionNetwork, "allow_outbound", ShapeScalar, "", "", Value{Kind: ValueStrings})
			e.Note = NoteNoNetwork
			out = append(out, e)
		}

		// Shown only when it is off: a strict machine keeps the plan it always had.
		if config.Relaxed(m.Allow, m.Workload.Strict) {
			out = append(out, ownerOf(m).entry(SectionNetwork, "strict_hostnames", ShapeScalar, "", "", raw("false")))
		}

		if m.Workload.AllowPrivateDomains {
			out = append(out, ownerOf(m).entry(SectionNetwork, "allow_private_domains", ShapeScalar, "", "", raw("true")))
		}
	}

	for m := range s.Machines() {
		switch b := m.Image.Build; {
		case b == nil:
		case len(b.AllowOutbound) == 0:
			out = append(out, ownerOf(m).entry(SectionNetwork, "build_allow_outbound", ShapeScalar, "", "", Value{Kind: ValueWholeInternet}))
		default:
			open(ownerOf(m), "build_allow_outbound", b.AllowOutbound, nil)
		}
	}

	return out
}

// envEntries: the variables of one machine or Host server.
func envEntries(owner Owner, env map[string]config.Value) []Entry {
	var out []Entry

	for _, name := range slices.Sorted(maps.Keys(env)) {
		if v := env[name]; v.From != nil {
			out = append(out, owner.fromHost(SectionValues, "env", ShapeMap, name, "", *v.From))
		} else {
			out = append(out, owner.entry(SectionValues, "env", ShapeMap, name, "", text(v.Literal)))
		}
	}

	return out
}

// serverEntries: how the agent reaches an MCP server, and the command that
// replaces the one of its image.
func serverEntries(name string, srv config.MCPServer) []Entry {
	var out []Entry

	add := func(attr string, v Value) {
		if v.Text != "" && v.Text != "0" {
			out = append(out, Owner{ResourceMCP, name}.entry(SectionValues, attr, ShapeScalar, "", "", v))
		}
	}

	if !srv.Host() { // the command of a Host server is "host_command"
		add("command", text(srv.Command))
	}

	add("transport", text(srv.Transport))
	add("port", raw(strconv.Itoa(srv.Port)))
	add("path", text(srv.Path))

	return out
}

// valueEntries: the values that come from the Host (the environment, the
// secrets, the registries logins, the build secrets). It does not use
// Spec.Sources: it also shows the literal env values, the send_to lists and the
// registry usernames, and each entry needs its own shape.
func valueEntries(s *config.Spec, dir string) []Entry {
	var out []Entry

	for _, name := range s.HostServers() {
		srv, owner := s.Toolset.MCP.Servers[name], Owner{ResourceMCP, name}

		e := owner.entry(SectionValues, "host_command", ShapeScalar, "", "", text(srv.Command))
		e.Command, e.Unsandboxed = srv.Command, config.SandboxSuggestion(srv.Command) != ""
		out = append(out, e, owner.entry(SectionValues, "host_folder", ShapeScalar, "", "", text(cmp.Or(relPath(dir, srv.Dir), "."))))

		out = append(out, envEntries(owner, srv.Env)...)
	}

	for _, name := range slices.Sorted(maps.Keys(s.Toolset.MCP.Servers)) {
		out = append(out, serverEntries(name, s.Toolset.MCP.Servers[name])...)
	}

	for m := range s.Machines() {
		owner, workload := ownerOf(m), m.Workload
		out = append(out, envEntries(owner, workload.Env)...)

		for _, name := range slices.Sorted(maps.Keys(workload.Secrets)) {
			secret := workload.Secrets[name]
			out = append(out, owner.fromHost(SectionValues, "secrets", ShapeNested, name, "from", secret.From),
				owner.entry(SectionValues, "secrets", ShapeNested, name, "send_to", Value{Kind: ValueStrings, Items: secret.SendTo}))
		}
	}

	out = append(out, sandboxEntries(s.Sandbox)...)

	for _, host := range slices.Sorted(maps.Keys(s.Toolset.Registries)) {
		r, owner := s.Toolset.Registries[host], Owner{ResourceRegistry, host}
		out = append(out, owner.entry(SectionValues, "username", ShapeScalar, "", "", text(r.Username)),
			owner.fromHost(SectionValues, "password_from", ShapeScalar, "", "", r.Password.From))

		for _, repo := range slices.Sorted(slices.Values(r.Push)) {
			out = append(out, owner.entry(SectionValues, "push", ShapeList, repo, "", Value{}))
		}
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

// sandboxEntries: what the CLI writes and runs in the sandbox at each start: the
// SSH agent key, the files (a short hash of their content, and their values) and
// the provision steps (a short hash of their command).
func sandboxEntries(sb config.Sandbox) []Entry {
	var out []Entry

	owner := Owner{ResourceSandbox, ""}

	if u := sb.User; u != nil {
		for _, v := range []struct {
			sub string
			val Value
		}{{"name", text(u.Name)}, {"home", text(u.Home)}, {"uid", raw(strconv.FormatUint(uint64(u.UID), 10))}, {"gid", raw(strconv.FormatUint(uint64(u.GID), 10))}} {
			e := owner.entry(SectionValues, "user", ShapeBlock, "", v.sub, v.val)
			e.SubShape = ShapeScalar
			out = append(out, e)
		}
	}

	if a := sb.SSHAgent; a != nil {
		if a.Key.From != nil {
			out = append(out, owner.fromHost(SectionValues, "ssh_agent_key", ShapeScalar, "", "", *a.Key.From))
		} else {
			out = append(out, owner.entry(SectionValues, "ssh_agent_key", ShapeScalar, "", "", publicKey(a.Key.Literal)))
		}
	}

	for _, path := range slices.Sorted(maps.Keys(sb.Files)) {
		f := sb.Files[path]
		out = append(out, owner.contentEntry("files", path, "content", path, f.Content, f.Mode))

		for _, name := range slices.Sorted(maps.Keys(f.Values)) {
			if v := f.Values[name]; v.From != nil {
				out = append(out, owner.fromHost(SectionValues, "files", ShapeNested, path, name, *v.From))
			} else {
				out = append(out, owner.entry(SectionValues, "files", ShapeNested, path, name, literal(v.Literal)))
			}
		}
	}

	for _, name := range slices.Sorted(maps.Keys(sb.Provision)) {
		step := sb.Provision[name]
		out = append(out, owner.contentEntry("provision", name, "run", name+".sh", step.Run, ""))

		if step.Optional {
			out = append(out, owner.entry(SectionValues, "provision", ShapeNested, name, "optional", text("true")))
		}
	}

	return append(out, reminderEntries(owner, sb.Reminders)...)
}

// reminderEntries: what start tells a person to do, and the command that it
// runs in the sandbox to know if it is done.
func reminderEntries(owner Owner, reminders map[string]config.Reminder) []Entry {
	var out []Entry

	for _, name := range slices.Sorted(maps.Keys(reminders)) {
		r := reminders[name]
		out = append(out, owner.entry(SectionValues, "reminders", ShapeNested, name, "title", text(r.Title)))

		if r.On.Check != "" {
			out = append(out, owner.contentEntry("reminders", name, "check", name+".sh", r.On.Check, ""))
		}

		if r.On.FirstStart {
			out = append(out, owner.entry(SectionValues, "reminders", ShapeNested, name, "first_start", raw("true")))
		}

		out = append(out, owner.contentEntry("reminders", name, "message", name+".md", r.Message, ""))
	}

	return out
}

// contentEntry is the entry of a field that holds a text: a file, a script.
// Each such field goes through it, so that the plan shows the lines that change.
// file is the name that gives the colours. other is what a change of the entry
// covers and the text does not, for example the mode of a file.
func (o Owner) contentEntry(attr, key, sub, file, s, other string) Entry {
	hashed := s
	if other != "" {
		hashed += "\x00" + other
	}

	e := o.entry(SectionValues, attr, ShapeNested, key, sub, text(shortHash(hashed)))
	e.Content = contentOf(file, s)

	return e
}

// shortHash is the first 12 characters of the SHA-256 of s.
func shortHash(s string) string {
	return fullHash(s)[:12]
}

func fullHash(s string) string {
	sum := sha256.Sum256([]byte(s))

	return hex.EncodeToString(sum[:])
}

// hostKeyEntries: the known hosts, each with the one key that the sandbox gets:
// the key of the file, or for "auto" the one of the lock (see lockfile.Lock.Key).
func hostKeyEntries(s *config.Spec, lk *lockfile.Lock) []Entry {
	var out []Entry

	known := s.KnownHosts()
	for _, domain := range slices.Sorted(maps.Keys(known)) {
		owner, key := Owner{ResourceKnownHost, domain}, known[domain]

		if key == "auto" && lk != nil {
			key, _ = lk.Key(domain)
		}

		if key == "" || key == "auto" {
			e := owner.entry(SectionHostKeys, "key", ShapeScalar, "", "", Value{Kind: ValueUnknown})
			e.Note = NoteResolveKey
			out = append(out, e)

			continue
		}

		out = append(out, owner.entry(SectionHostKeys, "key", ShapeScalar, "", "", publicKey(key)))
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
		if e.Image != nil {
			out = append(out, markImage(e, old == nil))
		} else {
			out = append(out, markEntry(e, prev))
		}
	}

	return append(out, removedEntries(prev, seen)...)
}

// markImage marks the hash entry of an image: an image is built when it is
// not, or when its hash changed. firstStart is true when there is no last start.
func markImage(e Entry, firstStart bool) Entry {
	h := e.Image
	switch {
	case firstStart && h.Built != "" && (h.Unknown || h.Built == h.Now): // a first start with an image already built
		e.Mark, e.Note = Added, NoteAlreadyBuilt
	case firstStart && h.Built != "" && h.Built != h.Now:
		e.Mark, e.Note = Added, NoteInputsChanged
	case h.Built == "":
		e.Mark, e.Note = Added, NoteToBuild
	case !h.Unknown && h.Built != h.Now:
		e.Mark, e.Was, e.Note = Changed, Value{Kind: ValueHash, Text: h.Built}, NoteRebuilds
	case h.Unknown:
		e.Value = Value{Kind: ValueHash, Text: h.Built}
	}

	return e
}

// markEntry marks an entry against the entry with the same ID at the last start.
func markEntry(e Entry, prev map[string]Entry) Entry {
	p, had := prev[e.id()]
	switch {
	case !had:
		e.Mark = Added
	case !p.Value.equal(e.Value):
		e.Mark, e.Was = Changed, p.Value
		if e.Content != nil && p.Content != nil {
			e.Content.Was, e.Content.WasBinary = p.Content.Text, p.Content.Binary
			e.Content.WasSize, e.Content.WasSum = p.Content.Size, p.Content.Sum
		}
	case p.Mount != e.Mount:
		e.Mark, e.WasMount = Changed, p.Mount
	}

	return e
}

// removedEntries returns the entries of the last start that the plan no longer
// holds (their ID is not in seen), marked Removed, in ID order.
func removedEntries(prev map[string]Entry, seen map[string]bool) []Entry {
	var gone []Entry

	for _, id := range slices.Sorted(maps.Keys(prev)) {
		if !seen[id] {
			p := prev[id]
			p.Mark = Removed
			gone = append(gone, p)
		}
	}

	return gone
}

// A Change is what the user must validate in one section of the plan: its new,
// changed and gone entries. A stale image is not one: it is a build.
type Change struct {
	Section Section
	Entries []Entry
}

// Canonical is the change in a stable text form, for the ID of its approval:
// one line per entry with its mark, its place (section, owner, attribute, key,
// sub-attribute), its mounts and its last and new values, sorted so that the
// order of the entries does not count. It does not depend on how the change is
// shown, so a new look of the plan keeps the approvals. The numbers of Mark and
// ValueKind are a part of it: add new constants at the end only.
func (c Change) Canonical() string {
	lines := make([]string, 0, len(c.Entries))
	for _, e := range c.Entries {
		lines = append(lines, fmt.Sprintf("%d %q %q %q %q %q %q %q %q %s %s",
			e.Mark, e.Section, e.Type, e.Name, e.Attr, e.Key, e.Sub, e.Mount, e.WasMount, e.Was.canonical(), e.Value.canonical()))
	}

	slices.Sort(lines)

	return strings.Join(lines, "\n")
}

// canonical is the value in the stable form of Change.Canonical.
func (v Value) canonical() string {
	c := fmt.Sprintf("%d %q %q %q %q %q", v.Kind, v.Text, v.Source.Env, v.Source.File, v.Source.Command, v.Items)
	if v.Hidden != "" { // only then: the other values keep their ID
		c += " " + v.Hidden
	}

	return c
}

// Hidden tells whether the canonical form holds the hash of a hidden literal.
// An ID made from it needs a salt, or a short secret can be guessed from the ID.
func (c Change) Hidden() bool {
	return slices.ContainsFunc(c.Entries, func(e Entry) bool { return e.Value.Hidden != "" || e.Was.Hidden != "" })
}

// Changes lists the changes of the plan since the last start (old; nil: none, so
// everything is new), by section in alphabetical order. The caller resolves
// the "auto" host keys first, so that the user validates the key.
func Changes(s, old *config.Spec, lk *lockfile.Lock) []Change {
	bySection := map[Section]*Change{}

	for _, e := range diff(s, old, lk, nil, "") {
		if e.Mark == Unchanged {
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
