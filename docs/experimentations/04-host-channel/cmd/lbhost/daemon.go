package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"la-boiste/experimentations/hostchannel/internal/agentfilter"
	"la-boiste/experimentations/hostchannel/internal/proxy"
	"la-boiste/experimentations/hostchannel/internal/vm"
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
		px, err = proxy.Start(proxy.Config{Registries: regs, Listener: ln, StateDir: p.dir, NoToken: r.NoToken,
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

	// Watch: every second, the VM must run with its guest relays.
	for first := true; ; first = false {
		v, err := ensureVM(ctx, l, c, routes)
		if err == nil {
			err = provision(ctx, l, c, v, px, first)
		}
		if err != nil {
			l.Warn("vm not ready: %v", err)
		} else if first || !fileExists(p.f("ready")) {
			os.WriteFile(p.f("ready"), []byte(fmt.Sprint(os.Getpid())), 0o600) //nolint:errcheck // waitReady polls it
			l.Log("ready")
		}
		if v != nil {
			for v.Running(ctx) {
				select {
				case s := <-term:
					l.Log("signal %v: close the host sockets; the VM stays (stopped by down)", s)
					stop()
					v.Close()
					return nil
				case <-time.After(time.Second):
				}
			}
			st, _ := v.Status(ctx)
			l.Warn("vm %s is %q: start it again", c.VM, st)
			os.Remove(p.f("ready"))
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
	mem := c.MemoryMiB
	if mem == 0 {
		mem = 2048
	}
	return vm.Create(ctx, l, vm.Options{Name: c.VM, Image: c.Image, MemoryMiB: mem, Public: c.Public, Routes: routes, Detached: true})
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
		if err := ok("mkdir -p /opt/lb /run/lb && chmod 700 /run/lb"); err != nil {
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
		if err := ok("echo 'export SSH_AUTH_SOCK=/run/lb/ssh-agent.sock' > /etc/profile.d/lb-agent.sh"); err != nil {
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
		"mkdir -p /sys/fs/cgroup; mountpoint -q /sys/fs/cgroup || mount -t cgroup2 none /sys/fs/cgroup",
		"mkdir -p /var/lib/docker && { mountpoint -q /var/lib/docker || mount -t tmpfs -o size=1g tmpfs /var/lib/docker; }",
		// The PID files survive a VM stop: when the old PID belongs to another
		// process after the restart, dockerd refuses to start.
		"pgrep -x dockerd >/dev/null || { rm -f /var/run/docker.pid /var/run/docker/containerd/containerd.pid; (dockerd > /var/log/dockerd.log 2>&1 &); }",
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
	return v.Stop(ctx)
}
