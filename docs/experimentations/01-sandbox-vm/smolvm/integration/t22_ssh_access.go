package integration

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// sshdSetup creates the host keys of the guest, allows root login with a key,
// and starts sshd.
const sshdSetup = "ssh-keygen -A && mkdir -p /var/empty /run/sshd && " +
	"sed -i -e '/^#*PermitRootLogin/d' -e '/^#*AllowTcpForwarding/d' /etc/ssh/sshd_config && printf 'PermitRootLogin prohibit-password\\nAllowTcpForwarding yes\\n' >> /etc/ssh/sshd_config && /usr/sbin/sshd"

// SSHAccess is experimentation T22: SSH from the Mac with a key, a -L tunnel,
// and the exposure of port 22 outside the Mac.
type SSHAccess struct {
	experiment.Info
	dir    string    // host temporary directory
	port   int       // host port published to guest port 22
	key    string    // host path of the test key
	vm     *lab.VM   // micro-VM, nil until start-vm-with-ssh
	sshdAt time.Time // when sshd started in the guest
	bind   string    // bind address of the published port, as lsof reports it
}

var _ = experiment.Register(&SSHAccess{Info: experiment.Info{
	ID: "T22", Name: "ssh-access", Domain: "integration",
	Description: "SSH from the Mac works with a key and a -L tunnel, and the exposure of port 22 is checked.",
}})

var (
	_ experiment.Setuper    = (*SSHAccess)(nil)
	_ experiment.Teardowner = (*SSHAccess)(nil)
)

// Setup creates the host directory and picks the host port. No micro-VM yet.
func (x *SSHAccess) Setup(e *experiment.E) error {
	dir, err := os.MkdirTemp("", "lb-t22-")
	if err != nil {
		return fmt.Errorf("temp dir: %w", err)
	}
	x.dir = dir
	if x.port, err = freePort(); err != nil {
		return err
	}
	e.Log("planned ssh port host=%d guest=22", x.port)
	return nil
}

// Run is the body of T22. A failed step skips the steps after it; the
// exposure check runs only when the whole chain passed.
func (x *SSHAccess) Run(e *experiment.E) {
	ok := runChain(e, []namedStep{
		{"start-vm-with-ssh", func() error { return x.startVM(e) }},
		{"publish-ssh-port", func() error { return x.checkPort(e) }},
		{"connect-with-key", func() error { return x.connectWithKey(e) }},
		{"test-tunnel", func() error { return measured(e, "tunnel-ok", x.tunnel(e)) }},
	})
	if !ok {
		e.Skip("check-external-exposure", "not run: an earlier step failed")
		return
	}
	x.checkExternal(e)
}

// startVM creates the micro-VM with port 22 published by the SDK (PortSpec),
// installs OpenSSH in the guest, and starts sshd.
func (x *SSHAccess) startVM(e *experiment.E) error {
	v, err := createVM(e, lab.Options{
		Name:  "lb-t22-ssh",
		Ports: []lab.Port{{Host: uint16(x.port), Guest: 22}},
	})
	if err != nil {
		return err
	}
	x.vm = v
	if err := apkAdd(v, "openssh"); err != nil {
		return err
	}
	if _, err := guestRun(v, cmdTimeout, sshdSetup); err != nil {
		return fmt.Errorf("sshd: %w", err)
	}
	x.sshdAt = time.Now()
	return nil
}

// checkPort reads the SSH banner through the published port and records the
// bind address that lsof reports for it.
func (x *SSHAccess) checkPort(e *experiment.E) error {
	addr := fmt.Sprintf("127.0.0.1:%d", x.port)
	banner, err := sshBanner(addr)
	if err != nil {
		return fmt.Errorf("banner on %s: %w", addr, err)
	}
	if !strings.HasPrefix(banner, "SSH-2.0") {
		return fmt.Errorf("unexpected banner %q", banner)
	}
	e.Log("ssh banner addr=%s banner=%q", addr, banner)
	// lsof exits non-zero when nothing listens; the banner already proved it does.
	out, err := e.Exec("lsof", "lsof", "-nP", "-iTCP:"+strconv.Itoa(x.port), "-sTCP:LISTEN")
	if err != nil {
		e.Warn("lsof: %v", err)
	}
	x.bind = bindOf(out, x.port)
	e.Log("bind address port=%d bind=%q", x.port, x.bind)
	return nil
}

// connectWithKey creates a test key, installs its public part in the guest,
// and logs in with it. ssh-ready-ms is the time from the start of sshd to the
// first successful key login.
func (x *SSHAccess) connectWithKey(e *experiment.E) error {
	key, err := makeKey(e, x.dir, "t22-key")
	if err != nil {
		return err
	}
	x.key = key
	pub, err := os.ReadFile(key + ".pub")
	if err != nil {
		return err
	}
	install := "mkdir -p /root/.ssh && echo " + shQuote(strings.TrimSpace(string(pub))) +
		" > /root/.ssh/authorized_keys && chmod 600 /root/.ssh/authorized_keys"
	if _, err := guestRun(x.vm, cmdTimeout, install); err != nil {
		return fmt.Errorf("authorized_keys: %w", err)
	}
	err = x.waitLogin(e)
	measureBool(e, "key-login", err == nil)
	if err != nil {
		return err
	}
	e.Measure("ssh-ready-ms", float64(time.Since(x.sshdAt).Milliseconds()), "ms")
	return nil
}

