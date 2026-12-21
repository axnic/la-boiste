// Package provision makes the MicroVM usable for the agent: the container
// engine behind the registry proxy, the git identity, and the owner of the
// volumes. It is a daemon Service without a host socket.
package provision

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/daemon"
	"la-boiste/internal/registry"
	"la-boiste/internal/sshagent"
	"la-boiste/internal/state"
)

type Service struct {
	spec  *config.Spec
	reg   *registry.Service // nil: no engine setup
	agent *sshagent.Service // nil: no signing key
}

// New returns the service. reg and agent may be nil.
func New(_ state.Dir, spec *config.Spec, reg *registry.Service, agent *sshagent.Service) *Service {
	return &Service{spec: spec, reg: reg, agent: agent}
}

func (s *Service) Name() string { return "provision" }

func (s *Service) Start(context.Context) ([]daemon.Route, error) { return nil, nil }

func (s *Service) Close() {}

// Provision runs the steps in order. Each step checks first: it also repairs a
// MicroVM that the daemon takes back.
func (s *Service) Provision(ctx context.Context, g *daemon.Guest, _ bool) error {
	for _, cmd := range s.chowns() {
		if err := g.Sh(ctx, cmd); err != nil {
			return err
		}
	}
	conf, err := s.gitConfig()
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
	if s.reg != nil {
		return s.engine(ctx, g)
	}
	return nil
}

// chowns gives the disk volumes under /home/agent to the agent user: an ext4
// volume is root-owned, and MountOwner covers dir volumes only (experiment 08).
// The guest check keeps an image without that user untouched.
func (s *Service) chowns() []string {
	var out []string
	for path, m := range s.spec.Sandbox.Mounts {
		if m.Kind == "disk" && InAgentHome(path) {
			out = append(out, fmt.Sprintf("! id agent >/dev/null 2>&1 || chown agent:agent %s", shq(path)))
		}
	}
	return out
}

// InAgentHome tells if a mount path is a directory of the agent user.
func InAgentHome(path string) bool { return strings.HasPrefix(path, "/home/agent/") }

// gitConfig is /etc/gitconfig: the identity, and the SSH signing key when one
// is declared. "" when there is nothing to write.
func (s *Service) gitConfig() (string, error) {
	var g = s.spec.Sandbox.Image.Mise
	if g == nil || g.Git == nil {
		return "", nil
	}
	key := ""
	if s.agent != nil {
		key = s.agent.Key()
	}
	return GitConfig(g.Git.Name, g.Git.Email, key)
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

func shq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// engine detects the container engine of the image and starts it behind the
// proxy. An image without engine is left alone.
func (s *Service) engine(ctx context.Context, g *daemon.Guest) error {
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
	if err := g.WriteFile(ctx, "/usr/local/share/ca-certificates/la-boiste.crt", s.reg.CAPEM()); err != nil {
		return err
	}
	if err := g.Sh(ctx, CAInstall); err != nil {
		return err
	}
	switch kind {
	case "docker":
		return s.docker(ctx, g)
	default:
		return s.podman(ctx, g)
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

func (s *Service) docker(ctx context.Context, g *daemon.Guest) error {
	if r, err := g.Exec(ctx, "docker info >/dev/null 2>&1", 30*time.Second); err == nil && r.Code == 0 {
		return nil
	}
	slog.Info("provision: dockerd")
	if err := g.Sh(ctx, "mkdir -p /etc/docker && install -m 600 /dev/null /etc/docker/daemon.json"); err != nil {
		return err
	}
	// The URL holds the token: written, never logged.
	if err := g.WriteFile(ctx, "/etc/docker/daemon.json", DockerDaemonJSON(s.reg.ProxyURL().Reveal())); err != nil {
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

func (s *Service) podman(ctx context.Context, g *daemon.Guest) error {
	if err := g.Sh(ctx, podmanSteps); err != nil {
		return err
	}
	return g.WriteFile(ctx, podmanConf, PodmanDropIn(s.reg.ProxyURL().Reveal()))
}

// PodmanDropIn is the containers.conf drop-in: the proxy for podman and
// buildah themselves, hidden from containers and RUN steps. netns = "host":
// the containers use the network of the MicroVM (no slirp4netns, no pasta).
func PodmanDropIn(u string) []byte {
	return []byte(fmt.Sprintf("[engine]\nenv = [%q, %q]\ncgroup_manager = \"cgroupfs\"\nevents_logger = \"file\"\n[containers]\nnetns = \"host\"\nhttp_proxy = false\n", "https_proxy="+u, "HTTPS_PROXY="+u))
}
