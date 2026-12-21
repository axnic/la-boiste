package daemon

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// Route links a host Unix socket to a vsock port of the MicroVM. A guest relay
// (cmd/lbguest) links the vsock port to a local address in the MicroVM.
type Route struct {
	HostSocket string
	Port       uint32
}

// Service is one thing the daemon serves to the sandbox: the registry proxy,
// the SSH agent filter, the MCP aggregator. The daemon calls the methods in
// this order: Start once, then Provision after every (re)start of the MicroVM.
type Service interface {
	Name() string
	// Start opens the host sockets (in the state directory, mode 0600) and
	// returns their routes. The routes go to the MicroVM when it is created.
	Start(ctx context.Context) ([]Route, error)
	// Provision makes the service work inside the MicroVM. It is idempotent:
	// the daemon calls it again after each failure and each restart of the
	// MicroVM. restart is true on the first call of a new daemon: the
	// connections of the previous daemon are dead (see Guest.Relay).
	Provision(ctx context.Context, g *Guest, restart bool) error
	// Close closes the sockets. It never stops the MicroVM.
	Close()
}

// Guest is the MicroVM, as the services see it.
type Guest struct {
	SB *ms.Sandbox
	// Binary is the lbguest program for the MicroVM (linux/arm64). Set by the
	// daemon from internal/guestbin.
	Binary []byte
}

// GuestBin is where lbguest lives in the MicroVM.
const GuestBin = "/opt/lb/lbguest"

// Result is the outcome of a command in the MicroVM.
type Result struct {
	Stdout, Stderr string
	Code           int
}

func (r Result) Out() string { return strings.TrimSpace(r.Stdout + r.Stderr) }

// Exec runs a shell command. A command that fails is not an error: read Code.
func (g *Guest) Exec(ctx context.Context, cmd string, timeout time.Duration) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	o, err := g.SB.Exec(ctx, "sh", []string{"-c", cmd}, ms.WithExecTimeout(timeout))
	if err != nil {
		return Result{}, err
	}
	return Result{o.Stdout(), o.Stderr(), o.ExitCode()}, nil
}

// Shq quotes s for sh.
func Shq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Sh runs a shell command (2 minutes at most) and fails on a non-zero code.
func (g *Guest) Sh(ctx context.Context, cmd string) error {
	r, err := g.Exec(ctx, cmd, 2*time.Minute)
	if err == nil && r.Code != 0 {
		err = fmt.Errorf("%q: exit %d: %s", cmd, r.Code, trunc(r.Out()))
	}
	return err
}

// WriteFile writes a file in the MicroVM. The directory must exist.
func (g *Guest) WriteFile(ctx context.Context, path string, data []byte) error {
	return g.SB.FS().Write(ctx, path, data)
}

// InstallBinary installs lbguest when its size differs. A MicroVM killed before
// the page cache reached the disk comes back with an empty file.
func (g *Guest) InstallBinary(ctx context.Context) error {
	if len(g.Binary) == 0 {
		return fmt.Errorf("no lbguest binary (run: mise run build)")
	}
	r, err := g.Exec(ctx, fmt.Sprintf("test \"$(stat -c %%s %s 2>/dev/null)\" = %d", GuestBin, len(g.Binary)), time.Minute)
	if err != nil || r.Code == 0 {
		return err
	}
	if err := g.Sh(ctx, "mkdir -p /opt/lb /run/lb && chmod 711 /run/lb"); err != nil {
		return err
	}
	if err := g.WriteFile(ctx, GuestBin+".new", g.Binary); err != nil {
		return err
	}
	return g.Sh(ctx, "chmod 755 "+GuestBin+".new && sync "+GuestBin+".new && mv "+GuestBin+".new "+GuestBin+" && sync")
}

// Relay makes sure `lbguest <args>` runs in the MicroVM, one process per vsock
// port. restart kills the relay of a previous daemon first: msb does not tell
// the guest that the host side of a connection died, and a killed relay closes
// its guest connections.
func (g *Guest) Relay(ctx context.Context, args string, port uint32, restart bool) error {
	pid := fmt.Sprintf("/run/lb/relay-%d.pid", port)
	// The check reads /proc, not kill -0: a zombie has no command line, and
	// after a restart of the MicroVM the PID can belong to another process.
	// The command line must be exactly the relay's: the `sh -c` that runs this
	// check has the same text inside, and can get the recorded PID after a reboot.
	alive := fmt.Sprintf("test -s %s && [ \"$(tr '\\0' ' ' < /proc/$(cat %s)/cmdline 2>/dev/null)\" = %q ]", pid, pid, GuestBin+" "+args+" ")
	if restart {
		if err := g.Sh(ctx, fmt.Sprintf("mkdir -p /run/lb; if %[1]s; then kill $(cat %[2]s); i=0; while %[1]s && [ $i -lt 50 ]; do sleep 0.1; i=$((i+1)); done; fi; true", alive, pid)); err != nil {
			return err
		}
	}
	return g.Sh(ctx, fmt.Sprintf("mkdir -p /run/lb; { %s; } || { %s %s > /var/log/lb-relay-%d.log 2>&1 & echo $! > %s; }", alive, GuestBin, args, port, pid))
}

func trunc(s string) string { return Trunc(s, 300) }

// Trunc trims s and cuts it to n bytes, with "..." when cut. For logs and
// error messages.
func Trunc(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

// FreePort returns a TCP port free on 127.0.0.1 at the time of the call.
func FreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// ListenUnix opens a Unix socket (mode 0600). The caller removes it on close.
func ListenUnix(path string) (net.Listener, error) {
	os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	return ln, os.Chmod(path, 0o600)
}
