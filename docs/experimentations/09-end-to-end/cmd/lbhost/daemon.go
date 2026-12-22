package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"la-boiste/experimentations/endtoend/internal/agentfilter"
	"la-boiste/experimentations/endtoend/internal/proxy"
	"la-boiste/experimentations/endtoend/internal/vm"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

const guestBin = "/opt/lb/lbguest"

type dlog struct{}

func (dlog) Log(f string, a ...any) {
	fmt.Printf("%s daemon: %s\n", time.Now().Format(time.RFC3339Nano), fmt.Sprintf(f, a...))
}
func (d dlog) Warn(f string, a ...any) { d.Log("WARN "+f, a...) }

// daemon opens the host sockets, then makes the VM run and keeps it running.
// The VM is detached: it survives the daemon, and the next daemon takes it
// back (msb opens the host socket again for each guest connection).
func daemon(p paths) error {
	ctx := context.Background()
	l := dlog{}
	if err := lock(p.f("daemon.lock")); err != nil {
		return err
	}
	os.Remove(p.f("ready"))
	c, err := loadConfig(p)
	if err != nil {
		return err
	}
	l.Log("start pid=%d vm=%s", os.Getpid(), c.VM)

	var routes []vm.Route
	var closers []func()
	listen := func(name string, port uint32) (net.Listener, error) {
		path := p.f(name + ".sock")
		os.Remove(path)
		ln, err := net.Listen("unix", path)
		if err != nil {
			return nil, err
		}
		if err := os.Chmod(path, 0o600); err != nil {
			return nil, err
		}
		routes = append(routes, vm.Route{HostSocket: path, Port: port})
		closers = append(closers, func() { ln.Close(); os.Remove(path) })
		l.Log("host socket %s -> vsock port %d", path, port)
		return ln, nil
	}

	var px *proxy.Proxy
	if r := c.Registry; r != nil {
		ln, err := listen("registry", r.Port)
		if err != nil {
			return err
		}
		var regs []proxy.Registry
		for _, e := range r.Registries {
			pw := os.Getenv(e.PasswordEnv)
			if e.PasswordEnv != "" && pw == "" {
				// Skip this registry, not the whole sandbox: a keeper started
				// by `connect` (after a reboot) has the SSH client environment.
				l.Warn("registry %s: %s is not set: registry skipped", e.Host, e.PasswordEnv)
				continue
			}
			regs = append(regs, proxy.Registry{Host: e.Host, URL: e.URL, Username: e.Username, Password: proxy.Secret(pw), Push: e.Push})
		}
		// Open by default (any public registry, as experiment 03). A list
		// is an opt-in: then the proxy serves the configured registries and
		// the listed ones only.
		var pull []string
		if len(r.Pull) > 0 {
			pull = r.Pull
		}
		px, err = proxy.Start(proxy.Config{Registries: regs, Listener: ln, StateDir: p.dir, NoToken: r.NoToken, Pull: pull,
			Logf: func(f string, a ...any) { l.Log("proxy: "+f, a...) }})
		if err != nil {
			return err
		}
	}
	for _, s := range c.TCP {
		ln, err := listen(s.Name, s.Port)
		if err != nil {
			return err
		}
		go acceptLoop(ln, func(conn net.Conn) {
			t, err := net.DialTimeout("tcp", s.Target, 10*time.Second)
			if err != nil {
				l.Warn("%s: dial %s: %v", s.Name, s.Target, err)
				conn.Close()
				return
			}
			pipe(conn, t)
		})
	}
	if a := c.Agent; a != nil {
		ln, err := listen("ssh-agent", a.Port)
		if err != nil {
			return err
		}
		f, err := agentfilter.New(a.Source, a.Allow, func(f string, x ...any) { l.Log(f, x...) })
		if err != nil {
			return err
		}
		go acceptLoop(ln, func(conn net.Conn) { f.Serve(conn) }) //nolint:errcheck // one client
	}

	term := make(chan os.Signal, 1)
	signal.Notify(term, syscall.SIGTERM, syscall.SIGINT)
	stop := func() {
		os.Remove(p.f("ready"))
		for _, f := range closers {
			f()
		}
		if px != nil {
			px.Close()
		}
	}

	// Watch: every second, the VM must run with its guest relays. restart
	// stays true until one provision succeeds: the relays of a former daemon
	// are dead (see provision). A failed provision is tried again while the
	// VM runs.
	restart := true
	for {
		v, err := ensureVM(ctx, l, c, routes)
		if err == nil {
			err = provision(ctx, l, c, v, px, restart)
		}
		if err != nil {
			l.Warn("vm not ready: %v", err)
		} else {
			restart = false
			if !fileExists(p.f("ready")) {
				os.WriteFile(p.f("ready"), []byte(fmt.Sprint(os.Getpid())), 0o600) //nolint:errcheck // waitReady polls it
				l.Log("ready")
			}
		}
		if v != nil {
			for err == nil && v.Running(ctx) {
				select {
				case s := <-term:
					l.Log("signal %v: close the host sockets; the VM stays (stopped by down)", s)
					stop()
					v.Close()
					return nil
				case <-time.After(time.Second):
				}
			}
			if err == nil { // the VM stopped
				st, _ := v.Status(ctx)
				l.Warn("vm %s is %q: start it again", c.VM, st)
				os.Remove(p.f("ready"))
			}
			v.Close()
		}
		select {
		case s := <-term:
			l.Log("signal %v", s)
			stop()
			return nil
		case <-time.After(time.Second):
		}
	}
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// ensureVM returns the running VM: it takes back a running one, starts a
// stopped one, or makes a new one.
func ensureVM(ctx context.Context, l dlog, c *Config, routes []vm.Route) (*vm.VM, error) {
	v, err := vm.Get(ctx, c.VM)
	if err != nil {
		return nil, err
	}
	if v != nil && v.Running(ctx) {
		l.Log("vm %s runs: take it back", c.VM)
		return v, nil
	}
	if v != nil {
		st, _ := v.Status(ctx)
		l.Log("vm %s is %q: start", c.VM, st)
		if err := v.Start(ctx); err != nil {
			return nil, err
		}
		return v, nil
	}
	if err := vm.Ready(ctx); err != nil {
		return nil, err
	}
	// A new VM has a new SSH host key (msb ssh): forget the old one. The
	// known_hosts file of the state dir belongs to lbhost.
	if c.KnownHosts != "" {
		os.Remove(c.KnownHosts)
	}
	mem := c.MemoryMiB
	if mem == 0 {
		mem = 2048
	}
	var extra []ms.SandboxOption
	if c.CPUs > 0 {
		extra = append(extra, ms.WithCPUs(c.CPUs))
	}
	if len(c.Mounts) > 0 {
		extra = append(extra, ms.WithMounts(mounts(c.Mounts)))
	}
	return vm.Create(ctx, l, vm.Options{Name: c.VM, Image: c.Image, MemoryMiB: mem, Network: network(c.Allow),
		Routes: routes, Detached: true, Extra: extra})
}

// agentUID is the uid of the user agent of the managed image.
const agentUID = 1000

// network denies all egress but the declared domains. No AllowDNS rule: the
// DNS proxy of microsandbox then answers the names of the domain rules only
// (experiment 05, T8). TLS interception is on: without it, microsandbox
// 0.8.5 resets HTTPS to an allowed domain (HTTP passes); with it, the domain
// is checked on the TLS name and microsandbox puts its CA in the guest.
func network(allow []string) *ms.NetworkConfig {
	cfg := &ms.NetworkConfig{DefaultEgress: ms.PolicyActionDeny}
	if len(allow) > 0 {
		cfg.TLS = &ms.TLSConfig{}
	}
	// A denied connection is reset, not answered with a 403 page (experiment
	// 06 builder): a client cannot take the refusal for a server answer.
	cfg.HTTP = &ms.HTTPConfig{DenyResponse: false}
	for _, d := range allow {
		cfg.Rules = append(cfg.Rules, ms.PolicyRule{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: d})
	}
	return cfg
}

// mounts maps the declared volumes. A dir volume under /home/agent belongs
// to agent; a disk volume is chowned at provision (MountOwner applies to dir
// volumes only, experiment 08).
func mounts(ms_ []MountConf) map[string]ms.MountConfig {
	m := map[string]ms.MountConfig{}
	for _, v := range ms_ {
		kind := ms.VolumeKindDir
		if v.Kind == "disk" {
			kind = ms.VolumeKindDisk
		}
		if v.Volume == "" {
			m[v.Guest] = ms.Mount.Owned(ms.OwnedVolumeOptions{Kind: kind, SizeMiB: v.SizeMiB})
			continue
		}
		var o ms.MountOptions
		if kind == ms.VolumeKindDir && strings.HasPrefix(v.Guest, "/home/agent/") {
			o.Owner = &ms.MountOwner{UID: agentUID, GID: agentUID}
		}
		m[v.Guest] = ms.Mount.NamedWith(v.Volume, o, ms.NamedVolumeOptions{Mode: ms.NamedVolumeEnsureExists, Kind: kind, SizeMiB: v.SizeMiB})
	}
	return m
}

// provision installs lbguest, starts the guest relays and dockerd. Each step
// checks first, so it also repairs a VM that the daemon takes back.
//
// restart kills the guest relays of a previous daemon. Each vsock connection
// ends in the daemon process, so they are all dead; msb does not tell the
// guest (T12). A killed relay closes its guest connections.
func provision(ctx context.Context, l dlog, c *Config, v *vm.VM, px *proxy.Proxy, restart bool) error {
	sh := func(cmd string) (vm.Result, error) { return v.Exec(ctx, cmd, 2*time.Minute) }
	ok := func(cmd string) error {
		r, err := sh(cmd)
		if err == nil && r.Code != 0 {
			err = fmt.Errorf("%q: exit %d: %s", cmd, r.Code, trunc(r.Out()))
		}
		return err
	}
	b, err := os.ReadFile(c.Guest)
	if err != nil {
		return err
	}
	// Size, not only -x: a VM killed before the page cache reached the disk
	// comes back with an empty file (seen in the first trial runs).
	if r, err := sh(fmt.Sprintf("test \"$(stat -c %%s %s 2>/dev/null)\" = %d", guestBin, len(b))); err != nil {
		return err
	} else if r.Code != 0 {
		if err := ok("mkdir -p /opt/lb /run/lb && chmod 711 /run/lb"); err != nil {
			return err
		}
		if err := v.WriteFile(ctx, guestBin+".new", b); err != nil {
			return err
		}
		if err := ok("chmod 755 " + guestBin + ".new && sync " + guestBin + ".new && mv " + guestBin + ".new " + guestBin + " && sync"); err != nil {
			return err
		}
		l.Log("guest binary installed")
	}
	l.Log("provision: guest binary ok")
	relay := func(args string, port uint32) error {
		l.Log("provision: relay %s", args)
		// A PID file, not pgrep: the shell that checks would match its own
		// pattern. The check reads /proc: after a VM restart the PID can be reused.
		pid := fmt.Sprintf("/run/lb/relay-%d.pid", port)
		alive := fmt.Sprintf("test -s %s && tr '\\0' ' ' < /proc/$(cat %s)/cmdline 2>/dev/null | grep -qF %q", pid, pid, "lbguest "+args)
		if restart {
			l.Log("provision: restart relay %d", port)
			// The check reads the cmdline, not kill -0: a zombie has none.
			if err := ok(fmt.Sprintf("mkdir -p /run/lb; if %[1]s; then kill $(cat %[2]s); i=0; while %[1]s && [ $i -lt 50 ]; do sleep 0.1; i=$((i+1)); done; fi; true", alive, pid)); err != nil {
				return err
			}
		}
		return ok(fmt.Sprintf("mkdir -p /run/lb; { %s; } || { %s %s > /var/log/lb-relay-%d.log 2>&1 & echo $! > %s; }", alive, guestBin, args, port, pid))
	}
	if r := c.Registry; r != nil {
		if err := relay(fmt.Sprintf("relay-tcp 127.0.0.1:%d %d", r.Port, r.Port), r.Port); err != nil {
			return err
		}
		if err := setupDocker(ctx, l, v, px, r.Port, r.NoToken, ok); err != nil {
			return err
		}
	}
	for _, s := range c.TCP {
		if s.GuestListen != "" {
			if err := relay(fmt.Sprintf("relay-tcp %s %d", s.GuestListen, s.Port), s.Port); err != nil {
				return err
			}
		}
	}
	if a := c.Agent; a != nil {
		if err := relay(fmt.Sprintf("relay-unix /run/lb/ssh-agent.sock %d", a.Port), a.Port); err != nil {
			return err
		}
		// The relay runs as root and makes the socket 0600: give it to agent.
		// /run/lb is 0711: agent can reach the socket, not list the dir.
		if err := ok("chmod 711 /run/lb; i=0; while [ ! -S /run/lb/ssh-agent.sock ] && [ $i -lt 50 ]; do sleep 0.1; i=$((i+1)); done; chown agent:agent /run/lb/ssh-agent.sock && echo 'export SSH_AUTH_SOCK=/run/lb/ssh-agent.sock' > /etc/profile.d/lb-agent.sh"); err != nil {
			return err
		}
	}
	// Disk volumes under /home/agent are root-owned ext4: give them to agent.
	for _, m := range c.Mounts {
		if strings.HasPrefix(m.Guest, "/home/agent/") && (m.Kind == "disk" || m.Volume == "") {
			if err := ok(fmt.Sprintf("chown agent:agent %q", m.Guest)); err != nil {
				return err
			}
		}
	}
	if g := c.Git; g != nil {
		// Quoted values, one line each: a value cannot add a section.
		if strings.ContainsAny(g.Name+g.Email+g.SigningKey, "\r\n\"\\") {
			return fmt.Errorf("git: a value holds a newline, a quote or a backslash")
		}
		conf := fmt.Sprintf("[user]\n\tname = \"%s\"\n\temail = \"%s\"\n", g.Name, g.Email)
		if g.SigningKey != "" {
			conf += fmt.Sprintf("\tsigningkey = \"key::%s\"\n[gpg]\n\tformat = ssh\n[commit]\n\tgpgsign = true\n", g.SigningKey)
		}
		conf += "[init]\n\tdefaultBranch = main\n"
		if err := v.WriteFile(ctx, "/etc/gitconfig", []byte(conf)); err != nil {
			return err
		}
		if err := ok("chmod 644 /etc/gitconfig"); err != nil {
			return err
		}
	}
	return nil
}

// setupDocker writes the CA and daemon.json (proxy on the guest relay), then
// starts dockerd when it does not answer. The proxy URL holds the token: it
// is written, never logged.
func setupDocker(ctx context.Context, l dlog, v *vm.VM, px *proxy.Proxy, port uint32, noToken bool, ok func(string) error) error {
	if r, err := v.Exec(ctx, "docker info >/dev/null 2>&1", 30*time.Second); err == nil && r.Code == 0 {
		return nil
	}
	l.Log("provision: dockerd")
	if err := ok("mkdir -p /etc/docker /usr/local/share/ca-certificates && touch /etc/docker/daemon.json && chmod 600 /etc/docker/daemon.json"); err != nil {
		return err
	}
	if err := v.WriteFile(ctx, "/usr/local/share/ca-certificates/la-boiste.crt", px.CAPEM()); err != nil {
		return err
	}
	if err := ok("grep -q 'la-boiste-ca' /etc/ssl/certs/ca-certificates.crt || { echo '# la-boiste-ca'; cat /usr/local/share/ca-certificates/la-boiste.crt; } >> /etc/ssl/certs/ca-certificates.crt"); err != nil {
		return err
	}
	u := fmt.Sprintf("http://127.0.0.1:%d", port)
	if !noToken {
		u = fmt.Sprintf("http://%s:%s@127.0.0.1:%d", proxy.ProxyUser, px.Token().Reveal(), port)
	}
	conf := fmt.Sprintf(`{"proxies": {"http-proxy": %q, "https-proxy": %q}}`, u, u)
	if err := v.WriteFile(ctx, "/etc/docker/daemon.json", []byte(conf)); err != nil {
		return err
	}
	for _, s := range []string{
		"mkdir -p /sys/fs/cgroup; grep -q ' /sys/fs/cgroup cgroup2 ' /proc/mounts || mount -t cgroup2 none /sys/fs/cgroup",
		// A declared volume on /var/lib/docker keeps the images; else tmpfs.
		"mkdir -p /var/lib/docker && { grep -q ' /var/lib/docker ' /proc/mounts || mount -t tmpfs -o size=2g tmpfs /var/lib/docker; }",
		// The PID files survive a VM stop: when the old PID belongs to another
		// process after the restart, dockerd refuses to start.
		// /proc, not pgrep: Wolfi has no procps.
		"alive=; for p in /proc/[0-9]*/comm; do [ \"$(cat $p 2>/dev/null)\" = dockerd ] && alive=1; done; [ -n \"$alive\" ] || { rm -f /var/run/docker.pid /var/run/docker/containerd/containerd.pid; (dockerd > /var/log/dockerd.log 2>&1 &); }",
	} {
		if err := ok(s); err != nil {
			return err
		}
	}
	for start := time.Now(); time.Since(start) < 90*time.Second; time.Sleep(time.Second) {
		if r, err := v.Exec(ctx, "docker info >/dev/null 2>&1", 20*time.Second); err == nil && r.Code == 0 {
			l.Log("dockerd up after %d ms", time.Since(start).Milliseconds())
			return nil
		}
	}
	r, _ := v.Exec(ctx, "tail -n 5 /var/log/dockerd.log", 20*time.Second)
	return fmt.Errorf("dockerd not up: %s", trunc(r.Out()))
}

func acceptLoop(ln net.Listener, h func(net.Conn)) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go h(c)
	}
}

