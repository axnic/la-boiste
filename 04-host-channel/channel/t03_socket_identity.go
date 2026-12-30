package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// SocketIdentity is T3: with one host socket per VM, is the proxy token still
// needed? Observation.
type SocketIdentity struct{ base }

var _ = experiment.Register(&SocketIdentity{base{Info: experiment.Info{
	ID: "T3", Name: "socket-identity", Domain: "isolation",
	Description: "Observation. The state dir is 0700 and the host sockets 0600. The proxy runs with no token: the VM connects through its route; a process of the same host user connects to the socket too, and can also read the token file. Other VMs: see T2. Another host user: not tested.",
}}})

func (x *SocketIdentity) Run(e *experiment.E) {
	var h *host
	var v *vm.VM
	if e.Step("start-daemon-no-token", func() (err error) {
		if h, err = x.newHost(e, "t3", Config{Registry: &RegConf{Port: portRegistry, NoToken: true}}); err != nil {
			return err
		}
		v, err = h.up(e)
		return err
	}) != nil {
		return
	}
	e.Step("socket-permissions", func() error {
		var bad []string
		check := func(p string, want os.FileMode) {
			st, err := os.Stat(p)
			if err != nil {
				bad = append(bad, p+": "+err.Error())
				return
			}
			e.Log("mode %s %v", filepath.Base(p), st.Mode().Perm())
			if st.Mode().Perm() != want {
				bad = append(bad, fmt.Sprintf("%s: %v, want %v", filepath.Base(p), st.Mode().Perm(), want))
			}
		}
		check(h.dir, 0o700)
		check(h.f("registry.sock"), 0o600)
		check(h.f("token"), 0o600)
		check(h.f("ca-key.pem"), 0o600)
		if len(bad) > 0 {
			return fmt.Errorf("%v", bad)
		}
		return nil
	})
	connect := "printf 'CONNECT registry-1.docker.io:443 HTTP/1.1\\r\\nHost: registry-1.docker.io:443\\r\\n\\r\\n' | nc -w 5 127.0.0.1 5000 | head -n 1"
	e.Step("proxy-without-token", func() error {
		out, err := x.vmOK(e, v, connect)
		if err == nil && !strings.Contains(out, " 200") {
			err = fmt.Errorf("CONNECT with no token from the VM: %q, want 200", out)
		}
		return err
	})
	e.Step("who-can-connect-same-user-process", func() error {
		c, err := net.DialTimeout("unix", h.f("registry.sock"), 5*time.Second)
		if err != nil {
			e.Log("same-user process: cannot connect: %v", err)
			return nil
		}
		defer c.Close()
		fmt.Fprint(c, "CONNECT registry-1.docker.io:443 HTTP/1.1\r\nHost: registry-1.docker.io:443\r\n\r\n")
		c.SetReadDeadline(time.Now().Add(10 * time.Second)) //nolint:errcheck // unix conn
		line, _ := bufio.NewReader(c).ReadString('\n')
		e.Log("same-user process of the host: connect=ok answer=%q", strings.TrimSpace(line))
		_, rerr := os.ReadFile(h.f("token"))
		e.Log("same-user process of the host: reads the token file: %v", rerr == nil)
		return nil
	})
	e.Skip("who-can-connect-other-user", "no second user account on the test Mac; the 0700 state dir is the barrier")
	e.Step("who-can-connect-other-vm", func() error {
		e.Log("another VM: no route to this host socket; see T2 (b-cannot-reach-a, c-has-no-service)")
		return nil
	})
	e.Step("token-needed-verdict", func() error {
		e.Log("verdict: the socket path identifies the VM. A same-user host process can use the socket and can also read the token file (0600, same user): the token adds no barrier against it. Other users: the 0700 dir. Other VMs: no route. The token is not needed for the vsock path.")
		return nil
	})
}
