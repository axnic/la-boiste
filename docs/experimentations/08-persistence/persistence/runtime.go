package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"la-boiste/experimentations/persistence/internal/fakeup"
	"la-boiste/experimentations/persistence/internal/gabarit"
	"la-boiste/experimentations/persistence/internal/gen"
	"la-boiste/experimentations/persistence/internal/proxy"
	"la-boiste/experimentations/persistence/internal/spec"
	"la-boiste/experimentations/persistence/internal/vm"
	experiment "la-boiste/experimentations/sdk"

	ms "github.com/superradcompany/microsandbox/sdk/go"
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

// setRootConf writes rootConf and clientConf (http_proxy = false), then
// restarts the service.
func setRootConf(e *experiment.E, env *engineEnv) error {
	if err := env.v.WriteFile(bg, rootConf, podmanDropIn(env.p.URL(env.gw).Reveal())); err != nil {
		return err
	}
	if err := env.v.WriteFile(bg, clientConf, []byte("[containers]\nhttp_proxy = false\n")); err != nil {
		return err
	}
	return startPodmanService(e, env)
}

// asRootConf runs a root command with rootConf.
func asRootConf(cmd string) string { return "CONTAINERS_CONF_OVERRIDE=" + rootConf + " " + cmd }

// engineEnv is one engine sandbox and its proxy: the runtime setup of
// DESIGN section 7.1, done by the program (the future runtime).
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

