package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// SSHAgent is experimentation T25: the guest signs through the host SSH agent,
// without a copy of the private key, and the socket access rights are recorded.
type SSHAgent struct {
	experiment.Info
	dir       string // host temporary directory: socket, test key, signature files
	sock      string // host socket of the test agent
	pid       string // pid of the test agent, killed in Teardown
	key       string // host path of the test key, loaded into the agent only
	machine   string // micro-VM created with the CLI, for --ssh-agent
	created   bool   // the CLI micro-VM exists
	guestSock string // SSH_AUTH_SOCK of the guest
}

var _ = experiment.Register(&SSHAgent{Info: experiment.Info{
	ID: "T25", Name: "ssh-agent", Domain: "integration",
	Description: "The guest signs through the host SSH agent without a key copy. The socket access rights are recorded.",
}})

var (
	_ experiment.Setuper    = (*SSHAgent)(nil)
	_ experiment.Teardowner = (*SSHAgent)(nil)
)

// Setup creates the host directory of the test. The micro-VM is created in
// step expose-socket.
func (x *SSHAgent) Setup(_ *experiment.E) error {
	dir, err := os.MkdirTemp("", "lb-t25-")
	if err != nil {
		return fmt.Errorf("temp dir: %w", err)
	}
	x.dir = dir
	x.sock = filepath.Join(dir, "agent.sock")
	x.machine = "lb-t25-agent"
	return nil
}

// Run is the body of T25. Any guest process that reaches the socket can ask
// for signatures, which is recorded as Partial once the chain passed.
func (x *SSHAgent) Run(e *experiment.E) {
	ok := runChain(e, []namedStep{
		{"start-host-agent", func() error { return x.startHostAgent(e) }},
		{"expose-socket", func() error { return x.exposeSocket(e) }},
		{"run-signing-op", func() error { return measured(e, "signature-ok", x.sign(e)) }},
		{"check-no-key-in-guest", func() error { return x.checkNoKey(e) }},
		{"record-socket-rights", func() error { return x.recordRights(e) }},
	})
	if !ok {
		e.Skip("guest-process-access", "not run: an earlier step failed")
		return
	}
	e.Partial("guest-process-access", "any guest process that reaches the socket can ask for signatures: "+
		"the agent has no per-process or per-key limit (DESIGN.md, T25)")
}

// startHostAgent starts a test agent on its own socket (not the user's agent)
// and loads a test key into it.
func (x *SSHAgent) startHostAgent(e *experiment.E) error {
	out, err := e.Exec("ssh-agent", "ssh-agent", "-a", x.sock, "-s")
	if err != nil {
		return fmt.Errorf("ssh-agent: %w", err)
	}
	x.pid = agentPID(out)
	if x.pid == "" {
		return fmt.Errorf("no SSH_AGENT_PID in %q", out)
	}
	key, err := makeKey(e, x.dir, "t25-key")
	if err != nil {
		return err
	}
	x.key = key
	_, err = e.Exec("ssh-add", "sh", "-c", fmt.Sprintf("SSH_AUTH_SOCK=%s ssh-add %s", shQuote(x.sock), shQuote(key)))
	if err != nil {
		return fmt.Errorf("ssh-add: %w", err)
	}
	e.Log("test agent pid=%s socket=%s", x.pid, x.sock)
	return nil
}

// exposeSocket creates and starts the micro-VM with --ssh-agent, then reads
// the socket path the guest sees.
func (x *SSHAgent) exposeSocket(e *experiment.E) error {
	// SDK gap: ssh-agent. The SDK has no option for it, so the CLI creates the
	// micro-VM. The CLI forwards the SSH_AUTH_SOCK of its own environment, so
	// the test socket is set for this command only.
	script := fmt.Sprintf("SSH_AUTH_SOCK=%s smolvm machine create --name %s --image %s --net --ssh-agent",
		shQuote(x.sock), x.machine, lab.DefaultImage)
	if _, err := e.Exec("smolvm", "sh", "-c", script); err != nil {
		return fmt.Errorf("machine create: %w", err)
	}
	x.created = true
	// SDK gap: the micro-VM was created with the CLI, so it is started with it too.
	// The agent socket is bound at start: it needs the test socket here as well,
	// or the guest gets the agent of the user session.
	start := fmt.Sprintf("SSH_AUTH_SOCK=%s smolvm machine start --name %s", shQuote(x.sock), x.machine)
	if _, err := e.Exec("smolvm", "sh", "-c", start); err != nil {
		return fmt.Errorf("machine start: %w", err)
	}
	sock, err := x.cliExec(e, `echo "$SSH_AUTH_SOCK"`)
	if err != nil {
		return err
	}
	if sock == "" {
		return fmt.Errorf("SSH_AUTH_SOCK is not set in the guest")
	}
	x.guestSock = sock
	e.Log("guest agent socket path=%s", sock)
	return nil
}

