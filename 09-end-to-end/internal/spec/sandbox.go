package spec

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cerrors "cuelang.org/go/cue/errors"
	"golang.org/x/crypto/ssh"
)

// Sandbox is the whole template of experiment 09: the image, the volumes and
// the runtime blocks. It holds no secret value: a secret names its source.
type Sandbox struct {
	Image     *Image
	Volumes   map[string]Volume
	Resources struct {
		CPUs   int    `json:"cpus"`
		Memory string `json:"memory"`
	} `json:"resources"`
	SSH struct {
		Agent struct {
			Allow []string `json:"allow"`
		} `json:"agent"`
	} `json:"ssh"`
	Git *struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		Sign  bool   `json:"sign"`
	} `json:"git"`
	Network struct {
		Allow map[string]bool `json:"allow"`
	} `json:"network"`
	MCP map[string]MCP `json:"mcp"`
}

// MCP is one MCP server of the template (experiment 05, reduced).
type MCP struct {
	Image struct {
		Dockerfile struct {
			Inline string `json:"inline"`
		} `json:"dockerfile"`
	} `json:"image"`
	Port    int    `json:"port"`
	Path    string `json:"path"`
	Network struct {
		Allow map[string]bool `json:"allow"`
	} `json:"network"`
	Secrets map[string]struct {
		From struct {
			Env string `json:"env"`
		} `json:"from"`
		Allow []string `json:"allow"`
	} `json:"secrets"`
}

// MemoryMiB is resources.memory in MiB (0: not set).
func (s *Sandbox) MemoryMiB() uint32 { return Volume{Size: s.Resources.Memory}.SizeMiB() }

// Domains are the allowed domains of the VM, sorted.
func (s *Sandbox) Domains() []string { return allowed(s.Network.Allow) }

// ImageRef is the image of an MCP: a dockerfile with one FROM line only.
func (m MCP) ImageRef() (string, error) {
	f := strings.Fields(strings.TrimSpace(m.Image.Dockerfile.Inline))
	if len(f) != 2 || !strings.EqualFold(f[0], "FROM") {
		return "", errors.New("mcp image: only a dockerfile with one FROM line is supported here")
	}
	return f[1], nil
}

// unsafeGit reports a git value that could break /etc/gitconfig.
func unsafeGit(v string) bool {
	return strings.ContainsFunc(v, func(r rune) bool { return r < 0x20 || r == 0x7f || r == '"' || r == '\\' })
}

func allowed(m map[string]bool) []string {
	var out []string
	for d, ok := range m {
		if ok {
			out = append(out, d)
		}
	}
	slices.Sort(out)
	return out
}

// ParseSandbox compiles the schema with the sources, validates the whole
// template and decodes it.
func ParseSandbox(srcs ...string) (*Sandbox, error) {
	img, err := Parse(srcs...)
	if err != nil {
		return nil, err
	}
	vols, err := ParseVolumes(srcs...)
	if err != nil {
		return nil, err
	}
	ctx := cuecontext.New()
	v := ctx.CompileString(schema, cue.Filename("schema.cue"))
	for i, s := range srcs {
		v = v.Unify(ctx.CompileString(s, cue.Filename(fmt.Sprintf("src%d.cue", i))))
	}
	if err := v.Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("cue: %s", cerrors.Details(err, nil))
	}
	s := &Sandbox{}
	for _, f := range []struct {
		path string
		dst  any
	}{{"resources", &s.Resources}, {"ssh", &s.SSH}, {"git", &s.Git}, {"network", &s.Network}, {"mcp", &s.MCP}} {
		if x := v.LookupPath(cue.ParsePath(f.path)); x.Exists() {
			if err := x.Decode(f.dst); err != nil {
				return nil, fmt.Errorf("%s: %w", f.path, err)
			}
		}
	}
	s.Image, s.Volumes = img, vols
	if s.Git != nil && s.Git.Sign && len(s.SSH.Agent.Allow) == 0 {
		return nil, errors.New("git.sign needs a key in ssh.agent.allow")
	}
	// The git values go to /etc/gitconfig of the VM: one line each, no quote.
	if g := s.Git; g != nil && (unsafeGit(g.Name) || unsafeGit(g.Email)) {
		return nil, errors.New("git.name and git.email: no control character, no \" and no \\")
	}
	for i, k := range s.SSH.Agent.Allow {
		if _, _, _, _, err := ssh.ParseAuthorizedKey([]byte(k)); err != nil || strings.ContainsAny(k, "\r\n") {
			return nil, fmt.Errorf("ssh.agent.allow[%d]: not one authorized_keys line", i)
		}
	}
	for n, m := range s.MCP {
		if _, err := m.ImageRef(); err != nil {
			return nil, fmt.Errorf("mcp %s: %w", n, err)
		}
	}
	return s, nil
}

// Plan lists what the sandbox gets. It never holds a secret value: a secret
// shows its name and its source only.
func (s *Sandbox) Plan() string {
	var b strings.Builder
	fmt.Fprintf(&b, "resources: cpus=%d memory=%s\n", s.Resources.CPUs, s.Resources.Memory)
	for _, p := range sortedKeys(s.Volumes) {
		v := s.Volumes[p]
		name := v.Named
		if v.Owned {
			name = "(owned: removed with the sandbox)"
		}
		fmt.Fprintf(&b, "volume %s: %s kind=%s size=%s (kept at rebuild)\n", p, name, v.Kind, v.Size)
	}
	for _, d := range s.Domains() {
		fmt.Fprintf(&b, "network allow: %s\n", d)
	}
	for _, k := range s.SSH.Agent.Allow {
		f := strings.Fields(k)
		fmt.Fprintf(&b, "ssh agent key: %s ...%s\n", f[0], f[1][max(0, len(f[1])-8):])
	}
	if g := s.Git; g != nil {
		fmt.Fprintf(&b, "git: name=%q email=%q sign=%v\n", g.Name, g.Email, g.Sign)
	}
	for _, n := range sortedKeys(s.MCP) {
		m := s.MCP[n]
		img, _ := m.ImageRef()
		fmt.Fprintf(&b, "mcp %s: image=%s port=%d%s\n", n, img, m.Port, m.Path)
		for _, d := range allowed(m.Network.Allow) {
			fmt.Fprintf(&b, "  network allow: %s\n", d)
		}
		for _, sn := range sortedKeys(m.Secrets) {
			fmt.Fprintf(&b, "  secret %s: from env %s, real value to %s\n", sn, m.Secrets[sn].From.Env, strings.Join(m.Secrets[sn].Allow, ","))
		}
	}
	return b.String()
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
