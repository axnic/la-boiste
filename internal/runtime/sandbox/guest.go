package sandbox

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"la-boiste/internal/runtime/guestproto"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/sh"
)

// lbguestDir holds lbguest/lbguest-<GOARCH>.bin, the guest program
// (cmd/lbguest, linux, static) that InstallBinary copies into the MicroVM. The
// guest has the architecture of the Host, so the CLI picks the file of its own
// GOARCH. `mise run build` compiles one file for each architecture there. The contract between the Host and lbguest is in the
// package documentation of cmd/lbguest.
//
// The pattern is the directory, not the file: git keeps lbguest/.gitkeep, so
// go build, go vet and the linters work on a clone where the files are not
// built. A binary without its file gets errNoBinary at the first start.
// ponytail: each CLI embeds the files of all the architectures (about 2 MB
// each); a file per GOARCH with a build tag saves it if the size matters.
//
//go:embed all:lbguest
var lbguestDir embed.FS

// lbguestBinary is the content of the file of the Host architecture, empty
// when it is not built.
var lbguestBinary, _ = lbguestDir.ReadFile(lbguestFile(runtime.GOARCH))

// lbguestFile is the name of the lbguest file for the architecture goarch.
func lbguestFile(goarch string) string { return "lbguest/lbguest-" + goarch + ".bin" }

const (
	// GuestPath is where lbguest lives in the MicroVM.
	GuestPath = "/opt/lb/lbguest"
	// lbguestPath is where lbguest lives in the MicroVM.
	lbguestPath = GuestPath
	// runDir holds the PID files of the relays and the sockets for the agent.
	runDir = "/run/lb"
)

// errNoBinary says that the lbguest file was not built, or was empty, at build time.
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
	if len(lbguestBinary) == 0 {
		return errNoBinary
	}

	r, err := g.Exec(ctx, fmt.Sprintf("test \"$(stat -c %%s %s 2>/dev/null)\" = %d", lbguestPath, len(lbguestBinary)), time.Minute)
	if err != nil {
		return fmt.Errorf("check lbguest: %w", err)
	}

	if r.Code == 0 {
		return nil
	}

	if err := g.Sh(ctx, "mkdir -p /opt/lb "+runDir+" && chmod 711 "+runDir); err != nil {
		return fmt.Errorf("install lbguest: %w", err)
	}

	if err := g.WriteFile(ctx, lbguestPath+".new", lbguestBinary); err != nil {
		return fmt.Errorf("install lbguest: %w", err)
	}

	if err := g.Sh(ctx, "chmod 755 "+lbguestPath+".new && sync "+lbguestPath+".new && mv "+lbguestPath+".new "+lbguestPath+" && sync"); err != nil {
		return fmt.Errorf("install lbguest: %w", err)
	}

	return nil
}

// RelayTCP makes sure that lbguest relays the TCP address (host:port) of the
// MicroVM to the vsock port. See relay for restart.
func (g *Guest) RelayTCP(ctx context.Context, address string, port uint32, restart bool) error {
	return g.relay(ctx, guestproto.RelayTCP, address, port, restart)
}

// RelayUnix makes sure that lbguest relays the Unix socket path (mode 0600) of
// the MicroVM to the vsock port. See relay for restart.
func (g *Guest) RelayUnix(ctx context.Context, path string, port uint32, restart bool) error {
	return g.relay(ctx, guestproto.RelayUnix, path, port, restart)
}

// LinkBinary links lbguest at path, so that the agent finds it in its PATH.
func (g *Guest) LinkBinary(ctx context.Context, path string) error {
	return g.Sh(ctx, "mkdir -p "+sh.Quote(filepath.Dir(path))+" && ln -sf "+lbguestPath+" "+sh.Quote(path))
}

// RelayMCP stops the MCP relays of the MicroVM, then starts one relay for each
// port: `lbguest mcp relay PORT NAME`. A relay that does not stay up is an
// error, with its log; the other relays start anyway.
func (g *Guest) RelayMCP(ctx context.Context, ports map[int]string) error {
	if err := g.Sh(ctx, stopMCPRelays()); err != nil {
		return fmt.Errorf("stop the MCP relays: %w", err)
	}

	var errs []error

	for _, port := range slices.Sorted(maps.Keys(ports)) {
		if err := g.Sh(ctx, startMCPRelay(port, ports[port])); err != nil {
			errs = append(errs, fmt.Errorf("start the relay of the MCP server %s on port %d: %w", ports[port], port, err))
		}
	}

	return errors.Join(errs...)
}

