package integration

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	experiment "la-boiste/experimentations/sdk"

	"la-boiste/experimentations/microsandbox/lab"
)

// vsockPort is the guest-side vsock port that the SDK routes to the agent socket.
const vsockPort = 5000

// t25Principal is the identity of the test key in the allowed signers file.
const t25Principal = "lb-t25@example.invalid"

// SSHAgent is experimentation T25: the guest signs through the SSH agent of the
// Mac, reached by a vsock route. The private key never enters the guest.
type SSHAgent struct {
	experiment.Info
	dir      string  // Mac temporary directory: agent socket, key, signature
	sock     string  // agent socket on the Mac, routed to the guest by vsock
	agentPID string  // pid of the test agent, killed in Teardown
	key      string  // private key of the test (Mac only, loaded in the agent)
	pub      string  // public key line of the test key
	vm       *lab.VM // guest, created with the vsock route
}

var _ = experiment.Register(&SSHAgent{Info: experiment.Info{
	ID: "T25", Name: "ssh-agent", Domain: "integration",
	Description: "The guest signs through the host SSH agent without a key copy. The socket access rights are recorded.",
}})

// Compile-time check: a typo in Teardown would otherwise be ignored.
var _ experiment.Teardowner = (*SSHAgent)(nil)

// Run is the body of T25.
func (x *SSHAgent) Run(e *experiment.E) {
	c := &chain{e: e}

	c.Step("start-host-agent", func() error {
		dir, err := hostTemp("lb-t25-")
		if err != nil {
			return err
		}
		x.dir = dir
		x.sock = filepath.Join(dir, "agent.sock")
		key, pub, err := newTestKey(e, dir, "lb-t25")
		if err != nil {
			return err
		}
		x.key, x.pub = key, pub
		// ssh-agent without -D forks into the background and prints its pid.
		out, err := e.Exec("ssh-agent", "ssh-agent", "-a", x.sock)
		if err != nil {
			return fmt.Errorf("ssh-agent: %w", err)
		}
		if x.agentPID, err = agentPID(out); err != nil {
			return err
		}
		if _, err := agentCmd(e, x.sock, key); err != nil {
			return fmt.Errorf("ssh-add test key: %w", err)
		}
		loaded, err := agentCmd(e, x.sock, "-l")
		if err != nil {
			return fmt.Errorf("ssh-add -l: %w", err)
		}
		e.Log("test agent pid=%s socket=%s keys=%s", x.agentPID, x.sock, strings.TrimSpace(loaded))
		return nil
	})

	c.Step("expose-socket", func() error {
		name := "lb-t25-guest"
		ctx, cancel := context.WithTimeout(context.Background(), vmTimeout)
		defer cancel()
		var err error
		x.vm, err = lab.Create(ctx, e, lab.Options{Name: name, Vsock: []lab.Vsock{{HostSocket: x.sock, Port: vsockPort}}})
		if err != nil {
			return fmt.Errorf("create %s with vsock: %w", name, err)
		}
		e.Log("vsock route host=%s guest=vsock:2:%d", x.sock, vsockPort)
		out, err := guestOK(x.vm, "apk add --no-cache openssh-keygen socat > /tmp/apk.log 2>&1; rc=$?; tail -n 3 /tmp/apk.log; exit $rc", pkgTimeout)
		if err != nil {
			return fmt.Errorf("apk add: %w", err)
		}
		e.Log("guest packages out=%q", strings.TrimSpace(out))
		dev, err := guestOK(x.vm, "ls -l /dev/vsock; socat -V | grep -i vsock | head -n 1", cmdTimeout)
		if err != nil {
			return fmt.Errorf("check vsock in guest: %w", err)
		}
		e.Log("guest vsock %s", strings.ReplaceAll(strings.TrimSpace(dev), "\n", " | "))
		return nil
	})

	c.Step("run-signing-op", func() error {
		pubPath := "/tmp/lb-t25.pub" // public key only: the signature is made by the agent
		setup := fmt.Sprintf(`(socat UNIX-LISTEN:/tmp/agent.sock,fork VSOCK-CONNECT:2:%d >/tmp/socat.log 2>&1 &)
sleep 1
printf '%%s\n' '%s' > %s
echo "lb-t25 signed data" > /tmp/data.txt`, vsockPort, x.pub, pubPath)
		if _, err := guestOK(x.vm, setup, cmdTimeout); err != nil {
			return fmt.Errorf("start vsock bridge: %w", err)
		}
		_, signErr := guestOK(x.vm, fmt.Sprintf("SSH_AUTH_SOCK=/tmp/agent.sock ssh-keygen -Y sign -n lb-test -f %s /tmp/data.txt", pubPath), cmdTimeout)
		if signErr != nil {
			logs, _ := guestOK(x.vm, "tail -n 5 /tmp/socat.log", cmdTimeout)
			e.Log("socat log on sign failure: %s", strings.TrimSpace(logs))
			e.Measure("signature-ok", 0, "bool")
			return fmt.Errorf("sign through the agent: %w", signErr)
		}
		sig, err := guestOK(x.vm, "cat /tmp/data.txt.sig", cmdTimeout)
		if err != nil {
			return fmt.Errorf("read signature: %w", err)
		}
		// Verification on the Mac: the signature and the data come back as text.
		data := "lb-t25 signed data\n"
		dataPath := filepath.Join(x.dir, "data.txt")
		sigPath := filepath.Join(x.dir, "data.txt.sig")
		allowed := filepath.Join(x.dir, "allowed_signers")
		if err := os.WriteFile(dataPath, []byte(data), 0o600); err != nil {
			return fmt.Errorf("write data: %w", err)
		}
		if err := os.WriteFile(sigPath, []byte(sig), 0o600); err != nil {
			return fmt.Errorf("write signature: %w", err)
		}
		if err := os.WriteFile(allowed, []byte(t25Principal+" "+x.pub+"\n"), 0o600); err != nil {
			return fmt.Errorf("write allowed signers: %w", err)
		}
		_, verifyErr := e.Exec("sh", "sh", "-c", fmt.Sprintf("ssh-keygen -Y verify -f %s -I %s -n lb-test -s %s < %s", allowed, t25Principal, sigPath, dataPath))
		ok := verifyErr == nil
		e.Measure("signature-ok", b2f(ok), "bool")
		if !ok {
			return fmt.Errorf("verify the signature on the Mac: %w", verifyErr)
		}
		return nil
	})

	c.Step("check-no-key-in-guest", func() error {
		out, err := guestOK(x.vm, t25KeyScanCmd+"; true", cmdTimeout)
		if err != nil {
			return fmt.Errorf("scan guest: %w", err)
		}
		var found []string
		for _, line := range strings.Split(out, "\n") {
			if strings.TrimSpace(line) != "" {
				found = append(found, line)
			}
		}
		e.Measure("key-in-guest", float64(len(found)), "count")
		e.Log("guest files with a private key marker: %q", found)
		if len(found) > 0 {
			return fmt.Errorf("%d private key file(s) in the guest", len(found))
		}
		return nil
	})

	c.Step("record-socket-rights", func() error {
		host, err := e.Exec("stat", "/usr/bin/stat", "-f", "%Su %Sg %Sp", x.sock)
		if err != nil {
			return fmt.Errorf("stat host socket: %w", err)
		}
		hf := strings.Fields(host)
		if len(hf) == 3 {
			e.Log("host socket owner=%s group=%s mode=%s: read only by the user of the Mac and the VM process, guest users reach it only through the vsock route", hf[0], hf[1], hf[2])
		}
		guest, err := guestOK(x.vm, "stat -c '%U %G %a' /tmp/agent.sock; cut -d: -f1,3 /etc/passwd", cmdTimeout)
		if err != nil {
			return fmt.Errorf("stat guest socket: %w", err)
		}
		lines := strings.Split(strings.TrimSpace(guest), "\n")
		gf := strings.Fields(lines[0])
		if len(gf) != 3 {
			return fmt.Errorf("unexpected stat output %q", lines[0])
		}
		mode, err := strconv.ParseInt(gf[2], 8, 32)
		if err != nil {
			return fmt.Errorf("guest socket mode %q: %w", gf[2], err)
		}
		e.Log("guest socket owner=%s group=%s mode=%s: connect allowed to %s", gf[0], gf[1], gf[2], socketAccess(gf[0], gf[1], mode))
		e.Log("guest accounts name:uid=%q", strings.Join(lines[1:], " "))
		return nil
	})
}

