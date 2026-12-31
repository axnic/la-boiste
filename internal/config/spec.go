package config

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
)

// Spec is the validated configuration, as Go values. Its JSON form is the
// frozen copy that `start` saves and the daemon reads. It holds no secret
// value, only the names of the sources.
type Spec struct {
	Name          string            `json:"name"`
	AllowOutbound Set               `json:"allowOutbound"`
	Volumes       map[string]Volume `json:"volumes"`
	Sandbox       Sandbox           `json:"sandbox"`
	Toolset       Toolset           `json:"toolset"`
}

// Workload is what the sandbox and an MCP server have in common.
type Workload struct {
	Env                 map[string]Value  `json:"env"`
	Secrets             map[string]Secret `json:"secrets"`
	Mounts              map[string]Volume `json:"mounts"` // by path in the MicroVM
	AllowOutbound       Set               `json:"allowOutbound"`
	DenyOutbound        Set               `json:"denyOutbound,omitempty"`        // rules at false: they win over the allowed ones
	Profiles            Set               `json:"profiles,omitempty"`            // "public", "private": groups of addresses that are open
	Strict              *bool             `json:"strict,omitempty"`              // nil: auto (see Relaxed)
	AllowPrivateDomains bool              `json:"allowPrivateDomains,omitempty"` // a declared name can have a private address
	Resources           Resources         `json:"resources"`
}

// Sandbox is the MicroVM of the agent: a workload and its image, and what the
// CLI writes and runs in it at each start. The CLI does not know what the image
// holds: a library (la-boiste.dev/boiste/mise) fills these fields.
type Sandbox struct {
	Workload
	Image           Image                    `json:"image"`
	User            *User                    `json:"user,omitempty"` // nil: see Account and Login
	KnownHosts      map[string]string        `json:"knownHosts"`     // domain -> "auto" or a public key
	Files           map[string]GuestFile     `json:"files"`          // by path in the MicroVM
	SSHAgent        *SSHAgent                `json:"sshAgent"`
	ContainerEngine string                   `json:"containerEngine"` // "", "docker" or "podman"
	Provision       map[string]ProvisionStep `json:"provision"`       // by name: run in the order of the names
	// Reminders is what a person has to do, by name.
	Reminders map[string]Reminder `json:"reminders,omitempty"`
}

// Reminder is something that start tells a person to do: while its check fails
// in the sandbox, or one time.
type Reminder struct {
	Title string `json:"title"`
	On    struct {
		Check      string `json:"check,omitempty"`
		FirstStart bool   `json:"firstStart,omitempty"`
	} `json:"on"`
	Message string `json:"message"`
}

// GuestFile is a file that the CLI writes in the MicroVM at each start.
// "{{name}}" in Content is replaced by the value Values[name], read on the Host.
type GuestFile struct {
	Content string           `json:"content"`
	Values  map[string]Value `json:"values"`
	Mode    string           `json:"mode"`
}

// SSHAgent is the key that the Host SSH agent signs with, for the MicroVM.
type SSHAgent struct {
	Key Value `json:"key"`
}

// ProvisionStep is a shell command that runs as root in the MicroVM at each
// start. Optional: a failure is a warning.
type ProvisionStep struct {
	Run      string `json:"run"`
	Optional bool   `json:"optional"`
}

// Resources is the size of a MicroVM. Memory and Disk are sizes like "512M".
type Resources struct {
	CPUs   int    `json:"cpus"`
	Memory string `json:"memory"`
	Disk   string `json:"disk"`
}

// Toolset is what the agent uses from outside of its machine.
type Toolset struct {
	Registries map[string]Registry `json:"registries"` // key: registry host
	MCP        struct {
		AllowOutbound Set                  `json:"allowOutbound"`
		Servers       map[string]MCPServer `json:"servers"`
	} `json:"mcp"`
}

// Registry is the access to one container registry, through the proxy of the
// toolset. Push lists the repositories (globs) that the agent may push to.
type Registry struct {
	Username string     `json:"username"`
	Push     Set        `json:"push"`
	Password FromSource `json:"password"`
}

