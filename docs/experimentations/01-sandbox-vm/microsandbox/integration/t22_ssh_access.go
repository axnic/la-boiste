package integration

import (
	"bufio"
	"fmt"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// sshdInstall installs sshd in the guest, allows key login for root and TCP
// forwarding (needed by -L), and starts it with a debug log in /tmp/sshd.log.
const sshdInstall = `apk add --no-cache openssh-server openssh-keygen > /tmp/apk.log 2>&1 || { tail -n 3 /tmp/apk.log; exit 1; }
ssh-keygen -A >/dev/null
sed -i -e '/^#\?PermitRootLogin/d' -e '/^#\?AllowTcpForwarding/d' -e '/^#\?PubkeyAuthentication/d' /etc/ssh/sshd_config
printf 'PermitRootLogin prohibit-password\nAllowTcpForwarding yes\nPubkeyAuthentication yes\n' >> /etc/ssh/sshd_config
mkdir -p /root/.ssh && chmod 700 /root/.ssh
/usr/sbin/sshd -E /tmp/sshd.log -o LogLevel=DEBUG1
echo sshd started`

// SSHAccess is experimentation T22: SSH from the Mac to a micro-VM, with a key
// login, a -L tunnel and a check of the exposure of the published port.
type SSHAccess struct {
	experiment.Info
	vm   *lab.VM
	dir  string // host temporary directory: key and control socket
	port uint16 // host port published to guest port 22
	bind string // address on which the Mac listens on port, as lsof shows it
	key  string // private key of the test (Mac only)
}

var _ = experiment.Register(&SSHAccess{Info: experiment.Info{
	ID: "T22", Name: "ssh-access", Domain: "integration",
	Description: "SSH from the Mac works with a key and a -L tunnel, and the exposure of port 22 is checked.",
}})

// Compile-time check: a typo in Teardown would otherwise be ignored.
var _ experiment.Teardowner = (*SSHAccess)(nil)

// Run is the body of T22.
func (x *SSHAccess) Run(e *experiment.E) {
	c := &chain{e: e}

	// The SDK publishes ports at creation: the port is chosen and published in
	// step 1, and step 2 checks that it answers.
	c.Step("start-vm-with-ssh", func() error {
		dir, err := hostTemp("lb-t22-")
		if err != nil {
			return err
		}
		x.dir = dir
		if x.port, err = freePort(); err != nil {
			return err
		}
		vm, err := startVM(e, lab.Options{Name: "lb-t22-ssh", Ports: []lab.Port{{Host: x.port, Guest: 22}}})
		if err != nil {
			return err
		}
		x.vm = vm
		out, err := guestOK(vm, sshdInstall, pkgTimeout)
		e.Log("sshd setup out=%q", strings.TrimSpace(out))
		return err
	})

	c.Step("publish-ssh-port", func() error {
		out, _ := e.Exec("lsof", "lsof", "-nP", fmt.Sprintf("-iTCP:%d", x.port), "-sTCP:LISTEN")
		x.bind = listenAddr(out, x.port)
		e.Log("published host port=%d guest port=22 bind=%s", x.port, x.bind)
		conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(x.port))), 10*time.Second)
		if err != nil {
			return fmt.Errorf("dial published port: %w", err)
		}
		defer func() { _ = conn.Close() }()
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		banner, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			return fmt.Errorf("read ssh banner: %w", err)
		}
		if !strings.HasPrefix(banner, "SSH-2.0-") {
			return fmt.Errorf("unexpected banner %q", strings.TrimSpace(banner))
		}
		e.Log("ssh banner=%s", strings.TrimSpace(banner))
		return nil
	})

	c.Step("connect-with-key", func() error {
		key, pub, err := newTestKey(e, x.dir, "lb-t22")
		if err != nil {
			return err
		}
		x.key = key
		install := fmt.Sprintf("printf '%%s\\n' '%s' > /root/.ssh/authorized_keys && chmod 600 /root/.ssh/authorized_keys", pub)
		if _, err := guestOK(x.vm, install, cmdTimeout); err != nil {
			return fmt.Errorf("install public key: %w", err)
		}
		ready, user, err := waitSSH(e, x.port, key, 60*time.Second)
		e.Measure("key-login", b2f(err == nil), "bool")
		if err != nil {
			return err
		}
		e.Measure("ssh-ready-ms", float64(ready.Milliseconds()), "ms")
		e.Log("key login user=%s", user)
		return nil
	})

	c.Step("test-tunnel", func() error {
		lp, err := freePort()
		if err != nil {
			return err
		}
		// The Alpine image has no httpd applet: it comes with the busybox-extras package.
		if err := apkAdd(x.vm, "busybox-extras"); err != nil {
			return err
		}
		if _, err := guestOK(x.vm, "mkdir -p /www && echo hello-from-guest > /www/index.html && busybox-extras httpd -p 8080 -h /www", cmdTimeout); err != nil {
			return fmt.Errorf("start httpd in guest: %w", err)
		}
		// -M -S -f: the control master goes to the background and is closed below.
		ctl := filepath.Join(x.dir, "ctl")
		tunnel := fmt.Sprintf("%d:127.0.0.1:8080", lp)
		if _, err := sshCmd(e, sshArgs(x.port, x.key, "-M", "-S", ctl, "-f", "-N", "-o", "ExitOnForwardFailure=yes", "-L", tunnel, "root@127.0.0.1")...); err != nil {
			return fmt.Errorf("ssh -L: %w", err)
		}
		defer func() {
			_, _ = sshCmd(e, "-F", "/dev/null", "-S", ctl, "-O", "exit", "-p", strconv.Itoa(int(x.port)), "root@127.0.0.1")
		}()
		body, err := curlRetry(e, fmt.Sprintf("http://127.0.0.1:%d/", lp), 5)
		ok := err == nil && body == "hello-from-guest"
		e.Measure("tunnel-ok", b2f(ok), "bool")
		if !ok {
			return fmt.Errorf("tunnel answered %q, err=%v", body, err)
		}
		return nil
	})

	// Only one Mac is available: the LAN address is probed from the Mac itself,
	// which is not an external test. The step is therefore PARTIAL by design.
	lan := lanAddress(e)
	reach := false
	if lan != "" {
		if conn, err := net.DialTimeout("tcp", net.JoinHostPort(lan, strconv.Itoa(int(x.port))), 5*time.Second); err == nil {
			reach = true
			_ = conn.Close()
		}
	}
	// 0 means "not observed from another host", not "closed".
	e.Measure("externally-reachable", 0, "bool")
	c.Partial("check-external-exposure", fmt.Sprintf("no second host: bind=%s, LAN address %s answers from the Mac=%v, not tested from another host", x.bind, lan, reach))
}

