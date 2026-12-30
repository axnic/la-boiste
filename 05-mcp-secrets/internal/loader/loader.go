// Package loader reads the mcp block of a template (CUE), checks it against an
// embedded part of the project schema, maps it to microsandbox SDK options and
// prints a plan. The plan never holds a secret value.
package loader

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	ms "github.com/superradcompany/microsandbox/sdk/go"
)

//go:embed schema.cue
var schemaSrc string

// MCP is one mcp block, decoded.
type MCP struct {
	Image struct {
		Dockerfile struct {
			Inline string `json:"inline"`
		} `json:"dockerfile"`
	} `json:"image"`
	Port    int               `json:"port"`
	Path    string            `json:"path"`
	Network *Network          `json:"network"`
	Secrets map[string]Secret `json:"secrets"`
	Volumes map[string]Mount  `json:"volumes"`
}

type Network struct {
	Allow map[string]bool `json:"allow"`
	Rules []struct {
		Action      string   `json:"action"`
		Direction   string   `json:"direction"`
		Destination string   `json:"destination"`
		Protocols   []string `json:"protocols"`
		Ports       []string `json:"ports"`
	} `json:"rules"`
	TLS *struct {
		VerifyUpstream   *bool    `json:"verifyUpstream"`
		InterceptedPorts []int    `json:"interceptedPorts"`
		UpstreamCACerts  []string `json:"upstreamCaCerts"`
	} `json:"tls"`
}

type Secret struct {
	From struct {
		Env     string   `json:"env"`
		Command []string `json:"command"`
		Store   string   `json:"store"`
	} `json:"from"`
	Allow              []string `json:"allow"`
	Passthrough        []string `json:"passthrough"`
	Placeholder        string   `json:"placeholder"`
	RequireTLSIdentity *bool    `json:"requireTlsIdentity"`
	Substitute         *struct {
		Headers      *bool    `json:"headers"`
		HeaderFields []string `json:"headerFields"`
		Query        bool     `json:"query"`
		Body         bool     `json:"body"`
	} `json:"substitute"`
	OnViolation string `json:"onViolation"`
}

type Mount struct {
	Bind     string `json:"bind"`
	Readonly bool   `json:"readonly"`
	Owner    *struct {
		UID uint32 `json:"uid"`
		GID uint32 `json:"gid"`
	} `json:"owner"`
	HostPermissions string `json:"hostPermissions"`
}

// Parse unifies the sources (a template, then overlays with the values known
// at run time), checks them against the schema and returns the mcp blocks.
func Parse(name string, srcs ...[]byte) (map[string]MCP, error) {
	ctx := cuecontext.New()
	v := ctx.CompileString(schemaSrc, cue.Filename("schema.cue"))
	if err := v.Err(); err != nil {
		return nil, fmt.Errorf("embedded schema: %w", err)
	}
	for i, s := range srcs {
		u := ctx.CompileBytes(s, cue.Filename(fmt.Sprintf("%s#%d", name, i)))
		if err := u.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		v = v.Unify(u)
	}
	if err := v.Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var t struct {
		MCP map[string]MCP `json:"mcp"`
	}
	if err := v.Decode(&t); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return t.MCP, nil
}

// ImageRef returns the image of a dockerfile with one FROM line. This
// experiment does not build images (experiment 02 does).
func (m MCP) ImageRef() (string, error) {
	f := strings.Fields(strings.TrimSpace(m.Image.Dockerfile.Inline))
	if len(f) != 2 || !strings.EqualFold(f[0], "FROM") {
		return "", fmt.Errorf("image: only a dockerfile with one FROM line is supported here")
	}
	return f[1], nil
}