// Teardown kills the test agent, removes the micro-VM and the Mac directory, after any outcome.
func (x *SSHAgent) Teardown(e *experiment.E) {
	if x.agentPID != "" {
		if _, err := e.Exec("kill", "kill", x.agentPID); err != nil {
			e.Warn("kill agent pid=%s err=%v", x.agentPID, err)
		}
	}
	teardownVMs(e, "lb-t25-")
	removeHostDir(e, x.dir)
}

// agentCmd runs an ssh-add command on the Mac against the agent socket sock.
func agentCmd(e *experiment.E, sock string, args ...string) (string, error) {
	return e.Exec("ssh-add", "env", append([]string{"SSH_AUTH_SOCK=" + sock, "ssh-add"}, args...)...)
}

// agentPID returns the pid printed by ssh-agent ("SSH_AGENT_PID=123; export ...").
func agentPID(out string) (string, error) {
	const key = "SSH_AGENT_PID="
	i := strings.Index(out, key)
	if i < 0 {
		return "", fmt.Errorf("ssh-agent pid not found in %q", out)
	}
	rest := out[i+len(key):]
	if j := strings.IndexAny(rest, "; \n"); j >= 0 {
		rest = rest[:j]
	}
	if _, err := strconv.Atoi(rest); err != nil {
		return "", fmt.Errorf("ssh-agent pid %q: %w", rest, err)
	}
	return rest, nil
}

// socketAccess says which guest accounts can connect to a socket file, from its
// owner, group and octal mode (connecting to a Unix socket needs write access).
func socketAccess(owner, group string, mode int64) string {
	switch {
	case mode&0o002 != 0:
		return "every guest account (others write bit set)"
	case mode&0o020 != 0:
		return fmt.Sprintf("owner %s and the members of group %s (group write bit)", owner, group)
	case mode&0o200 != 0:
		return fmt.Sprintf("owner %s only", owner)
	}
	return "nobody (no write bit)"
}

// t25KeyScanCmd is the T12 scan with a line-start marker, without the program
// directories: ssh-keygen and libcrypto contain the text 'PRIVATE KEY' without holding a key.
const t25KeyScanCmd = `find / -xdev \( -path /proc -o -path /sys -o -path /dev -o -path /usr/bin -o -path /usr/lib -o -path /lib \) -prune -o -type f -size -1024k -exec grep -l '^-----BEGIN .*PRIVATE KEY' {} + 2>/dev/null`
