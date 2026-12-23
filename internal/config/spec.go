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
	Env           map[string]Value  `json:"env"`
	Secrets       map[string]Secret `json:"secrets"`
	Mounts        map[string]Volume `json:"mounts"` // by path in the MicroVM
	AllowOutbound Set               `json:"allowOutbound"`
	Strict        *bool             `json:"strict,omitempty"` // nil: auto (see Relaxed)
	Resources     Resources         `json:"resources"`
}

// Sandbox is the MicroVM of the agent: a workload and its image.
type Sandbox struct {
	Workload
	Image Image `json:"image"`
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

// MCPServer is an MCP server that runs in its own MicroVM.
type MCPServer struct {
	Workload
	Image    Image  `json:"image"`
	Port     int    `json:"port"` // 0: stdio
	Path     string `json:"path"`
	Command  string `json:"command"`
	Sessions string `json:"sessions"` // "perClient" or "shared"
}

// Image is a reference to an existing image (Ref), or a Dockerfile, or a
// managed image (Mise, sandbox only). Build is set for the last two.
type Image struct {
	Ref        string
	Dockerfile *Dockerfile
	Mise       *Mise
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
		Mise       *Mise       `json:"mise"`
	}
	if err := json.Unmarshal(raw.From, &f); err != nil {
		return err
	}

	i.Dockerfile, i.Mise = f.Dockerfile, f.Mise

	return nil
}

// MarshalJSON writes the form that UnmarshalJSON reads.
func (i Image) MarshalJSON() ([]byte, error) {
	var from any = i.Ref
	switch {
	case i.Dockerfile != nil:
		from = map[string]any{"dockerfile": i.Dockerfile}
	case i.Mise != nil:
		from = map[string]any{"mise": i.Mise}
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

// Mise is the managed image.
type Mise struct {
	Harness         Harnesses `json:"harness"`
	Shell           string    `json:"shell"`
	ContainerEngine *struct {
		Docker *struct{} `json:"docker"`
		Podman *struct{} `json:"podman"`
	} `json:"containerEngine"`
	Tools    map[string]string `json:"tools"`
	Packages Set               `json:"packages"`
	Aliases  map[string]string `json:"aliases"`
	Dotfiles *struct {
		Repository string `json:"repository"`
		Ref        string `json:"ref"`
	} `json:"dotfiles"`
	KnownHosts map[string]string `json:"knownHosts"` // domain -> "auto" or a public key
	Git        *struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		Sign  *Value `json:"sign"`
	} `json:"git"`
}

// Set is a set of strings, sorted. JSON writes it as an object of true values
// ({"claude": true}). A set that is present and empty ({}) is not nil: for
// "allowOutbound" of a build, it means "closed", and a nil set means "open".
type Set []string

// Harnesses are the names of the harnesses to install.
type Harnesses = Set

// UnmarshalJSON reads the set.
func (h *Set) UnmarshalJSON(b []byte) error {
	var set map[string]bool
	if err := json.Unmarshal(b, &set); err != nil {
		return err
	}

	*h = nil
	if set != nil {
		*h = Set{} // present, maybe empty
	}

	for n, on := range set {
		if on {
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

	s.rebase(dir)
	b, err := json.Marshal(&s)

	return &s, b, err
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

	for k, m := range s.Toolset.MCP.Servers {
		m.Image.rebase(abs)
		m.rebase(abs)
		s.Toolset.MCP.Servers[k] = m
	}

	for k, r := range s.Toolset.Registries {
		r.Password.From.File = abs(r.Password.From.File)
		s.Toolset.Registries[k] = r
	}
}

// rebase makes the paths of the signing key and of the Dockerfile absolute
// with abs (a build secret is an "env" source only). The context is the folder of the Dockerfile
// when it is not set.
func (i *Image) rebase(abs func(string) string) {
	if m := i.Mise; m != nil && m.Git != nil && m.Git.Sign != nil && m.Git.Sign.From != nil {
		m.Git.Sign.From.File = abs(m.Git.Sign.From.File)
	}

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

// Allow is the union of the root and sandbox outbound rules.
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
		Volumes   map[string]Volume
		Relaxed   bool `json:",omitempty"` // the strict mode of msb is off: a sandbox keeps the mode of its creation
	}{s.Sandbox.Image, s.Sandbox.Resources, s.Sandbox.Mounts, s.Sandbox.Env, s.Sandbox.Secrets, s.Allow(), s.Volumes,
		Relaxed(s.Allow(), s.Sandbox.Strict)})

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
