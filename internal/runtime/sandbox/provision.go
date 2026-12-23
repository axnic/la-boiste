package sandbox

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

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

// Provisioner makes the MicroVM usable for the agent: the container engine
// behind the registry proxy, the git identity, and the owner of the volumes.
// It is the setup step of the daemon after each (re)start of the MicroVM, not
// a service: it has no Host socket.
type Provisioner struct {
	spec       *config.Spec
	proxy      *RegistryProxy // nil: no engine setup
	signingKey string         // "": no signed commits
}

// NewProvisioner returns the provisioner. proxy may be nil; signingKey is the
// public key that signs the commits (authorized_keys format), or "".
func NewProvisioner(spec *config.Spec, proxy *RegistryProxy, signingKey string) *Provisioner {
	return &Provisioner{spec: spec, proxy: proxy, signingKey: signingKey}
}

// Provision runs the steps in order. Each step checks first: it also repairs a
// MicroVM that the daemon takes back.
func (p *Provisioner) Provision(ctx context.Context, g *Guest) error {
	for _, cmd := range p.chowns() {
		if err := g.Sh(ctx, cmd); err != nil {
			return err
		}
	}

	// A failed import leaves Maven and Gradle without the CA: not worth a
	// MicroVM that does not come up.
	if err := g.Sh(ctx, javaTrust); err != nil {
		slog.Warn("java trust store", "err", err)
	}

	conf, err := p.gitConfig()
	if err != nil {
		return err
	}

	if conf != "" {
		if err := g.WriteFile(ctx, "/etc/gitconfig", []byte(conf)); err != nil {
			return err
		}

		if err := g.Sh(ctx, "chmod 644 /etc/gitconfig"); err != nil {
			return err
		}
	}

	if p.proxy != nil {
		return p.engine(ctx, g)
	}

	return nil
}

// javaTrust imports the CA of the msb network filter into the trust store of
// each JDK that mise installed for agent. The JVM reads no PEM file and no
// variable for this (only a JKS or PKCS12 file), and msb writes the CA when the
// MicroVM boots, so no image step knows it. Without a CA file (open network),
// it does nothing. The alias is replaced, so a restart does not pile up CAs.
const javaTrust = `[ -f /.msb/tls/ca.pem ] || exit 0
for k in /home/agent/.local/share/mise/installs/java/*/lib/security/cacerts; do
  [ -f "$k" ] || continue
  kt=${k%/lib/security/cacerts}/bin/keytool
  "$kt" -delete -alias lb-msb -keystore "$k" -storepass changeit >/dev/null 2>&1
  "$kt" -importcert -noprompt -alias lb-msb -file /.msb/tls/ca.pem -keystore "$k" -storepass changeit >/dev/null || exit 1
done`

// chowns gives the disk volumes under /home/agent to the agent user: an ext4
// volume is root-owned, and msb sets the owner of dir volumes only
// (msb.Mount.Owner). The guest check keeps an image without that user
// untouched.
func (p *Provisioner) chowns() []string {
	var out []string

	for path, m := range p.spec.Sandbox.Mounts {
		if m.Kind == "disk" && config.InAgentHome(path) {
			out = append(out, fmt.Sprintf("! id agent >/dev/null 2>&1 || chown agent:agent %s", sh.Quote(path)))
		}
	}

	return out
}

// gitConfig is /etc/gitconfig: the identity, and the SSH signing key when one
// is declared. "" when there is nothing to write.
func (p *Provisioner) gitConfig() (string, error) {
	m := p.spec.Sandbox.Image.Mise
	if m == nil || m.Git == nil {
		return "", nil
	}

	return GitConfig(m.Git.Name, m.Git.Email, p.signingKey)
}

// GitConfig renders /etc/gitconfig. Values are quoted on one line each: a
// value cannot add a section.
func GitConfig(name, email, key string) (string, error) {
	if strings.ContainsAny(name+email+key, "\r\n\"\\") {
		return "", fmt.Errorf("git: a value holds a newline, a quote or a backslash")
	}

	conf := "[init]\n\tdefaultBranch = main\n[user]\n"
	if name != "" {
		conf += fmt.Sprintf("\tname = \"%s\"\n", name)
	}

	if email != "" {
		conf += fmt.Sprintf("\temail = \"%s\"\n", email)
	}

	if key != "" {
		conf += fmt.Sprintf("\tsigningkey = \"key::%s\"\n[gpg]\n\tformat = ssh\n[commit]\n\tgpgsign = true\n", key)
	}

	return conf, nil
}

// engine detects the container engine of the image and starts it behind the
// proxy. An image without engine is left alone.
func (p *Provisioner) engine(ctx context.Context, g *Guest) error {
	r, err := g.Exec(ctx, "command -v dockerd >/dev/null 2>&1 && echo docker || { command -v podman >/dev/null 2>&1 && id agent >/dev/null 2>&1 && echo podman; }", time.Minute)
	if err != nil {
		return err
	}

	kind := strings.TrimSpace(r.Stdout)
	if kind == "" {
		return nil
	}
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

	switch kind {
	case "docker":
		return p.docker(ctx, g)
	default:
		return p.podman(ctx, g)
	}
}

// CAInstall adds the proxy CA to the system bundle once.
const CAInstall = "grep -q 'la-boiste-ca' /etc/ssl/certs/ca-certificates.crt || { echo '# la-boiste-ca'; cat /usr/local/share/ca-certificates/la-boiste.crt; } >> /etc/ssl/certs/ca-certificates.crt"