// MCPServer is an MCP server. With an image, it runs in its own MicroVM.
// Without one, Command runs on the Host (see Host).
type MCPServer struct {
	Workload
	Image     Image  `json:"image"`
	Transport string `json:"transport"` // "stdio" or "streamable-http"
	Port      int    `json:"port"`      // 0: stdio
	Path      string `json:"path"`
	Command   string `json:"command"`
	Dir       string `json:"dir,omitempty"` // Host servers: the folder of the file, where Command runs
}

// HTTP reports a server with the streamable-http transport: it has a port.
func (m MCPServer) HTTP() bool { return m.Port != 0 }

// Host reports a server that runs on the Host: it has no image.
func (m MCPServer) Host() bool { return m.Image.Ref == "" && m.Image.Dockerfile == nil }

// Image is a reference to an existing image (Ref), or a Dockerfile to build.
// Build is set for a Dockerfile. The CLI builds a Dockerfile with its build
// rules and nothing else: it does not know what the image holds.
type Image struct {
	Ref        string
	Dockerfile *Dockerfile
	Build      *Build
}

// UnmarshalJSON reads {"from": <ref or object>, "build": ...}.
func (i *Image) UnmarshalJSON(b []byte) error {
	var raw struct {
		From  json.RawMessage `json:"from"`
		Build *Build          `json:"build"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}

	i.Build = raw.Build
	if err := json.Unmarshal(raw.From, &i.Ref); err == nil {
		return nil
	}

	var f struct {
		Dockerfile *Dockerfile `json:"dockerfile"`
	}
	if err := json.Unmarshal(raw.From, &f); err != nil {
		return err
	}

	i.Dockerfile = f.Dockerfile

	return nil
}

// MarshalJSON writes the form that UnmarshalJSON reads.
func (i Image) MarshalJSON() ([]byte, error) {
	var from any = i.Ref
	if i.Dockerfile != nil {
		from = map[string]any{"dockerfile": i.Dockerfile}
	}

	return json.Marshal(map[string]any{"from": from, "build": i.Build})
}

// Dockerfile is a Dockerfile to build: Path or Inline. Paths are made absolute by Load (the folder of
// the configuration file).
type Dockerfile struct {
	Path    string            `json:"path"`
	Inline  string            `json:"inline"`
	Context string            `json:"context"`
	Target  string            `json:"target"`
	Args    map[string]string `json:"args"`
}

// Build is the MicroVM that builds an image: its size, its network and the
// secrets that the build can read.
type Build struct {
	Resources     Resources             `json:"resources"`
	AllowOutbound Set                   `json:"allowOutbound"`
	Secrets       map[string]FromSource `json:"secrets"`
}

// profilePrefix starts the key of an outbound set that opens a profile (a group
// of addresses: "@public", "@private"): it is not a rule.
const profilePrefix = "@"

// Set is a set of strings, sorted. JSON writes it as an object of true values
// ({"claude": true}). A set that is present and empty ({}) is not nil: for
// "allowOutbound" of a build, it means "closed", and a nil set means "open".
type Set []string

// UnmarshalJSON reads the set.
func (h *Set) UnmarshalJSON(b []byte) error {
	// A value is a bool, or null; a key "@public" or "@private" is not a
	// rule (resolveOutbound reads them).
	var set map[string]json.RawMessage
	if err := json.Unmarshal(b, &set); err != nil {
		return err
	}

	*h = nil
	if set != nil {
		*h = Set{} // present, maybe empty
	}

	for n, raw := range set {
		var on bool
		if !strings.HasPrefix(n, profilePrefix) && json.Unmarshal(raw, &on) == nil && on {
			*h = append(*h, n)
		}
	}

	slices.Sort(*h)

	return nil
}

// MarshalJSON writes the set that UnmarshalJSON reads (null when nil).
func (h Set) MarshalJSON() ([]byte, error) {
	if h == nil {
		return []byte("null"), nil
	}

	set := make(map[string]bool, len(h))
	for _, n := range h {
		set[n] = true
	}

	return json.Marshal(set)
}

// Volume is a declared volume, or a mount: "dir", "disk", or "file" (Path).
type Volume struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Size string `json:"size"`
	Mode string `json:"mode"`
	Path string `json:"path"` // file mounts: the Host file
}

// Source is where a value comes from on the Host. One field is set.
type Source struct {
	Env     string `json:"env,omitempty"`
	Command string `json:"command,omitempty"`
	File    string `json:"file,omitempty"`
}

// FromSource is a value read from a Source.
type FromSource struct {
	From Source `json:"from"`
}

// Value is a literal string, or a read from a Source.
type Value struct {
	Literal string
	From    *Source
}

// UnmarshalJSON reads a string, or {"from": <source>}.
func (v *Value) UnmarshalJSON(b []byte) error {
	if err := json.Unmarshal(b, &v.Literal); err == nil {
		return nil
	}

	var f struct {
		From Source `json:"from"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return err
	}

	v.From = &f.From

	return nil
}