// shutdown stops the sandbox cleanly, then closes it: the engines stop
// (their metadata databases are flushed), sync, then a graceful stop of the
// VM. An engine still alive after 30 s or a failed stop is an error: the
// sandbox is then killed, which is not a clean rebuild. A hard kill loses the
// page cache of the disk volumes (run 1: corrupted image layers after a
// rebuild).
func (env *engineEnv) shutdown(e *experiment.E) error {
	if env.v == nil {
		return nil
	}
	defer env.close()
	if err := ok(sh(e, env, stopEngines, 2*time.Minute)); err != nil {
		return fmt.Errorf("engines did not stop: %w", err)
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(bg, 2*time.Minute)
	defer cancel()
	if err := env.v.Stop(ctx); err != nil {
		return fmt.Errorf("graceful stop of %s: %w", env.v.Name, err)
	}
	if err := env.v.WaitStopped(ctx); err != nil {
		return fmt.Errorf("wait stopped %s: %w", env.v.Name, err)
	}
	e.Log("sandbox %s stopped gracefully in %d ms", env.v.Name, time.Since(start).Milliseconds())
	return nil
}

// stopEngines sends TERM to dockerd and podman, waits up to 30 s for the
// engine processes to exit, then syncs. Exit 1 if an engine is still alive.
const stopEngines = `comm() { cat "$1/comm" 2>/dev/null; }
for p in /proc/[0-9]*; do case "$(comm $p)" in dockerd|podman) kill -TERM "${p#/proc/}" 2>/dev/null;; esac; done
alive() { for p in /proc/[0-9]*; do case "$(comm $p)" in dockerd|containerd|podman) return 0;; esac; done; return 1; }
i=0; while alive && [ $i -lt 30 ]; do sleep 1; i=$((i+1)); done
echo "engines stopped after ${i}s"; sync; ! alive`

// close removes the sandbox (its owned volumes too, not the named ones), its
// proxy and its fake registry. Safe to call twice.
func (env *engineEnv) close() {
	if env.v != nil {
		env.v.Kill(bg)   //nolint:errcheck // cleanup
		env.v.Delete(bg) //nolint:errcheck // cleanup
		env.v = nil
	}
	if env.p != nil {
		env.p.Close()
		env.p = nil
	}
	if env.up != nil {
		env.up.Close()
		env.up = nil
	}
}

func (env *engineEnv) proxyLog() string {
	env.mu.Lock()
	defer env.mu.Unlock()
	return strings.Join(env.log, "\n")
}

// sbSpec is one sandbox: its name (after lb-ps-), its engine (docker,
// podman, podman-root or "" for none), its image and its volumes.
type sbSpec struct {
	name, engine, image string
	vols                map[string]spec.Volume
	dockerArgs          string // extra dockerd flags (T3: the vfs fallback)
}

// agentUID is the uid and gid of agent in the managed image.
const agentUID = 1000

// mounts gives the SDK mounts of the volumes. A dir volume under
// /home/agent shows its files as owned by agent.
func mounts(vols map[string]spec.Volume) map[string]ms.MountConfig {
	m := map[string]ms.MountConfig{}
	for p, v := range vols {
		kind := ms.VolumeKindDir
		if v.Kind == "disk" {
			kind = ms.VolumeKindDisk
		}
		if v.Owned {
			m[p] = ms.Mount.Owned(ms.OwnedVolumeOptions{Kind: kind, SizeMiB: v.SizeMiB()})
			continue
		}
		var o ms.MountOptions
		if kind == ms.VolumeKindDir && strings.HasPrefix(p, "/home/agent/") {
			o.Owner = &ms.MountOwner{UID: agentUID, GID: agentUID}
		}
		m[p] = ms.Mount.NamedWith(volName(v.Named), o, ms.NamedVolumeOptions{Mode: ms.NamedVolumeEnsureExists, Kind: kind, SizeMiB: v.SizeMiB()})
	}
	return m
}

// volName: every volume of the series starts with lb-ps- (cleanup).
func volName(n string) string { return "lb-ps-" + n }

// startEnv starts one sandbox and its proxy: the runtime of experiment 07,
// with the volumes mounted at create. Each call: new proxy token, new CA.
func startEnv(e *experiment.E, sb sbSpec) (*engineEnv, error) {
	engine := sb.engine
	env := &engineEnv{engine: engine, pass: newValue("registry-" + sb.name)}
	addValue(basic("ci", env.pass))
	env.up = fakeup.New("ci", env.pass)
	if _, err := env.up.Push("team/app", "v1"); err != nil {
		return env, err
	}
	// 1. The proxy: new CA and token, the credential read on the host.
	os.Setenv("LB_PS_PASSWORD", env.pass)
	defer os.Unsetenv("LB_PS_PASSWORD")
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
	addValue(caNeedle(env.p.CAPEM()))
	addValue(basic(proxy.ProxyUser, tok))
	// 2. The sandbox: only TCP to the proxy port of the host.
	start := time.Now()
	env.v, err = vm.Create(bg, e, vm.Options{Name: "lb-ps-" + sb.name, Image: sb.image, MemoryMiB: 4096, HostPorts: []int{env.p.Port()}, Extra: []ms.SandboxOption{ms.WithMounts(mounts(sb.vols))}})
	if err != nil {
		return env, err
	}
	if env.gw, err = env.v.Gateway(bg); err != nil {
		return env, err
	}
	// Volumes under /home/agent that microsandbox shows as root (owned and
	// disk volumes: the owner option is for named dir volumes only) go to
	// agent.
	for p, v := range sb.vols {
		if strings.HasPrefix(p, "/home/agent/") && (v.Owned || v.Kind == "disk") {
			if err := root(e, env, "chown agent:agent "+p); err != nil {
				return env, err
			}
		}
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
		if err := root(e, env, "for d in /var/lib/docker /var/lib/containerd; do mkdir -p $d && { grep -q \" $d \" /proc/mounts || mount -t tmpfs -o size=2g tmpfs $d; }; done && (dockerd "+sb.dockerArgs+" > /var/log/dockerd.log 2>&1 &)"); err != nil {
			return env, err
		}
		for {
			r, err := env.v.Exec(bg, "docker info >/dev/null 2>&1", 20*time.Second)
			if err == nil && r.Code == 0 {
				break
			}
			dead, _ := env.v.Exec(bg, "for p in /proc/[0-9]*/comm; do grep -qx dockerd $p 2>/dev/null && exit 0; done; exit 1", 10*time.Second)
			if time.Since(start) > 2*time.Minute || (time.Since(start) > 10*time.Second && dead.Code != 0) {
				r, _ := env.v.Exec(bg, "tail -n 20 /var/log/dockerd.log", 10*time.Second)
				return env, fmt.Errorf("dockerd not up: %s", trunc(mask(r.Out()), 1500))
			}
			time.Sleep(time.Second)
		}
	case "podman":
		// 5. Rootless setup of the agent: runtime dir, storage and /var/tmp
		// on tmpfs (podman build mounts an overlay there; the root of the VM
		// is an overlay), the drop-in with the proxy (0600, owner agent). The
		// chown is not recursive: the storage can be a volume, and its layers
		// hold files of the subordinate uids.
		if err := root(e, env, "{ grep -q ' /var/tmp ' /proc/mounts || mount -t tmpfs -o size=1g,mode=1777 tmpfs /var/tmp; } && u=$(id -u agent) && mkdir -p /run/user/$u /home/agent/.local/share/containers /home/agent/.config/containers/containers.conf.d && chown agent:agent /run/user/$u && chmod 700 /run/user/$u && { grep -q ' /home/agent/.local/share/containers ' /proc/mounts || mount -t tmpfs -o size=2g,mode=700,uid=$u,gid=$(id -g agent) tmpfs /home/agent/.local/share/containers; } && chown agent:agent /home/agent/.local /home/agent/.local/share /home/agent/.local/share/containers /home/agent/.config /home/agent/.config/containers /home/agent/.config/containers/containers.conf.d && install -m 600 -o agent -g agent /dev/null "+podmanConf); err != nil {
			return env, err
		}
		if err := env.v.WriteFile(bg, podmanConf, podmanDropIn(pu)); err != nil {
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
		if err := setRootConf(e, env); err != nil {
			return env, err
		}
	}
	e.Measure(sb.name+"-sandbox-start-ms", float64(time.Since(start).Milliseconds()), "ms")
	e.Log("%s sandbox up (%s, %d volumes): proxy port %d, gateway %s, %d ms", sb.name, sb.image, len(sb.vols), env.p.Port(), env.gw, time.Since(start).Milliseconds())
	return env, nil
}

// startPodmanService (re)starts the root podman service: it reads the
// rootConf at start. The socket: root:podman 0660.
func startPodmanService(e *experiment.E, env *engineEnv) error {
	// Alone: the start command below would match the pattern.
	if _, err := sh(e, env, "pkill -f 'podman system service' && sleep 1", time.Minute); err != nil {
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
// URL u to podman and buildah; http_proxy = false keeps it out of the
// containers and RUN steps. netns =
// "host": the containers use the network of the VM (podman 6 has no
// slirp4netns, and Wolfi has no pasta); the VM policy still applies.
func podmanDropIn(u string) []byte {
	return []byte(fmt.Sprintf("[engine]\nenv = [%q, %q]\ncgroup_manager = \"cgroupfs\"\nevents_logger = \"file\"\n[containers]\nnetns = \"host\"\nhttp_proxy = false\n", "https_proxy="+u, "HTTPS_PROXY="+u))
}

// caNeedle is one full base64 line of the body of a CA PEM: unique to the
// CA of one instance, and found as is in any copy of the PEM.
func caNeedle(pem []byte) string {
	ls := strings.Split(string(pem), "\n")
	if len(ls) > 2 {
		return ls[2]
	}
	return string(pem)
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