// stopMCPRelays is the shell command that stops the MCP relays. A PID file
// stays on the disk after a restart of the MicroVM, and its PID can then belong
// to another process: only an MCP relay is killed.
func stopMCPRelays() string {
	isRelay := fmt.Sprintf("case \"$(tr '\\0' ' ' 2>/dev/null < /proc/$p/cmdline)\" in \"%s %s %s \"*) true;; *) false;; esac",
		lbguestPath, guestproto.MCP, guestproto.MCPRelay)

	return fmt.Sprintf("mkdir -p %[1]s; for f in %[1]s/mcp-*.pid; do [ -f \"$f\" ] || continue; p=$(cat \"$f\"); "+
		"if %[2]s; then kill $p; i=0; while %[2]s && [ $i -lt 50 ]; do sleep 0.1; i=$((i+1)); done; fi; rm -f \"$f\"; done", runDir, isRelay)
}

// startMCPRelay is the shell command that starts one relay, then checks that it
// stays up: lbguest ends at once when it cannot listen. A process that ended
// has an empty command line.
func startMCPRelay(port int, name string) string {
	log := fmt.Sprintf("/var/log/lb-mcp-%d.log", port)

	return fmt.Sprintf("%s %s %s %d %s > %s 2>&1 & p=$!; echo $p > %s/mcp-%d.pid; sleep 0.3; "+
		"[ -n \"$(tr '\\0' ' ' 2>/dev/null < /proc/$p/cmdline)\" ] || { cat %s >&2; exit 1; }",
		lbguestPath, guestproto.MCP, guestproto.MCPRelay, port, sh.Quote(name), log, runDir, port, log)
}

// relay makes sure that `lbguest command address port` runs in the MicroVM,
// one process per vsock port. restart kills the relay of a previous daemon
// first: msb does not tell the guest that the host side of a connection died,
// and a killed relay closes its guest connections.
func (g *Guest) relay(ctx context.Context, command, address string, port uint32, restart bool) error {
	cmdline := fmt.Sprintf("%s %s %s %d", lbguestPath, command, address, port)
	pid := fmt.Sprintf("%s/relay-%d.pid", runDir, port)
	// The check reads /proc, not kill -0: a zombie has no command line, and
	// after a restart of the MicroVM the PID can belong to another process.
	// The command line must be exactly the relay's: the `sh -c` that runs this
	// check has the same text inside, and can get the recorded PID after a reboot.
	alive := fmt.Sprintf("test -s %s && [ \"$(tr '\\0' ' ' < /proc/$(cat %s)/cmdline 2>/dev/null)\" = %q ]", pid, pid, cmdline+" ")
	if restart {
		if err := g.Sh(ctx, fmt.Sprintf("mkdir -p %[3]s; if %[1]s; then kill $(cat %[2]s); i=0; while %[1]s && [ $i -lt 50 ]; do sleep 0.1; i=$((i+1)); done; fi; true", alive, pid, runDir)); err != nil {
			return fmt.Errorf("stop the old relay of vsock port %d: %w", port, err)
		}
	}

	if err := g.Sh(ctx, relayStart(command, address, cmdline, alive, pid, port)); err != nil {
		return fmt.Errorf("start the relay of vsock port %d: %w", port, err)
	}

	return nil
}

// relayStart is the shell command that starts the relay unless it runs (alive
// is its test). /run lives on the disk of the MicroVM: the socket of the last
// boot, or of a relay that was killed, is still there. A caller that waits for
// the socket must wait for the new one, so a unix relay removes the old one first.
func relayStart(command, address, cmdline, alive, pid string, port uint32) string {
	clean := ""
	if command == guestproto.RelayUnix {
		clean = "rm -f " + sh.Quote(address) + "; "
	}

	return fmt.Sprintf("mkdir -p %s; { %s; } || { %s%s > /var/log/lb-relay-%d.log 2>&1 & echo $! > %s; }", runDir, alive, clean, cmdline, port, pid)
}

// Trunc trims s and cuts it to n bytes, with "..." when cut. For logs and
// error messages.
func Trunc(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n] + "..."
	}

	return s
}