// pipe copies both ways until both ends are done.
func pipe(a, b net.Conn) {
	defer a.Close()
	defer b.Close()
	done := make(chan struct{}, 2)
	cp := func(dst, src net.Conn) {
		io.Copy(dst, src) //nolint:errcheck // end of stream
		if cw, ok := dst.(interface{ CloseWrite() error }); ok {
			cw.CloseWrite() //nolint:errcheck // half close
		}
		done <- struct{}{}
	}
	go cp(a, b)
	go cp(b, a)
	<-done
	<-done
}

func trunc(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 300 {
		return s[:300] + "..."
	}
	return s
}

// stopVM stops the VM and keeps it (its disk and its routes).
func stopVM(name string) error {
	ctx := context.Background()
	v, err := vm.Get(ctx, name)
	if err != nil || v == nil {
		return err
	}
	defer v.Close()
	if !v.Running(ctx) {
		return nil
	}
	// Stop the engines and sync first: a VM stop without it corrupted the
	// image layers of a disk volume (experiment 08).
	// The script prints "killed after ...": agent processes that ignored
	// TERM for the grace period. They go to stderr, the rest to stdout. The
	// VM is stopped also when a process remains, then down fails: the next
	// start may find a stale lock in a volume.
	var engErr error
	r, err := v.Exec(ctx, stopEngines, 2*time.Minute)
	for _, line := range strings.Split(r.Stdout, "\n") {
		if strings.HasPrefix(line, "killed after ") {
			fmt.Fprintln(os.Stderr, "lbhost down:", line)
		}
	}
	if err != nil || r.Code != 0 {
		engErr = fmt.Errorf("stop engines: exit %d %v: %s", r.Code, err, trunc(r.Out()))
		fmt.Fprintln(os.Stderr, "lbhost down:", engErr)
	} else {
		fmt.Println("lbhost down:", trunc(r.Out()))
	}
	if err := v.Stop(ctx); err != nil {
		return errors.Join(engErr, err)
	}
	return errors.Join(engErr, v.WaitStopped(ctx))
}