// Teardown removes the micro-VM and the host temporary directory, after any outcome.
func (x *SSHAccess) Teardown(e *experiment.E) {
	teardownVMs(e, "lb-t22-")
	removeHostDir(e, x.dir)
}

// waitSSH retries an ssh login until it works or timeout passes. It returns the
// time of the first success and the remote user.
func waitSSH(e *experiment.E, port uint16, key string, timeout time.Duration) (time.Duration, string, error) {
	start := time.Now()
	for {
		out, err := sshCmd(e, sshArgs(port, key, "root@127.0.0.1", "echo ok; id -un")...)
		if err == nil && strings.HasPrefix(out, "ok") {
			return time.Since(start), strings.TrimSpace(strings.TrimPrefix(out, "ok")), nil
		}
		if time.Since(start) >= timeout {
			return 0, "", fmt.Errorf("ssh login not ready after %s: %w", timeout, err)
		}
		time.Sleep(time.Second)
	}
}

// curlRetry fetches url from the Mac, up to tries times (the tunnel may take a
// moment to listen). It returns the trimmed body of the last attempt.
func curlRetry(e *experiment.E, url string, tries int) (string, error) {
	var body string
	var err error
	for i := 0; i < tries; i++ {
		var out string
		out, err = e.Exec("curl", "curl", "-sS", "-m", "5", url)
		body = strings.TrimSpace(out)
		if err == nil {
			return body, nil
		}
		time.Sleep(time.Second)
	}
	return body, err
}

// listenAddr returns the address on which lsof shows port listening, for
// example 127.0.0.1:2222 or *:2222, or "unknown".
func listenAddr(lsofOut string, port uint16) string {
	suffix := ":" + strconv.Itoa(int(port))
	for _, line := range strings.Split(lsofOut, "\n") {
		for _, f := range strings.Fields(line) {
			if strings.HasSuffix(f, suffix) {
				return f
			}
		}
	}
	return "unknown"
}

// lanAddress returns the address of the Mac on en0, or "" when there is none.
func lanAddress(e *experiment.E) string {
	out, err := e.Exec("ipconfig", "ipconfig", "getifaddr", "en0")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}
