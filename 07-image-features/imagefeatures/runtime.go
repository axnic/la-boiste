package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"la-boiste/experimentations/imagefeatures/internal/fakeup"
	"la-boiste/experimentations/imagefeatures/internal/gabarit"
	"la-boiste/experimentations/imagefeatures/internal/gen"
	"la-boiste/experimentations/imagefeatures/internal/proxy"
	"la-boiste/experimentations/imagefeatures/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// hubRef is the only image pulled from Docker Hub (anonymous limit).
const hubRef = "alpine:3.21"

// podmanConf is the drop-in of the agent (rootless podman and buildah). It
// holds the token: written, never logged.
const podmanConf = "/home/agent/.config/containers/containers.conf.d/90-la-boiste.conf"

// rootConf holds the proxy of the root podman service and of buildah as
// root (podman-root sandbox), given by CONTAINERS_CONF_OVERRIDE. Owner root,
// 0600, out of containers.conf.d: the remote client of the agent reads that
// directory and fails on a file it cannot read.
const rootConf = "/etc/la-boiste/podman.conf"

// clientConf is the drop-in of the podman clients in the podman-root
// sandbox (0644, no secret): in remote mode the client sets http_proxy of
// each container, from its own containers.conf.
const clientConf = "/etc/containers/containers.conf.d/90-la-boiste.conf"

// setRootConf writes rootConf and clientConf (hide: http_proxy = false),
// then restarts the service.
func setRootConf(e *experiment.E, env *engineEnv, hide bool) error {
	if err := env.v.WriteFile(bg, rootConf, podmanDropIn(env.p.URL(env.gw).Reveal(), hide)); err != nil {
		return err
	}
	c := ""
	if hide {
		c = "[containers]\nhttp_proxy = false\n"
	}
	if err := env.v.WriteFile(bg, clientConf, []byte(c)); err != nil {
		return err
	}
	return startPodmanService(e, env)
}

// asRootConf runs a root command with rootConf.
func asRootConf(cmd string) string { return "CONTAINERS_CONF_OVERRIDE=" + rootConf + " " + cmd }

// engineEnv is one engine sandbox and its proxy: the runtime setup of
// DESIGN section 6, done by the program (the future runtime).
type engineEnv struct {
	engine string
	v      *vm.VM
	gw     string
	p      *proxy.Proxy
	up     *fakeup.Upstream
	pass   string

	mu  sync.Mutex
	log []string // proxy log lines
}

func (env *engineEnv) close() {
	if env.v != nil {
		env.v.Kill(bg)   //nolint:errcheck // cleanup
		env.v.Delete(bg) //nolint:errcheck // cleanup
	}
	if env.p != nil {
		env.p.Close()
	}
	if env.up != nil {
		env.up.Close()
	}
}

func (env *engineEnv) proxyLog() string {
	env.mu.Lock()
	defer env.mu.Unlock()
	return strings.Join(env.log, "\n")
}

// envFor returns the sandbox of an engine; the first call makes it.
func envFor(e *experiment.E, engine string) (*engineEnv, error) {
	shared.mu.Lock()
	env := shared.envs[engine]
	loaded := shared.loaded[engines[engine]]
	shared.mu.Unlock()
	if env != nil {
		return env, nil
	}
	if !loaded {
		return nil, fmt.Errorf("image %s not loaded: run T2 first", engines[engine])
	}
	env, err := startEnv(e, engine)
	if err != nil {
		if env != nil {
			env.close()
		}
		return nil, err
	}
	shared.mu.Lock()
	if shared.envs == nil {
		shared.envs = map[string]*engineEnv{}
	}
	shared.envs[engine] = env
	shared.mu.Unlock()
	return env, nil
}