// MarshalJSON writes the form that UnmarshalJSON reads.
func (v Value) MarshalJSON() ([]byte, error) {
	if v.From != nil {
		return json.Marshal(map[string]any{"from": v.From})
	}

	return json.Marshal(v.Literal)
}

// Secret is a msb secret: the MicroVM holds a placeholder, and only the SendTo
// hosts receive the value.
type Secret struct {
	From   Source `json:"from"`
	SendTo Set    `json:"sendTo"`
}

// Runner runs a command of the configuration on the Host and returns its
// output. internal/approval makes the only one: it runs a command only if the
// user approved its exact string. Nil refuses every command.
type Runner func(cmd string) (string, error)

// Read returns the value of a source. A command goes through run.
func (s Source) Read(run Runner) (string, error) {
	switch {
	case s.Env != "":
		v, ok := os.LookupEnv(s.Env)
		if !ok {
			return "", fmt.Errorf("environment variable %s is not set", s.Env)
		}

		return v, nil
	case s.File != "":
		p, err := HostPath(s.File)
		if err != nil {
			return "", err
		}

		b, err := os.ReadFile(p)

		return strings.TrimRight(string(b), "\r\n"), err
	case s.Command != "":
		if run == nil {
			return "", fmt.Errorf("command not approved: %s", s.Command)
		}

		return run(s.Command)
	}

	return "", fmt.Errorf("empty source")
}

// HostPath expands a leading "~/" of a path of the Host to the home folder.
func HostPath(p string) (string, error) {
	if !strings.HasPrefix(p, "~/") {
		return p, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return home + p[1:], nil
}

// ErrHostDir tells that a file mount names a folder of the Host.
var ErrHostDir = errors.New("only a file of the Host can be mounted")

// HostFile returns the real path of the Host file that a file mount binds:
// HostPath, then symlinks resolved (msb refuses a path through a symlink, as
// /var on macOS). A folder, or a symlink to a folder, gives ErrHostDir.
func HostFile(p string) (string, error) {
	abs, err := HostPath(p)
	if err != nil {
		return "", err
	}

	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}

	if fi, err := os.Stat(resolved); err == nil && fi.IsDir() {
		return "", fmt.Errorf("%s is a directory; %w", p, ErrHostDir)
	}

	return resolved, nil
}

// Read returns the literal, or reads the source.
func (v Value) Read(run Runner) (string, error) {
	if v.From != nil {
		return v.From.Read(run)
	}

	return v.Literal, nil
}

// ReadEnv reads the values of "env" on the Host. They enter the MicroVM in
// clear, by design.
func (w Workload) ReadEnv(run Runner) (map[string]string, error) {
	out := make(map[string]string, len(w.Env))
	for k, val := range w.Env {
		v, err := val.Read(run)
		if err != nil {
			return nil, fmt.Errorf("env %s: %w", k, err)
		}

		out[k] = v
	}

	return out, nil
}

// Decode turns a validated value into a Spec, and returns its JSON (the
// frozen copy).
func Decode(v cue.Value, dir string) (*Spec, []byte, error) {
	var s Spec
	if err := v.Decode(&s); err != nil {
		return nil, nil, err
	}

	if err := s.resolveOutbound(v); err != nil {
		return nil, nil, err
	}

	s.rebase(dir)
	b, err := json.Marshal(&s)

	return &s, b, err
}

