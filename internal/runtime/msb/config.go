package msb

import (
	"maps"
	"slices"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// Config describes a MicroVM to create. A zero field keeps the default of msb,
// except MaxDuration (see there). Images are always pulled anonymously: a
// private registry goes through the registry proxy, never through msb.
type Config struct {
	Image       string // reference of the image, in a registry or in the store of msb
	MemoryMiB   uint32
	CPUs        uint8
	RootDiskMiB uint32 // a managed root disk of this size; 0: the root of the image
	Network     *Network
	Mounts      map[string]Mount // by path in the MicroVM
	Env         map[string]string
	Secrets     []Secret
	Vsock       []Route
	// Ports publishes guest ports on the Host, by Host port (msb.WithPorts).
	Ports map[uint16]uint16
	// LoopbackPorts publishes guest ports on 127.0.0.1 of the Host, by Host port.
	LoopbackPorts map[uint16]uint16
	Entrypoint    []string // replaces the entrypoint of the image
	// MaxDuration is how long the MicroVM may live. 0: the longest that msb
	// accepts (183 days): la-boiste stops its MicroVMs itself.
	MaxDuration time.Duration
	Replace     bool // remove a sandbox of the same name first
	// Detached keeps the MicroVM running after this process exits.
	Detached bool
}

// Network is the network policy of a MicroVM.
type Network struct {
	// IsOpen allows every outbound connection; the other fields are ignored.
	IsOpen bool
	// Allow lists the only outbound destinations, as "target[:port][/udp]"
	// (see rule). Everything else is denied.
	Allow []string
	// Deny lists destinations that stay closed even when Allow or Profiles opens
	// them (same format as Allow).
	Deny []string
	// Profiles are groups of addresses that are open: "public" or "private".
	Profiles []string
	// TLS intercepts TLS: msb then reads the headers (secrets) and lets HTTPS
	// reach an allowed domain (msb 0.8.5 resets it without interception). nil:
	// no interception.
	TLS *TLS
	// HasDenyResponse answers a refused HTTP request with a JSON body that names
	// the policy (secret_policy_denied...). false: msb resets the connection.
	HasDenyResponse bool
	// IsRelaxed turns off the strict mode of msb: a domain rule then applies to
	// the addresses of the domain for every protocol, not only to a request that
	// carries its name (TLS and HTTP). false: strict.
	IsRelaxed bool
	// HasPrivateDomains lets the DNS proxy answer a private address for the name of
	// a rule. false: the name does not resolve (protection against DNS rebinding).
	HasPrivateDomains bool
}

// TLS configures the TLS interception.
type TLS struct {
	// UpstreamCACerts are extra PEM files that msb trusts for the upstreams.
	UpstreamCACerts []string
	// InterceptedPorts are the ports to intercept; empty: 443.
	InterceptedPorts []uint16
}

// Mount is a mount in the MicroVM: a Host file (Bind) or a named volume that
// msb creates when it is missing.
type Mount struct {
	Bind     string // path of a Host file; "" for a volume
	Volume   string // name of the volume
	IsDisk   bool   // an ext4 disk of SizeMiB; else a directory on the Host
	SizeMiB  uint32
	Readonly bool
	// Owner owns the mount point of a directory volume. nil: root.
	Owner *Owner
}

// Owner is a uid and gid in the MicroVM.
type Owner struct {
	UID, GID uint32
}

// Secret is a secret that msb keeps on the Host. The MicroVM sees Placeholder
// in the variable Name; msb puts Value in the HTTP headers of the requests to
// the SendTo hosts only.
type Secret struct {
	Name   string
	Value  string
	SendTo []string
}

// Placeholder is what the MicroVM sees instead of the value of the secret
// name. The default placeholder of msb holds a "$": a client that encodes it
// as %24 breaks the substitution.
func Placeholder(name string) string { return "LB_PH_" + name }

// Route links a Unix socket of the Host to a vsock port of the MicroVM.
type Route struct {
	HostSocket string
	Port       uint32
}

// rule maps "target[:port][/udp]" to a rule of msb with the action. No port: all
// ports. No "/udp": TCP. msb writes a wildcard as a leading dot:
// "*.example.org" is ".example.org".
func rule(action ms.PolicyAction, r string) ms.PolicyRule {
	p := ms.PolicyRule{
		Action:    action,
		Direction: ms.PolicyDirectionEgress,
		Protocols: []ms.PolicyProtocol{ms.PolicyProtocolTCP},
	}
	if t, ok := strings.CutSuffix(r, "/udp"); ok {
		r, p.Protocols = t, []ms.PolicyProtocol{ms.PolicyProtocolUDP}
	}
	// The target is a domain or an IPv4 with an optional "/prefix": the only
	// colon is the one of the port.
	if i := strings.LastIndex(r, ":"); i >= 0 {
		r, p.Port = r[:i], r[i+1:]
	}

	p.Destination = strings.TrimPrefix(r, "*")

	return p
}

// profile maps a group of addresses ("public" or "private") to the allow rules
// of msb. "public" is every public address and, with the DNS gateway of the
// MicroVM, every name; the local network, loopback, link-local, metadata and
// the Host stay closed. "private" is the local network.
func profile(name string) []ms.PolicyRule {
	allow := func(dest string) ms.PolicyRule {
		return ms.PolicyRule{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: dest}
	}

	if name == "private" {
		return []ms.PolicyRule{allow("private")}
	}

	dns := allow("host")
	dns.Protocols, dns.Port = []ms.PolicyProtocol{ms.PolicyProtocolUDP, ms.PolicyProtocolTCP}, "53"

	return []ms.PolicyRule{dns, allow("public")}
}

// options maps the Config to the options of the SDK.
func (c Config) options() []ms.SandboxOption {
	maxDuration := c.MaxDuration
	if maxDuration == 0 {
		maxDuration = maxLifetime
	}

	o := []ms.SandboxOption{
		ms.WithImage(c.Image),
		ms.WithRegistryAnonymous(),
		ms.WithMaxDuration(maxDuration),
	}
	o = append(o, c.hardwareOptions()...)
	o = append(o, c.ioOptions()...)

	return append(o, c.lifecycleOptions()...)
}

// hardwareOptions sets the memory, the CPUs and the root disk.
func (c Config) hardwareOptions() []ms.SandboxOption {
	var o []ms.SandboxOption
	if c.MemoryMiB > 0 {
		o = append(o, ms.WithMemory(c.MemoryMiB))
	}

	if c.CPUs > 0 {
		o = append(o, ms.WithCPUs(c.CPUs))
	}

	if c.RootDiskMiB > 0 {
		o = append(o, ms.WithRootDisk(ms.RootDisk.Managed(c.RootDiskMiB)))
	}

	return o
}

// ioOptions sets what goes in and out of the MicroVM: the network, the
// mounts, the environment, the secrets, the vsock routes and the ports.
func (c Config) ioOptions() []ms.SandboxOption {
	var o []ms.SandboxOption
	if c.Network != nil {
		o = append(o, ms.WithNetwork(c.Network.config()))
	}

	if len(c.Mounts) > 0 {
		o = append(o, ms.WithMounts(mounts(c.Mounts)))
	}

	if len(c.Env) > 0 {
		o = append(o, ms.WithEnv(c.Env))
	}

	if len(c.Secrets) > 0 {
		o = append(o, ms.WithSecrets(secrets(c.Secrets)...))
	}

	if len(c.Vsock) > 0 {
		o = append(o, ms.WithVsock(vsock(c.Vsock)...))
	}

	if len(c.Ports) > 0 {
		o = append(o, ms.WithPorts(c.Ports))
	}

	if len(c.LoopbackPorts) > 0 {
		o = append(o, ms.WithPortBindings(loopback(c.LoopbackPorts)...))
	}

	return o
}

// lifecycleOptions sets the entrypoint, the removal of a sandbox of the same
// name, and whether the MicroVM outlives this process.
func (c Config) lifecycleOptions() []ms.SandboxOption {
	var o []ms.SandboxOption
	if len(c.Entrypoint) > 0 {
		o = append(o, ms.WithEntrypoint(c.Entrypoint...))
	}

	if c.Replace {
		o = append(o, ms.WithReplace())
	}

	if c.Detached {
		o = append(o, ms.WithDetached())
	}

	return o
}

// config maps the policy to msb. A closed network says the default ingress of
// msb (allow) explicitly.
func (n *Network) config() *ms.NetworkConfig {
	if n.IsOpen {
		return &ms.NetworkConfig{DefaultEgress: ms.PolicyActionAllow}
	}

	// msb protects against DNS rebinding by default; say it, so that a change of
	// its default does not turn it off.
	rebind := !n.HasPrivateDomains

	// The same for a placeholder sent to a host that is not in its sendTo: say
	// the current default of msb, so that a change of it does not weaken it.
	c := &ms.NetworkConfig{
		DNS:                   &ms.DNSConfig{RebindProtection: &rebind},
		DefaultEgress:         ms.PolicyActionDeny,
		DefaultIngress:        ms.PolicyActionAllow,
		DisableStrict:         n.IsRelaxed,
		SecretViolationAction: ms.ViolationActionBlockAndLog,
	}
	// msb applies the first rule that matches: the denied rules come first.
	for _, r := range n.Deny {
		c.Rules = append(c.Rules, rule(ms.PolicyActionDeny, r))
	}

	for _, r := range n.Allow {
		c.Rules = append(c.Rules, rule(ms.PolicyActionAllow, r))
	}

	for _, g := range n.Profiles {
		c.Rules = append(c.Rules, profile(g)...)
	}

	if n.TLS != nil {
		c.TLS = &ms.TLSConfig{UpstreamCACerts: n.TLS.UpstreamCACerts, InterceptedPorts: n.TLS.InterceptedPorts}
	}

	if !n.HasDenyResponse {
		// A nil HTTP config means JSON answers; an empty one turns them off.
		c.HTTP = &ms.HTTPConfig{}
	}

	return c
}

func mounts(m map[string]Mount) map[string]ms.MountConfig {
	out := make(map[string]ms.MountConfig, len(m))
	for path, mnt := range m {
		mo := ms.MountOptions{Readonly: mnt.Readonly}
		if mnt.Bind != "" {
			out[path] = ms.Mount.Bind(mnt.Bind, mo)

			continue
		}

		kind := ms.VolumeKindDir
		if mnt.IsDisk {
			kind = ms.VolumeKindDisk
		}

		if mnt.Owner != nil {
			mo.Owner = &ms.MountOwner{UID: mnt.Owner.UID, GID: mnt.Owner.GID}
		}

		out[path] = ms.Mount.NamedWith(mnt.Volume, mo,
			ms.NamedVolumeOptions{Mode: ms.NamedVolumeEnsureExists, Kind: kind, SizeMiB: mnt.SizeMiB})
	}

	return out
}

func secrets(s []Secret) []ms.SecretEntry {
	out := make([]ms.SecretEntry, 0, len(s))
	for _, sec := range s {
		out = append(out, ms.Secret.Env(sec.Name, sec.Value,
			ms.SecretEnvOptions{Allow: sec.SendTo, Placeholder: Placeholder(sec.Name)}))
	}

	return out
}

func vsock(routes []Route) []ms.VsockRoute {
	out := make([]ms.VsockRoute, 0, len(routes))
	for _, r := range routes {
		out = append(out, ms.VsockRoute{HostSocket: r.HostSocket, Port: r.Port, SocketType: ms.VsockSocketTypeStream})
	}

	return out
}

// loopback binds the ports on 127.0.0.1, in the order of the Host ports.
func loopback(ports map[uint16]uint16) []ms.PortBinding {
	out := make([]ms.PortBinding, 0, len(ports))
	for _, host := range slices.Sorted(maps.Keys(ports)) {
		out = append(out, ms.PortBinding{Bind: "127.0.0.1", HostPort: host, GuestPort: ports[host]})
	}

	return out
}