func startEnv(e *experiment.E, engine string) (*engineEnv, error) {
	env := &engineEnv{engine: engine, pass: newValue("registry-" + engine)}
	addValue(basic("ci", env.pass))
	env.up = fakeup.New("ci", env.pass)
	if _, err := env.up.Push("team/app", "v1"); err != nil {
		return env, err
	}
	// 1. The proxy: new CA and token, the credential read on the host.
	os.Setenv("LB_IF_PASSWORD", env.pass)
	defer os.Unsetenv("LB_IF_PASSWORD")
	src, err := readCUE("fixture_proxy.cue")
	if err != nil {
		return env, err
	}
	regs, err := gabarit.Parse([]byte(src), "fixture_proxy.cue")
	if err != nil {
		return env, err
	}
	var rs []proxy.Registry
	for _, r := range regs {
		user, read, _ := r.Auth.Credential()
		pw, err := read()
		if err != nil {
			return env, err
		}
		rs = append(rs, proxy.Registry{Host: r.Host, URL: env.up.URL(), Username: user, Password: gabarit.Secret(pw), Push: r.Push})
	}
	env.p, err = proxy.Start(proxy.Config{Registries: rs, Logf: func(f string, a ...any) {
		env.mu.Lock()
		env.log = append(env.log, fmt.Sprintf(f, a...))
		env.mu.Unlock()
	}})
	if err != nil {
		return env, err
	}
	tok := env.p.Token().Reveal()
	addValue(tok)
	addValue(basic(proxy.ProxyUser, tok))
	// 2. The sandbox: only TCP to the proxy port of the host.
	start := time.Now()
	env.v, err = vm.Create(bg, e, vm.Options{Name: "lb-if-" + engine, Image: engines[engine], MemoryMiB: 4096, HostPorts: []int{env.p.Port()}})
	if err != nil {
		return env, err
	}
	if env.gw, err = env.v.Gateway(bg); err != nil {
		return env, err
	}
	// 3. The CA in the system trust store; cgroup v2 for the engines.
	if err := root(e, env, "mkdir -p /usr/local/share/ca-certificates"); err != nil {
		return env, err
	}
	if err := env.v.WriteFile(bg, "/usr/local/share/ca-certificates/la-boiste.crt", env.p.CAPEM()); err != nil {
		return env, err
	}
	if err := root(e, env, "cat /usr/local/share/ca-certificates/la-boiste.crt >> /etc/ssl/certs/ca-certificates.crt && mkdir -p /sys/fs/cgroup && { grep -q ' /sys/fs/cgroup cgroup2 ' /proc/mounts || mount -t cgroup2 none /sys/fs/cgroup; }"); err != nil {
		return env, err
	}
	pu := env.p.URL(env.gw).Reveal() // holds the token: written, never logged
	switch engine {
	case "docker":
		// 4. daemon.json (root, 0600), storage on tmpfs (overlay on the
		// overlay root of the VM is refused), then the daemons.
		if err := root(e, env, "mkdir -p /etc/docker && install -m 600 /dev/null /etc/docker/daemon.json"); err != nil {
			return env, err
		}
		if err := env.v.WriteFile(bg, "/etc/docker/daemon.json", []byte(fmt.Sprintf(`{"proxies": {"http-proxy": %q, "https-proxy": %q}}`, pu, pu))); err != nil {
			return env, err
		}
		if err := root(e, env, "for d in /var/lib/docker /var/lib/containerd; do mkdir -p $d && { grep -q \" $d \" /proc/mounts || mount -t tmpfs -o size=2g tmpfs $d; }; done && (dockerd > /var/log/dockerd.log 2>&1 &)"); err != nil {
			return env, err
		}
		for {
			r, err := env.v.Exec(bg, "docker info >/dev/null 2>&1", 20*time.Second)
			if err == nil && r.Code == 0 {
				break
			}
			if time.Since(start) > 2*time.Minute {
				r, _ := env.v.Exec(bg, "tail -n 20 /var/log/dockerd.log", 10*time.Second)
				return env, fmt.Errorf("dockerd not up: %s", trunc(mask(r.Out()), 1500))
			}
			time.Sleep(time.Second)
		}
	case "podman":
		// 5. Rootless setup of the agent: runtime dir, storage and /var/tmp
		// on tmpfs (podman build mounts an overlay there; the root of the VM
		// is an overlay),
		// the drop-in with the proxy (0600, owner agent).
		if err := root(e, env, "{ grep -q ' /var/tmp ' /proc/mounts || mount -t tmpfs -o size=1g,mode=1777 tmpfs /var/tmp; } && u=$(id -u agent) && mkdir -p /run/user/$u /home/agent/.local/share/containers /home/agent/.config/containers/containers.conf.d && chown agent:agent /run/user/$u && chmod 700 /run/user/$u && { grep -q ' /home/agent/.local/share/containers ' /proc/mounts || mount -t tmpfs -o size=2g,mode=700,uid=$u,gid=$(id -g agent) tmpfs /home/agent/.local/share/containers; } && chown -R agent:agent /home/agent/.local /home/agent/.config && install -m 600 -o agent -g agent /dev/null "+podmanConf); err != nil {
			return env, err
		}
		if err := env.v.WriteFile(bg, podmanConf, podmanDropIn(pu, true)); err != nil {
			return env, err
		}
	case "podman-root":
		// 6. Root: storage and /var/tmp on tmpfs, rootConf (root, 0600) and
		// clientConf (0644), then the podman service as root; its socket for
		// the podman group only (the agent: a remote client, CONTAINER_HOST
		// of the image; the client still needs the runtime dir of the agent).
		if err := root(e, env, "for d in /var/tmp /var/lib/containers; do mkdir -p $d && { grep -q \" $d \" /proc/mounts || mount -t tmpfs -o size=2g,mode=1777 tmpfs $d; }; done && chmod 700 /var/lib/containers && u=$(id -u agent) && mkdir -p /run/user/$u && chown agent:agent /run/user/$u && chmod 700 /run/user/$u && mkdir -p -m 700 /etc/la-boiste && install -m 600 /dev/null "+rootConf+" && mkdir -p /etc/containers/containers.conf.d && install -m 644 /dev/null "+clientConf); err != nil {
			return env, err
		}
		if err := setRootConf(e, env, true); err != nil {
			return env, err
		}
	}
	e.Measure(engine+"-sandbox-start-ms", float64(time.Since(start).Milliseconds()), "ms")
	e.Log("%s sandbox up: proxy port %d, gateway %s, %d ms", engine, env.p.Port(), env.gw, time.Since(start).Milliseconds())
	return env, nil
}