// resolveOutbound gives each machine its effective outbound rules and empties
// the sets of the upper levels. The levels are, from the widest: root, "mcp"
// (MCP servers only), the machine. For a rule (the same key), the level nearest
// to the machine that writes it decides: a machine that writes "h:443": false
// closes what the root opens, and a machine that writes true opens what the
// root closes. A set drops its false entries when it is read, so the levels are
// read again here from the value.
func (s *Spec) resolveOutbound(v cue.Value) error {
	level := func(path ...cue.Selector) (map[string]any, error) {
		set := map[string]any{}

		f := v.LookupPath(cue.MakePath(path...))
		if !f.Exists() {
			return set, nil
		}

		return set, f.Decode(&set)
	}

	root, err := level(cue.Str("allowOutbound"))
	if err != nil {
		return err
	}

	mcp, err := level(cue.Str("toolset"), cue.Str("mcp"), cue.Str("allowOutbound"))
	if err != nil {
		return err
	}

	sb, err := level(cue.Str("sandbox"), cue.Str("allowOutbound"))
	if err != nil {
		return err
	}

	apply := func(w *Workload, levels ...map[string]any) {
		w.AllowOutbound, w.DenyOutbound, w.Profiles = effective(levels...)
	}

	apply(&s.Sandbox.Workload, root, sb)

	for n, m := range s.Toolset.MCP.Servers {
		own, err := level(cue.Str("toolset"), cue.Str("mcp"), cue.Str("servers"), cue.Str(n), cue.Str("allowOutbound"))
		if err != nil {
			return err
		}

		if !m.Host() { // the Host filters nothing for a Host server
			apply(&m.Workload, root, mcp, own)
			s.Toolset.MCP.Servers[n] = m
		}
	}

	s.AllowOutbound, s.Toolset.MCP.AllowOutbound = nil, nil

	return nil
}

// effective reads the levels, from the widest. A rule is what the last level
// that writes it says: true allows, false denies, null erases what the wider
// levels say. A key "@public" or "@private" follows the same rule for a group
// of addresses. The three results are sorted.
func effective(levels ...map[string]any) (allow, deny, profiles Set) {
	last := map[string]bool{}
	prof := map[string]bool{}

	for _, l := range levels {
		for r, val := range l {
			set := last
			if g, ok := strings.CutPrefix(r, profilePrefix); ok {
				set, r = prof, g
			}

			if on, ok := val.(bool); ok {
				set[r] = on
			} else if val == nil {
				delete(set, r)
			}
		}
	}

	for r, on := range last {
		if on {
			allow = append(allow, r)
		} else {
			deny = append(deny, r)
		}
	}

	for g, on := range prof {
		if on {
			profiles = append(profiles, g)
		}
	}

	slices.Sort(allow)
	slices.Sort(deny)
	slices.Sort(profiles)

	return allow, deny, profiles
}

// rebase makes the paths of the file absolute: they start at its folder.
// This includes the mounts, the Dockerfiles and the "file" sources.
// A "~/" path stays: Source.Read expands it.
func (s *Spec) rebase(dir string) {
	abs := func(p string) string {
		if p == "" || strings.HasPrefix(p, "~/") || filepath.IsAbs(p) {
			return p
		}

		return filepath.Join(dir, p)
	}

	// Sandbox.rebase and MCPServer.rebase are Workload.rebase: the mounts and the sources.
	s.Sandbox.Image.rebase(abs)
	s.Sandbox.rebase(abs)
	s.Sandbox.rebaseSources(abs)

	for k, m := range s.Toolset.MCP.Servers {
		m.Image.rebase(abs)
		m.rebase(abs)

		if m.Host() {
			m.Dir = dir
		}

		s.Toolset.MCP.Servers[k] = m
	}

	for k, r := range s.Toolset.Registries {
		r.Password.From.File = abs(r.Password.From.File)
		s.Toolset.Registries[k] = r
	}
}