// dockerSteps are the commands that start dockerd when it does not answer. A
// declared volume on /var/lib/docker keeps the images; else tmpfs (overlay on
// the overlay root of the MicroVM is refused).
var dockerSteps = []string{
	"mkdir -p /sys/fs/cgroup; grep -q ' /sys/fs/cgroup cgroup2 ' /proc/mounts || mount -t cgroup2 none /sys/fs/cgroup",
	"mkdir -p /var/lib/docker && { grep -q ' /var/lib/docker ' /proc/mounts || mount -t tmpfs -o size=2g tmpfs /var/lib/docker; }",
	// The PID files survive a stop of the MicroVM: dockerd refuses to start when
	// the old PID belongs to another process. /proc, not pgrep: no procps.
	"alive=; for p in /proc/[0-9]*/comm; do [ \"$(cat $p 2>/dev/null)\" = dockerd ] && alive=1; done; [ -n \"$alive\" ] || { rm -f /var/run/docker.pid /var/run/docker/containerd/containerd.pid; (dockerd > /var/log/dockerd.log 2>&1 &); }",
}

func (p *Provisioner) docker(ctx context.Context, g *Guest) error {
	if r, err := g.Exec(ctx, "docker info >/dev/null 2>&1", 30*time.Second); err == nil && r.Code == 0 {
		return nil
	}

	slog.Info("provision: dockerd")

	if err := g.Sh(ctx, "mkdir -p /etc/docker && install -m 600 /dev/null /etc/docker/daemon.json"); err != nil {
		return err
	}
	// The URL holds the token: written, never logged.
	if err := g.WriteFile(ctx, "/etc/docker/daemon.json", DockerDaemonJSON(p.proxy.URL())); err != nil {
		return err
	}

	for _, c := range dockerSteps {
		if err := g.Sh(ctx, c); err != nil {
			return err
		}
	}

	for start := time.Now(); time.Since(start) < 90*time.Second; time.Sleep(time.Second) {
		if r, err := g.Exec(ctx, "docker info >/dev/null 2>&1", 20*time.Second); err == nil && r.Code == 0 {
			slog.Info("dockerd up", "ms", time.Since(start).Milliseconds())

			return nil
		}
	}

	r, _ := g.Exec(ctx, "tail -n 5 /var/log/dockerd.log", 20*time.Second)

	return fmt.Errorf("dockerd not up: %s", strings.TrimSpace(r.Out()))
}

// DockerDaemonJSON gives the proxy to dockerd (pulls, pushes and builds of the
// engine itself; containers get no proxy variable without the "default" keys).
func DockerDaemonJSON(proxyURL string) []byte {
	return []byte(fmt.Sprintf(`{"proxies": {"http-proxy": %q, "https-proxy": %q}}`, proxyURL, proxyURL))
}

const podmanConf = "/home/agent/.config/containers/containers.conf.d/90-la-boiste.conf"

// podmanSteps prepare rootless podman of agent: runtime dir, storage and
// /var/tmp on tmpfs (the overlay root of the MicroVM refuses overlay), the
// runtime dir on tmpfs (the root persists across stop/start, so a stale boot
// ID in /run/user would make podman refuse to run), and the
// drop-in file (0600, owner agent: it holds the token).
const podmanSteps = "{ grep -q ' /var/tmp ' /proc/mounts || mount -t tmpfs -o size=1g,mode=1777 tmpfs /var/tmp; } && u=$(id -u agent) && " +
	"mkdir -p /sys/fs/cgroup /run/user/$u /home/agent/.local/share/containers /home/agent/.config/containers/containers.conf.d && " +
	"{ grep -q ' /sys/fs/cgroup cgroup2 ' /proc/mounts || mount -t cgroup2 none /sys/fs/cgroup; } && " +
	"{ grep -q \" /run/user/$u \" /proc/mounts || mount -t tmpfs -o size=64m,mode=700,uid=$u,gid=$(id -g agent) tmpfs /run/user/$u; } && " +
	"{ grep -q ' /home/agent/.local/share/containers ' /proc/mounts || mount -t tmpfs -o size=2g,mode=700,uid=$u,gid=$(id -g agent) tmpfs /home/agent/.local/share/containers; } && " +
	"chown -R agent:agent /home/agent/.local /home/agent/.config && install -m 600 -o agent -g agent /dev/null " + podmanConf

func (p *Provisioner) podman(ctx context.Context, g *Guest) error {
	if err := g.Sh(ctx, podmanSteps); err != nil {
		return err
	}

	return g.WriteFile(ctx, podmanConf, PodmanDropIn(p.proxy.URL()))
}

// PodmanDropIn is the containers.conf drop-in: the proxy for podman and
// buildah themselves, hidden from containers and RUN steps. netns = "host":
// the containers use the network of the MicroVM (no slirp4netns, no pasta).
func PodmanDropIn(u string) []byte {
	return []byte(fmt.Sprintf("[engine]\nenv = [%q, %q]\ncgroup_manager = \"cgroupfs\"\nevents_logger = \"file\"\n[containers]\nnetns = \"host\"\nhttp_proxy = false\n", "https_proxy="+u, "HTTPS_PROXY="+u))
}