// startPodmanService (re)starts the root podman service: it reads the
// rootConf at start. The socket: root:podman 0660.
func startPodmanService(e *experiment.E, env *engineEnv) error {
	// [p]odman: the pattern does not match the sh -c line of this exec. pkill
	// exit 1 = no service yet; then wait until the old service is gone.
	if err := ok(sh(e, env, "pkill -f '[p]odman system service'; rc=$?; [ $rc -le 1 ] || exit $rc; i=0; while pgrep -f '[p]odman system service' >/dev/null; do i=$((i+1)); [ $i -lt 30 ] || { echo 'old podman service still up'; exit 1; }; sleep 1; done", time.Minute)); err != nil {
		return err
	}
	if err := root(e, env, "mkdir -p /run/podman && chgrp podman /run/podman && chmod 750 /run/podman && rm -f "+gen.PodmanSocket+" && (env -u CONTAINER_HOST CONTAINERS_CONF_OVERRIDE="+rootConf+" /usr/bin/podman system service --time=0 unix://"+gen.PodmanSocket+" > /var/log/podman-service.log 2>&1 &)"); err != nil {
		return err
	}
	for i := 0; ; i++ {
		r, err := env.v.Exec(bg, "test -S "+gen.PodmanSocket+" && chgrp podman "+gen.PodmanSocket+" && chmod 660 "+gen.PodmanSocket, 10*time.Second)
		if err == nil && r.Code == 0 {
			return nil
		}
		if i > 60 {
			r, _ := env.v.Exec(bg, "tail -n 20 /var/log/podman-service.log", 10*time.Second)
			return fmt.Errorf("podman service not up: %s", trunc(mask(r.Out()), 1500))
		}
		time.Sleep(time.Second)
	}
}

// podmanDropIn is the containers.conf drop-in: [engine] env gives the proxy
// URL u to podman and buildah; with hide, http_proxy = false keeps it out of
// the containers and RUN steps (without: the positive control). netns =
// "host": the containers use the network of the VM (podman 6 has no
// slirp4netns, and Wolfi has no pasta); the VM policy still applies.
func podmanDropIn(u string, hide bool) []byte {
	s := fmt.Sprintf("[engine]\nenv = [%q, %q]\ncgroup_manager = \"cgroupfs\"\nevents_logger = \"file\"\n[containers]\nnetns = \"host\"\n", "https_proxy="+u, "HTTPS_PROXY="+u)
	if hide {
		s += "http_proxy = false\n"
	}
	return []byte(s)
}