// NetworkConfig maps the network block. Egress is denied by default.
func (m MCP) NetworkConfig() *ms.NetworkConfig {
	cfg := &ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny}
	n := m.Network
	if n == nil {
		return cfg
	}
	// No AllowDNS rule: without it, the DNS proxy of microsandbox answers
	// and forwards only the names of the domain rules (T8). With it, every
	// name goes to the upstream resolver, a DNS exfiltration path.
	for _, d := range sortedKeys(n.Allow) {
		if n.Allow[d] {
			cfg.Rules = append(cfg.Rules, ms.PolicyRule{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: d})
		}
	}
	for _, r := range n.Rules {
		pr := ms.PolicyRule{Action: ms.PolicyAction(r.Action), Direction: ms.PolicyDirection(r.Direction), Destination: r.Destination, Ports: r.Ports}
		if pr.Direction == "" {
			pr.Direction = ms.PolicyDirectionEgress
		}
		for _, p := range r.Protocols {
			pr.Protocols = append(pr.Protocols, ms.PolicyProtocol(p))
		}
		cfg.Rules = append(cfg.Rules, pr)
	}
	if t := n.TLS; t != nil {
		tc := &ms.TLSConfig{VerifyUpstream: t.VerifyUpstream, UpstreamCACerts: t.UpstreamCACerts}
		for _, p := range t.InterceptedPorts {
			tc.InterceptedPorts = append(tc.InterceptedPorts, uint16(p))
		}
		cfg.TLS = tc
	}
	return cfg
}

// SandboxOptions maps the secrets and the volumes. getenv gives the secret
// values (os.Getenv in the program).
func (m MCP) SandboxOptions(getenv func(string) string) ([]ms.SandboxOption, error) {
	var opts []ms.SandboxOption
	var entries []ms.SecretEntry
	for _, name := range sortedKeys(m.Secrets) {
		s := m.Secrets[name]
		if s.From.Env == "" {
			return nil, fmt.Errorf("secret %s: only from: env is supported in this experiment", name)
		}
		val := getenv(s.From.Env)
		if val == "" {
			return nil, fmt.Errorf("secret %s: host variable %s is not set", name, s.From.Env)
		}
		o := ms.SecretEnvOptions{Allow: s.Allow, AllowPlaceholderFor: s.Passthrough, Placeholder: s.Placeholder,
			RequireTLSIdentity: s.RequireTLSIdentity, ViolationAction: ms.ViolationAction(s.OnViolation)}
		if sub := s.Substitute; sub != nil {
			o.Substitution = ms.SecretSubstitution{Headers: sub.Headers, HeaderFields: sub.HeaderFields, Query: sub.Query, Body: sub.Body}
		}
		entries = append(entries, ms.Secret.Env(name, val, o))
	}
	if len(entries) > 0 {
		opts = append(opts, ms.WithSecrets(entries...))
	}
	if len(m.Volumes) > 0 {
		mounts := map[string]ms.MountConfig{}
		for guest, v := range m.Volumes {
			mo := ms.MountOptions{Readonly: v.Readonly, HostPermissions: ms.HostPermissions(v.HostPermissions)}
			if v.Owner != nil {
				mo.Owner = &ms.MountOwner{UID: v.Owner.UID, GID: v.Owner.GID}
			}
			mounts[guest] = ms.Mount.Bind(v.Bind, mo)
		}
		opts = append(opts, ms.WithMounts(mounts))
	}
	return opts, nil
}

// Plan lists what the MCP gets: image, port, hosts, secret names (with their
// source and allowed hosts) and mounts. It never holds a secret value.
func (m MCP) Plan(name string) string {
	var b strings.Builder
	img, _ := m.ImageRef()
	fmt.Fprintf(&b, "mcp %s\n  image: %s\n  port: %d%s\n", name, img, m.Port, m.Path)
	if n := m.Network; n != nil {
		for _, d := range sortedKeys(n.Allow) {
			fmt.Fprintf(&b, "  network allow: %s\n", d)
		}
		for _, r := range n.Rules {
			fmt.Fprintf(&b, "  network rule: %s %s ports=%s\n", r.Action, r.Destination, strings.Join(r.Ports, ","))
		}
	}
	if m.Network == nil || len(m.Network.Allow)+len(m.Network.Rules) == 0 {
		b.WriteString("  network: all egress denied\n")
	}
	for _, s := range sortedKeys(m.Secrets) {
		sec := m.Secrets[s]
		v := sec.OnViolation
		if v == "" {
			v = "default"
		}
		fmt.Fprintf(&b, "  secret %s: from env %s, real value to %s, on violation %s\n", s, sec.From.Env, strings.Join(sec.Allow, ","), v)
	}
	for _, g := range sortedKeys(m.Volumes) {
		v := m.Volumes[g]
		ro := "read-write"
		if v.Readonly {
			ro = "read-only"
		}
		fmt.Fprintf(&b, "  mount %s <- %s (%s)\n", g, v.Bind, ro)
	}
	return b.String()
}

func sortedKeys[V any](m map[string]V) []string {
	k := make([]string, 0, len(m))
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}