// rebaseSources makes the paths of the "file" sources of the files and of the
// SSH agent key absolute with abs.
func (s *Sandbox) rebaseSources(abs func(string) string) {
	if a := s.SSHAgent; a != nil && a.Key.From != nil {
		a.Key.From.File = abs(a.Key.From.File)
	}

	for p, f := range s.Files {
		for n, v := range f.Values {
			if v.From != nil {
				v.From.File = abs(v.From.File)
				f.Values[n] = v
			}
		}

		s.Files[p] = f
	}
}

// rebase makes the paths of the Dockerfile absolute with abs (a build secret
// is an "env" source only). The context is the folder of the Dockerfile
// when it is not set.
func (i *Image) rebase(abs func(string) string) {
	d := i.Dockerfile
	if d == nil {
		return
	}

	d.Path, d.Context = abs(d.Path), abs(d.Context)
	if d.Path != "" && d.Context == "" {
		d.Context = filepath.Dir(d.Path)
	}
}

// rebase makes the paths of the file mounts and of the "file" sources of env
// and secrets absolute with abs.
func (w *Workload) rebase(abs func(string) string) {
	for k, m := range w.Mounts {
		m.Path = abs(m.Path)
		w.Mounts[k] = m
	}

	for _, v := range w.Env {
		if v.From != nil {
			v.From.File = abs(v.From.File)
		}
	}

	for k, s := range w.Secrets {
		s.From.File = abs(s.From.File)
		w.Secrets[k] = s
	}
}

// ReadFrozen reads the frozen copy of the last start.
func ReadFrozen(path string) (*Spec, []byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}

	var s Spec
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, b, err
	}

	return &s, b, nil
}

// Deny is the denied outbound rules of the sandbox: Decode merged the root in.
func (s *Spec) Deny() []string { return s.Sandbox.DenyOutbound }

// IsPublic reports whether the groups of addresses open the public network
// ("@public").
func IsPublic(profiles []string) bool { return slices.Contains(profiles, "public") }

// Profiles is the groups of addresses that are open for the sandbox.
func (s *Spec) Profiles() []string { return s.Sandbox.Profiles }

// Allow is the outbound rules of the sandbox: Decode merged the root rules in.
func (s *Spec) Allow() []string {
	return append(append([]string{}, s.AllowOutbound...), s.Sandbox.AllowOutbound...)
}

// SandboxHash identifies what msb applies when it creates the sandbox: image,
// resources, mounts, env (sources, not values), network, secrets, volumes. The
// daemon stores it at creation; status and start compare it.
func (s *Spec) SandboxHash() string {
	b, _ := json.Marshal(struct {
		Image     Image
		Resources Resources
		Mounts    map[string]Volume
		Env       map[string]Value
		Secrets   map[string]Secret
		Allow     []string
		Deny      []string
		Profiles  []string
		Volumes   map[string]Volume
		Relaxed   bool `json:",omitempty"` // the strict mode of msb is off: a sandbox keeps the mode of its creation
		// Not set in the hash when it is off: the sandboxes that exist stay valid.
		AllowPrivateDomains bool  `json:",omitempty"`
		User                *User `json:",omitempty"`
	}{s.Sandbox.Image, s.Sandbox.Resources, s.Sandbox.Mounts, s.Sandbox.Env, s.Sandbox.Secrets, s.Allow(), s.Deny(), s.Profiles(), s.Volumes,
		Relaxed(s.Allow(), s.Sandbox.Strict), s.Sandbox.AllowPrivateDomains, s.Sandbox.User})

	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// Signature identifies everything that defines the server: it changes when a
// field of the server changes, and only then.
func (m MCPServer) Signature() string {
	b, _ := json.Marshal(m)

	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// MiB converts a size like "512M" or "3G".
func MiB(size string) (uint32, error) {
	n, err := strconv.ParseUint(strings.TrimRight(size, "MG"), 10, 32)
	if err != nil || size == "" {
		return 0, fmt.Errorf("bad size %q", size)
	}

	if strings.HasSuffix(size, "G") {
		n *= 1024
	}

	return uint32(n), nil
}
