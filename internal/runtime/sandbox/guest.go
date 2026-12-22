package sandbox

import (
	"context"
	_ "embed" // lbguest.bin
	"errors"
	"fmt"
	"strings"
	"time"

	"la-boiste/internal/runtime/msb"
)

// lbguest is the guest program (cmd/lbguest, linux/arm64) that InstallBinary
// copies into the MicroVM. `mise run build` compiles it into lbguest.bin.
//
//go:embed lbguest.bin
var lbguest []byte

// GuestBin is where lbguest lives in the MicroVM.
const GuestBin = "/opt/lb/lbguest"

// errNoBinary says that lbguest.bin was empty at build time.
var errNoBinary = errors.New("no lbguest binary (run: mise run build)")

// Guest is the MicroVM, as the services of the daemon see it.
type Guest struct {
	VM *msb.Sandbox
}

// Close releases the handle on the MicroVM. The MicroVM keeps running.
func (g *Guest) Close() error { return g.VM.Close() }

// Result is the outcome of a command in the MicroVM.
type Result struct {
	Stdout, Stderr string
	Code           int
}

// Out is stdout then stderr, trimmed: for messages.
func (r Result) Out() string { return strings.TrimSpace(r.Stdout + r.Stderr) }

// Exec runs a shell command. A command that fails is not an error: read Code.
func (g *Guest) Exec(ctx context.Context, cmd string, timeout time.Duration) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	o, err := g.VM.Exec(ctx, "sh", []string{"-c", cmd}, timeout)
	if err != nil {
		return Result{}, err
	}
	return Result(o), nil
}

// Sh runs a shell command (2 minutes at most) and fails on a non-zero code.
func (g *Guest) Sh(ctx context.Context, cmd string) error {
	r, err := g.Exec(ctx, cmd, 2*time.Minute)
	if err == nil && r.Code != 0 {
		err = fmt.Errorf("%q: exit %d: %s", cmd, r.Code, Trunc(r.Out(), 300))
	}
	return err
}

// WriteFile writes a file in the MicroVM. The directory must exist.
func (g *Guest) WriteFile(ctx context.Context, path string, data []byte) error {
	return g.VM.WriteFile(ctx, path, data)
}

// InstallBinary installs lbguest when its size differs. A MicroVM killed before
// the page cache reached the disk comes back with an empty file.
func (g *Guest) InstallBinary(ctx context.Context) error {
	if len(lbguest) == 0 {
		return errNoBinary
	}
	r, err := g.Exec(ctx, fmt.Sprintf("test \"$(stat -c %%s %s 2>/dev/null)\" = %d", GuestBin, len(lbguest)), time.Minute)
	if err != nil || r.Code == 0 {
		return err
	}
	if err := g.Sh(ctx, "mkdir -p /opt/lb /run/lb && chmod 711 /run/lb"); err != nil {
		return err
	}
	if err := g.WriteFile(ctx, GuestBin+".new", lbguest); err != nil {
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

// Shq quotes s for sh.
func Shq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Trunc trims s and cuts it to n bytes, with "..." when cut. For logs and
// error messages.
func Trunc(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}