// sh runs cmd as root in the VM and logs it, masked.
func sh(e *experiment.E, env *engineEnv, cmd string, timeout time.Duration) (vm.Result, error) {
	r, err := env.v.Exec(bg, cmd, timeout)
	e.Log("vm %s exec cmd=%q exit=%d out=%q", env.engine, cmd, r.Code, trunc(mask(r.Out()), 800))
	return r, err
}

// asAgent runs cmd as the agent user, with its runtime dir.
func asAgent(e *experiment.E, env *engineEnv, cmd string, timeout time.Duration) (vm.Result, error) {
	return sh(e, env, agentCmd(cmd), timeout)
}

func agentCmd(cmd string) string {
	return "su agent -s /bin/sh -c " + shQuote("export HOME=/home/agent XDG_RUNTIME_DIR=/run/user/$(id -u); cd; "+cmd) + " 2>&1"
}

func ok(r vm.Result, err error) error {
	if err == nil && r.Code != 0 {
		err = fmt.Errorf("exit %d: %s", r.Code, trunc(mask(r.Out()), 600))
	}
	return err
}

func root(e *experiment.E, env *engineEnv, cmd string) error {
	return ok(sh(e, env, cmd, 5*time.Minute))
}

func agentOK(e *experiment.E, env *engineEnv, cmd string) error {
	return ok(asAgent(e, env, cmd, 5*time.Minute))
}

// agentFails runs cmd as agent, which must fail, and returns its output.
func agentFails(e *experiment.E, env *engineEnv, cmd string) (string, error) {
	r, err := asAgent(e, env, cmd, 5*time.Minute)
	if err != nil {
		return "", err
	}
	if r.Code == 0 {
		return "", fmt.Errorf("%q worked, want a failure", cmd)
	}
	return r.Out(), nil
}

var proxyVar = regexp.MustCompile(`(?i)\b(https?|all|no|ftp)_proxy=`)

// envProbe runs cmd as agent, which prints the environment of a container or
// RUN step. With leak (positive control) the token must be there; without,
// no proxy variable and no token. The output is masked before any log.
func envProbe(e *experiment.E, env *engineEnv, what, cmd string, leak bool) error {
	return probe(e, env, what, agentCmd(cmd), leak)
}

// probe is envProbe for a full VM command (root: no agentCmd).
func probe(e *experiment.E, env *engineEnv, what, cmd string, leak bool) error {
	vars, seen, err := envSeen(e, env, what, cmd)
	if err != nil {
		return err
	}
	if seen != leak || (!leak && len(vars) > 0) {
		return fmt.Errorf("%s: proxy variables %v, token seen=%v, want %v", what, vars, seen, leak)
	}
	return nil
}

// envSeen runs cmd and returns the proxy variables and if the token is seen.
func envSeen(e *experiment.E, env *engineEnv, what, cmd string) ([]string, bool, error) {
	r, err := env.v.Exec(bg, cmd, 5*time.Minute)
	if err != nil {
		return nil, false, err
	}
	out := r.Out()
	if r.Code != 0 || !strings.Contains(out, "PATH=") {
		return nil, false, fmt.Errorf("%s: exit %d, no environment printed: %s", what, r.Code, trunc(mask(out), 800))
	}
	vars, seen := proxyVar.FindAllString(out, -1), strings.Contains(out, env.p.Token().Reveal())
	e.Log("%s: proxy variables %v, proxy token seen=%v", what, vars, seen)
	return vars, seen, nil
}

// pushCheck pushes ref (a local image) and checks the upstream: allowed: the
// write count grows; refused: the client error says why and no write.
func pushCheck(e *experiment.E, env *engineEnv, pushCmd string, allowed bool) error {
	before := len(env.up.Writes())
	if allowed {
		if err := agentOK(e, env, pushCmd); err != nil {
			return err
		}
		if n := len(env.up.Writes()); n == before {
			return fmt.Errorf("no write upstream (%d -> %d)", before, n)
		}
		e.Log("upstream writes %d -> %d", before, len(env.up.Writes()))
		return nil
	}
	out, err := agentFails(e, env, pushCmd)
	if err != nil {
		return err
	}
	if !strings.Contains(out, "matches no push glob") {
		return fmt.Errorf("the client error does not say why: %s", trunc(mask(out), 400))
	}
	if n := len(env.up.Writes()); n != before {
		return fmt.Errorf("upstream writes %d -> %d", before, n)
	}
	return nil
}
