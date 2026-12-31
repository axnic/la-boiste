package sandbox

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	pathpkg "path"
	"regexp"
	"slices"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/sh"
)

// RegistryProxy is the registry proxy of the environment, as the container
// engine of the MicroVM reaches it. The proxy is a service of the daemon that
// starts before the first provisioning: Provisioner calls these functions at
// provisioning time, never before.
type RegistryProxy struct {
	// CAPEM is the CA that the engine must trust.
	CAPEM func() []byte
	// URL is the proxy URL of the engine. It holds the token: write it to a
	// 0600 file, never to a log.
	URL func() string
}

// Provisioner makes the MicroVM usable for the agent: the owner of the volumes,
// the container engine behind the registry proxy, the known hosts, the files
// and the commands that the configuration declares. It is the setup step of the
// daemon after each (re)start of the MicroVM, not a service: it has no Host
// socket. It does not know what the image holds: it writes and runs what the
// sandbox declares.
type Provisioner struct {
	spec       *config.Spec
	proxy      *RegistryProxy // nil: no engine wiring
	run        config.Runner  // reads the values of the files
	knownHosts string         // /etc/ssh/ssh_known_hosts, resolved on the Host; "": none
}

// NewProvisioner returns the provisioner. proxy may be nil. knownHosts is the
// content of /etc/ssh/ssh_known_hosts, or "". run reads the values of the files
// that come from a command of the Host.
func NewProvisioner(spec *config.Spec, proxy *RegistryProxy, run config.Runner, knownHosts string) *Provisioner {
	return &Provisioner{spec: spec, proxy: proxy, run: run, knownHosts: knownHosts}
}

// Provision runs the steps in order. Each step checks first: it also repairs a
// MicroVM that the daemon takes back.
func (p *Provisioner) Provision(ctx context.Context, g *Guest) error {
	for _, cmd := range p.chowns() {
		if err := g.Sh(ctx, cmd); err != nil {
			return err
		}
	}

	if p.proxy != nil && p.spec.Sandbox.ContainerEngine != "" {
		if err := p.engine(ctx, g); err != nil {
			return err
		}
	}

	if p.knownHosts != "" {
		if err := p.writeFile(ctx, g, "/etc/ssh/ssh_known_hosts", p.knownHosts, ""); err != nil {
			return err
		}
	}

	if err := p.files(ctx, g); err != nil {
		return err
	}

	return p.steps(ctx, g)
}

// files writes the files of the sandbox, in the order of their paths.
func (p *Provisioner) files(ctx context.Context, g *Guest) error {
	for _, path := range slices.Sorted(maps.Keys(p.spec.Sandbox.Files)) {
		f := p.spec.Sandbox.Files[path]

		content, err := f.Render(p.run)
		if err != nil {
			return fmt.Errorf("file %s: %w", path, err)
		}

		if err := p.writeFile(ctx, g, path, content, f.Mode); err != nil {
			return err
		}
	}

	return nil
}

// DefaultFileMode is the mode of a file with no "mode" field: the only copy of
// the default (the schema has none).
const DefaultFileMode = "0644"

var fileMode = regexp.MustCompile(`^0[0-7]{3}$`)

// writeFile writes a file of the MicroVM, with its folder and its mode. An empty
// mode is DefaultFileMode.
func (p *Provisioner) writeFile(ctx context.Context, g *Guest, path, content, mode string) error {
	if !strings.HasPrefix(path, "/") || strings.Contains(path, "..") {
		return fmt.Errorf("file %q: the path must be absolute, with no \"..\"", path)
	}

	if mode == "" {
		mode = DefaultFileMode
	}

	if !fileMode.MatchString(mode) {
		return fmt.Errorf("file %q: the mode must be 4 octal digits, like 0644", path)
	}

	if err := g.Sh(ctx, mkParents(p.spec.Sandbox.Account(), path)); err != nil {
		return err
	}

	if err := g.WriteFile(ctx, path, []byte(content)); err != nil {
		return err
	}

	return g.Sh(ctx, chmodChown(p.spec.Sandbox.Account(), path, mode))
}

// noUser is a shell test that is true when the image does not have the user: the
// guard of every chown, so an image without that user stays untouched. Use it
// as "noUser || chown ...".
func noUser(u config.User) string { return "! id " + u.Name + " >/dev/null 2>&1" }

// mkParents is the shell command that creates the folders of a file. Under the
// home of the user each folder that it creates goes to them, from the outside
// in: a root-owned ~/.cargo would stop cargo from making ~/.cargo/registry.
// A folder that exists is left as it is.
func mkParents(u config.User, path string) string {
	dir := pathpkg.Dir(path)
	if !u.InHome(path) {
		return "mkdir -p " + sh.Quote(dir)
	}

	var steps []string

	for d := dir; u.InHome(d); d = pathpkg.Dir(d) {
		q := sh.Quote(d)
		steps = append([]string{fmt.Sprintf("{ [ -d %[1]s ] || { mkdir %[1]s && { %[2]s || chown %[3]s %[1]s; }; }; }", q, noUser(u), u.Owner())}, steps...)
	}

	if len(steps) == 0 { // the file is in the home itself
		return "mkdir -p " + sh.Quote(dir)
	}

	return strings.Join(steps, " && ")
}