// sign installs the OpenSSH client in the guest, signs a message with the
// agent key, and verifies the signature on the host with the test public key.
func (x *SSHAgent) sign(e *experiment.E) error {
	if _, err := x.cliExec(e, "apk add --no-cache openssh-client openssh-keygen"); err != nil {
		return fmt.Errorf("apk: %w", err)
	}
	agent := "SSH_AUTH_SOCK=" + shQuote(x.guestSock)
	if _, err := x.cliExec(e, agent+" ssh-add -L > /tmp/agent.pub"); err != nil {
		return fmt.Errorf("ssh-add -L: %w", err)
	}
	msg := "lb-t25 signed through the host agent"
	sig, err := x.cliExec(e, fmt.Sprintf("echo %s > /tmp/msg && %s ssh-keygen -Y sign -f /tmp/agent.pub -n lb-t25 /tmp/msg >/dev/null 2>&1 && cat /tmp/msg.sig",
		shQuote(msg), agent))
	if err != nil {
		return fmt.Errorf("ssh-keygen -Y sign: %w", err)
	}
	pub, err := os.ReadFile(x.key + ".pub")
	if err != nil {
		return err
	}
	allowed := filepath.Join(x.dir, "allowed_signers")
	sigFile := filepath.Join(x.dir, "msg.sig")
	msgFile := filepath.Join(x.dir, "msg.txt")
	for path, content := range map[string]string{
		allowed: "lb-t25 " + strings.TrimSpace(string(pub)) + "\n",
		sigFile: sig + "\n",
		msgFile: msg + "\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			return err
		}
	}
	_, err = e.Exec("ssh-keygen", "sh", "-c", fmt.Sprintf("ssh-keygen -Y verify -f %s -I lb-t25 -n lb-t25 -s %s < %s",
		shQuote(allowed), shQuote(sigFile), shQuote(msgFile)))
	return err
}

// checkNoKey counts the files of the guest that contain a private key. The
// test key is loaded into the host agent only, so the count must be 0.
func (x *SSHAgent) checkNoKey(e *experiment.E) error {
	out, err := x.cliExec(e, "grep -rlI 'PRIVATE KEY' /root /home /etc /tmp /var /run 2>/dev/null | wc -l")
	if err != nil {
		return err
	}
	n, err := strconv.Atoi(out)
	if err != nil {
		return fmt.Errorf("count %q: %w", out, err)
	}
	e.Measure("key-in-guest", float64(n), "count")
	if n > 0 {
		return fmt.Errorf("%d private key file(s) in the guest", n)
	}
	return nil
}

// recordRights logs the owner, the mode, and the users who can reach the
// socket, on the host and in the guest. Exit codes of ssh-add: 0 keys listed,
// 1 agent without keys (reachable), 2 agent not reachable.
func (x *SSHAgent) recordRights(e *experiment.E) error {
	host, err := e.Exec("ls", "ls", "-ln", x.sock)
	if err != nil {
		return fmt.Errorf("host socket: %w", err)
	}
	e.Log("host socket rights path=%s ls=%q", x.sock, strings.TrimSpace(host))
	guest, err := x.cliExec(e, fmt.Sprintf("stat -c '%%U:%%G %%a %%F' %s", shQuote(x.guestSock)))
	if err != nil {
		return fmt.Errorf("guest socket: %w", err)
	}
	e.Log("guest socket rights path=%s owner:group mode type=%q", x.guestSock, guest)
	users, err := x.cliExec(e, fmt.Sprintf(`for u in $(awk -F: '$7 !~ /nologin|false/ {print $1}' /etc/passwd); do `+
		`rc=$(su -s /bin/sh -c "SSH_AUTH_SOCK=%s ssh-add -l >/dev/null 2>&1; echo \$?" "$u" 2>/dev/null | tail -1); `+
		`echo "$u=$rc"; done`, x.guestSock))
	if err != nil {
		return fmt.Errorf("users: %w", err)
	}
	e.Log("guest users ssh-add exit code: %s", strings.ReplaceAll(users, "\n", " "))
	return nil
}

// cliExec runs a shell command in the micro-VM created with the CLI.
// SDK gap: ssh-agent. The lab helpers only reach micro-VMs created by the SDK.
func (x *SSHAgent) cliExec(e *experiment.E, cmd string) (string, error) {
	out, err := e.Exec("exec "+x.machine, "smolvm", "machine", "exec", "--name", x.machine,
		"--timeout", "60s", "--", "sh", "-c", cmd)
	return strings.TrimSpace(out), err
}

// Teardown stops and deletes the CLI micro-VM, kills the test agent, and
// removes the host temporary directory.
func (x *SSHAgent) Teardown(e *experiment.E) {
	if x.created {
		if _, err := e.Exec("smolvm", "smolvm", "machine", "stop", "--name", x.machine, "--force"); err != nil {
			e.Debug("stop %s: %v", x.machine, err)
		}
		if _, err := e.Exec("smolvm", "smolvm", "machine", "delete", "--name", x.machine, "--force"); err != nil {
			e.Warn("delete %s: %v", x.machine, err)
		}
	}
	cleanupPrefix(e, "lb-t25-")
	if x.pid != "" {
		if _, err := e.Exec("kill", "kill", x.pid); err != nil {
			e.Warn("kill test agent pid=%s: %v", x.pid, err)
		}
	}
	removeDir(e, x.dir)
}

// agentPID returns the SSH_AGENT_PID value of the output of ssh-agent -s.
func agentPID(out string) string {
	for _, f := range strings.FieldsFunc(out, func(r rune) bool { return r == ';' || r == '\n' }) {
		if v, ok := strings.CutPrefix(strings.TrimSpace(f), "SSH_AGENT_PID="); ok {
			return v
		}
	}
	return ""
}