// stopEngines sends TERM to dockerd and to every process of agent (the
// server of the ADE, the agent CLIs), and waits up to 30 s for them and for
// containerd to exit. Then it sends KILL to the agent processes that remain
// and prints their names ("killed after"). dockerd and containerd are never
// killed: they must stop cleanly (experiment 08). It syncs, and exits 1 when
// dockerd, containerd or a non-zombie agent process remains. A VM stop
// without it corrupted the image layers of a disk volume (experiment 08)
// and left the lock of the Orca server in its volume (experiment 09).
var stopEngines = fmt.Sprintf(`comm() { cat "$1/comm" 2>/dev/null; }
mine() { [ "$(stat -c %%u "$1" 2>/dev/null)" = %d ]; }
eng() { case "$(comm $1)" in dockerd|containerd) return 0;; esac; return 1; }
zombie() { [ "$(sed -n 's/.*) \(.\).*/\1/p' "$1/stat" 2>/dev/null)" = Z ]; }
live() { for p in /proc/[0-9]*; do zombie $p && continue; if eng $p || mine $p; then echo "$(comm $p)"; fi; done; }
for p in /proc/[0-9]*; do case "$(comm $p)" in dockerd) kill -TERM "${p#/proc/}" 2>/dev/null;; esac; mine $p && kill -TERM "${p#/proc/}" 2>/dev/null; done
i=0; while [ -n "$(live)" ] && [ $i -lt 30 ]; do sleep 1; i=$((i+1)); done
killed=
for p in /proc/[0-9]*; do zombie $p && continue; mine $p || continue; n=$(comm $p); kill -KILL "${p#/proc/}" 2>/dev/null && killed="$killed $n"; done
if [ -n "$killed" ]; then echo "killed after ${i}s:$killed"; sleep 1; fi
sync
left=$(live | tr '\n' ' ')
if [ -n "$left" ]; then echo "a process remains after ${i}s: $left"; exit 1; fi
echo "engines and agent processes stopped after ${i}s"`, agentUID)