// chmodChown sets the mode of a file, and gives a file under the home to the
// user (a 0600 file of root would be unreadable for the agent).
func chmodChown(u config.User, path, mode string) string {
	cmd := "chmod " + mode + " " + sh.Quote(path)
	if u.InHome(path) {
		cmd += fmt.Sprintf(" && { %s || chown %s %s; }", noUser(u), u.Owner(), sh.Quote(path))
	}

	return cmd
}

// steps runs the commands of "provision", in the order of their names. A
// failed optional step is a warning.
func (p *Provisioner) steps(ctx context.Context, g *Guest) error {
	for _, name := range slices.Sorted(maps.Keys(p.spec.Sandbox.Provision)) {
		step := p.spec.Sandbox.Provision[name]

		if err := g.Sh(ctx, step.Run); err != nil {
			if !step.Optional {
				return fmt.Errorf("provision %s: %w", name, err)
			}

			slog.Warn("provision step failed", "step", name, "err", err)
		}
	}

	return nil
}

// chowns gives the disk volumes under the home to the user: an ext4
// volume is root-owned, and msb sets the owner of dir volumes only
// (msb.Mount.Owner). The guest check keeps an image without that user
// untouched.
func (p *Provisioner) chowns() []string {
	var out []string

	u := p.spec.Sandbox.Account()

	for path, m := range p.spec.Sandbox.Mounts {
		if m.Kind == "disk" && u.InHome(path) {
			out = append(out, fmt.Sprintf("%s || chown %s %s", noUser(u), u.Owner(), sh.Quote(path)))
		}
	}

	return out
}

// engine wires the container engine that the sandbox declares to the registry
// proxy: the CA of the proxy in the system store, and the proxy URL in the
// configuration of the engine. The "provision" steps start the engine, after
// this one.
func (p *Provisioner) engine(ctx context.Context, g *Guest) error {
	// The container engines trust the CA of the proxy through the system store.
	if err := g.Sh(ctx, "mkdir -p /usr/local/share/ca-certificates"); err != nil {
		return err
	}

	if err := g.WriteFile(ctx, "/usr/local/share/ca-certificates/la-boiste.crt", p.proxy.CAPEM()); err != nil {
		return err
	}

	if err := g.Sh(ctx, CAInstall); err != nil {
		return err
	}

	if p.spec.Sandbox.ContainerEngine == "docker" {
		return p.docker(ctx, g)
	}

	return p.podman(ctx, g)
}

// CAInstall adds the proxy CA to the system bundle once.
const CAInstall = "grep -q 'la-boiste-ca' /etc/ssl/certs/ca-certificates.crt || { echo '# la-boiste-ca'; cat /usr/local/share/ca-certificates/la-boiste.crt; } >> /etc/ssl/certs/ca-certificates.crt"

// dockerConfSteps creates the configuration file of dockerd: 0600, it holds the token.
const dockerConfSteps = "mkdir -p /etc/docker && install -m 600 /dev/null /etc/docker/daemon.json"

func (p *Provisioner) docker(ctx context.Context, g *Guest) error {
	if err := g.Sh(ctx, dockerConfSteps); err != nil {
		return err
	}
	// The URL holds the token: written, never logged.
	return g.WriteFile(ctx, "/etc/docker/daemon.json", DockerDaemonJSON(p.proxy.URL()))
}

// DockerDaemonJSON gives the proxy to dockerd (pulls, pushes and builds of the
// engine itself; containers get no proxy variable without the "default" keys).
func DockerDaemonJSON(proxyURL string) []byte {
	return []byte(fmt.Sprintf(`{"proxies": {"http-proxy": %q, "https-proxy": %q}}`, proxyURL, proxyURL))
}

// podmanConf is the drop-in file of podman, in the home.
const podmanConf = "/.config/containers/containers.conf.d/90-la-boiste.conf"

// podmanConfSteps creates the drop-in file of podman: 0600, owned by the user, it
// holds the token. The "provision" steps of the library prepare the rest of the
// rootless setup.
func podmanConfSteps(u config.User) string {
	owner, group, _ := strings.Cut(u.Owner(), ":")

	return fmt.Sprintf("mkdir -p %[1]s/.config/containers/containers.conf.d && chown -R %[2]s:%[3]s %[1]s/.config && install -m 600 -o %[2]s -g %[3]s /dev/null %[1]s",
		u.Home, owner, group) + podmanConf
}

func (p *Provisioner) podman(ctx context.Context, g *Guest) error {
	u := p.spec.Sandbox.Account()
	if err := g.Sh(ctx, podmanConfSteps(u)); err != nil {
		return err
	}

	return g.WriteFile(ctx, u.Home+podmanConf, PodmanDropIn(p.proxy.URL()))
}

// PodmanDropIn is the containers.conf drop-in: the proxy for podman and
// buildah themselves, hidden from containers and RUN steps. netns = "host":
// the containers use the network of the MicroVM (no slirp4netns, no pasta).
func PodmanDropIn(u string) []byte {
	return []byte(fmt.Sprintf("[engine]\nenv = [%q, %q]\ncgroup_manager = \"cgroupfs\"\nevents_logger = \"file\"\n[containers]\nnetns = \"host\"\nhttp_proxy = false\n", "https_proxy="+u, "HTTPS_PROXY="+u))
}