// waitLogin retries a key login until it answers "ok", for at most one minute.
func (x *SSHAccess) waitLogin(e *experiment.E) error {
	deadline := time.Now().Add(time.Minute)
	for {
		out, err := e.Exec("ssh", "ssh", append(sshOpts(x.key, x.port), "root@127.0.0.1", "echo ok")...)
		if err == nil && strings.TrimSpace(out) == "ok" {
			return nil
		}
		if err == nil {
			err = fmt.Errorf("unexpected output %q", out)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("key login: %w", err)
		}
		time.Sleep(time.Second)
	}
}

// tunnel starts an httpd in the guest, opens ssh -N -L to it, and fetches a
// page through the tunnel.
func (x *SSHAccess) tunnel(e *experiment.E) error {
	// The Alpine image has no httpd applet: it comes with the busybox-extras package.
	if err := apkAdd(x.vm, "busybox-extras"); err != nil {
		return err
	}
	if _, err := guestRun(x.vm, cmdTimeout, "mkdir -p /www && echo hello-from-guest > /www/index.html && busybox-extras httpd -p 8080 -h /www"); err != nil {
		return fmt.Errorf("httpd in guest: %w", err)
	}
	lport, err := freePort()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	// Background process: e.Exec waits for its command to end, so the tunnel
	// runs with exec.CommandContext.
	args := append(sshOpts(x.key, x.port), "-N", "-o", "ExitOnForwardFailure=yes",
		"-L", fmt.Sprintf("%d:127.0.0.1:8080", lport), "root@127.0.0.1")
	cmd := exec.CommandContext(ctx, "ssh", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start ssh -L: %w", err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		e.Debug("ssh -L stderr=%q", stderr.String())
	}()
	addr := fmt.Sprintf("127.0.0.1:%d", lport)
	if err := waitTCP(addr, 15*time.Second); err != nil {
		return fmt.Errorf("tunnel not listening: %w", err)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://" + addr + "/")
	if err != nil {
		return fmt.Errorf("GET through tunnel: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if !strings.Contains(string(body), "hello-from-guest") {
		return fmt.Errorf("unexpected body %q", body)
	}
	e.Log("tunnel answered addr=%s", addr)
	return nil
}

// checkExternal tries the LAN address of this Mac. The lab has no second host,
// so the test cannot show what an external host sees: the step is Partial and
// externally-reachable stays 0 (not proven).
func (x *SSHAccess) checkExternal(e *experiment.E) {
	lan := lanAddress()
	lanOK := false
	if lan == "" {
		e.Warn("no LAN IPv4 address found")
	} else {
		banner, err := sshBanner(fmt.Sprintf("%s:%d", lan, x.port))
		lanOK = err == nil && strings.HasPrefix(banner, "SSH-2.0")
		e.Log("lan connect addr=%s:%d ok=%t err=%v", lan, x.port, lanOK, err)
	}
	e.Measure("externally-reachable", 0, "bool")
	e.Partial("check-external-exposure", fmt.Sprintf(
		"no second host: only this Mac was tested; lan=%q lan_ok=%t bind=%q", lan, lanOK, x.bind))
}

// Teardown deletes the micro-VMs of T22 and the host temporary directory.
func (x *SSHAccess) Teardown(e *experiment.E) {
	deleteVM(e, x.vm)
	cleanupPrefix(e, "lb-t22-")
	removeDir(e, x.dir)
}

// sshOpts returns the options of an ssh call that uses only key and port: no
// user config, no agent, no known_hosts.
func sshOpts(key string, port int) []string {
	return []string{"-F", "/dev/null", "-i", key, "-p", strconv.Itoa(port),
		"-o", "IdentitiesOnly=yes", "-o", "IdentityAgent=none", "-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null", "-o", "BatchMode=yes", "-o", "LogLevel=ERROR",
		"-o", "ConnectTimeout=5"}
}

// sshBanner returns the first line sent by the server at addr, which is the
// SSH identification string of an sshd.
func sshBanner(addr string) (string, error) {
	c, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return "", err
	}
	defer c.Close()
	if err := c.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return "", err
	}
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// bindOf returns the bind address that lsof reports for port, for example "*"
// or "127.0.0.1". It returns "" when the port is not in the output.
func bindOf(lsofOut string, port int) string {
	suffix := ":" + strconv.Itoa(port)
	for _, f := range strings.Fields(lsofOut) {
		if strings.HasSuffix(f, suffix) {
			return strings.TrimSuffix(f, suffix)
		}
	}
	return ""
}

// lanAddress returns the first non-loopback IPv4 address of this host, or "".
func lanAddress() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}
	for _, a := range addrs {
		ipn, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip := ipn.IP.To4()
		if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			continue
		}
		return ip.String()
	}
	return ""
}
