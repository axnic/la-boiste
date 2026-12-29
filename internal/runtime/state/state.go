// Package state is the state directory of one environment and the lock of its
// daemon. It names the files of the directory; it does not read the
// configuration.
package state

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gofrs/flock"
)

// Dir is the state directory: $XDG_RUNTIME_DIR/la-boiste/<name>, or
// ~/.local/state/la-boiste/<name>.
type Dir string

// Open returns the state directory of an environment. Create makes it.
func Open(name string) (Dir, error) {
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}

		base = filepath.Join(home, ".local", "state")
	}

	return Dir(filepath.Join(base, "la-boiste", name)), nil
}

// Create makes the directory, private to the user (0700).
func (d Dir) Create() error {
	if err := os.MkdirAll(string(d), 0o700); err != nil {
		return err
	}

	return os.Chmod(string(d), 0o700)
}

// Path is the path of a file of the directory.
func (d Dir) Path(name string) string { return filepath.Join(string(d), name) }

// Read returns the text of a file of the directory without its surrounding
// white space. An error from the file system comes with whatever text was read.
func (d Dir) Read(name string) (string, error) {
	b, err := os.ReadFile(d.Path(name))

	return strings.TrimSpace(string(b)), err
}

// Files of the directory.
const (
	Frozen      = "frozen.json"       // resolved configuration of the last start
	ImageRef    = "image"             // msb reference of the image built by start
	KnownHosts  = "guest_known_hosts" // /etc/ssh/ssh_known_hosts of the sandbox, resolved by start
	DaemonLog   = "daemon.log"
	SandboxHash = "sandbox.hash" // hash of the configuration the sandbox was created with
	Ready       = "ready"
	Reminded    = "reminded.json" // the firstStart reminders that start showed
	StartError  = "start_error"   // the error that the daemon gets at each try to make the sandbox ready
	lockFile    = "daemon.lock"
	rebuildLock = "rebuild.lock"
	SSHConfig   = "ssh_config"
	LoginKey    = "login_key"
	HostKey     = "host_key"    // private host key of the msb SSH server: kept across a rebuild, see msb.InstallHostKey
	Control     = "daemon.sock" // the daemon answers the setup of the sandbox and the state of its services here
)

// States of a Health.
const (
	ServiceRunning  = "running"  // the last provisioning of the service succeeded
	ServiceStarting = "starting" // not provisioned in the current MicroVM yet
	ServiceFailed   = "failed"   // its last provisioning failed: see Error
)

// States of a Setup.
const (
	SetupDone    = "done"    // the last setup of the sandbox succeeded
	SetupPending = "pending" // not set up in the current MicroVM yet
	SetupFailed  = "failed"  // its last setup failed: see Error
)

// Answer is what the daemon writes, as JSON, on each connection to Control.
type Answer struct {
	Setup    Setup    `json:"setup"`    // the setup of the inside of the sandbox
	Services []Health `json:"services"` // in the order of start
}

// Setup is the outcome of the setup of the inside of the sandbox: the step
// that follows each (re)start of the MicroVM.
type Setup struct {
	State string `json:"state"`           // SetupDone, SetupPending or SetupFailed
	Error string `json:"error,omitempty"` // why the last setup failed
}

// Health is the state of one service of the daemon.
type Health struct {
	Name    string         `json:"name"`
	State   string         `json:"state"`            // ServiceRunning, ServiceStarting or ServiceFailed
	Detail  string         `json:"detail,omitempty"` // what the service tells about itself, one line
	Error   string         `json:"error,omitempty"`  // why the last provisioning failed
	Servers []ServerHealth `json:"servers,omitempty"`

	// Counters since the start of the daemon (registry service only).
	Requests int64 `json:"requests,omitempty"` // requests of the VM to the registry proxy
	Bytes    int64 `json:"bytes,omitempty"`    // bytes of the answers sent to the VM
}

// The states of an MCP server.
const (
	ServerIdle     = "idle" // stdio: no process now
	ServerStarting = "starting"
	ServerUp       = "up"
	ServerDead     = "dead" // the last start failed, or the HTTP process ended
)

// ServerHealth is the state of one MCP server, as the daemon sees it.
type ServerHealth struct {
	Name  string `json:"name"`
	State string `json:"state"`          // a Server constant
	HTTP  bool   `json:"http,omitempty"` // one process for all the connections; `start` runs it again

	// Processes is the running stdio processes, one for each connection.
	Processes int `json:"processes,omitempty"`
}

// held is never read and never unlocked: it keeps the lock file open while the
// process lives. Without it, the GC could close the file and free the lock.
var held *flock.Flock //nolint:unused // see above

// Lock takes the lock of the daemon, or fails when another process holds it.
func (d Dir) Lock() error {
	fl := flock.New(d.Path(lockFile))
	if ok, err := fl.TryLock(); err != nil || !ok {
		return errors.New("another daemon runs for this sandbox")
	}

	os.WriteFile(d.Path(lockFile), []byte(strconv.Itoa(os.Getpid())), 0o600) //nolint:errcheck // the PID is information only

	held = fl

	return nil
}

// LockRebuild takes the rebuild lock, so that no connection restarts the daemon
// until unlock. It waits for the connections that hold LockRevive.
func (d Dir) LockRebuild(ctx context.Context) (unlock func(), err error) {
	if err := d.Create(); err != nil {
		return nil, err
	}

	fl := flock.New(d.Path(rebuildLock))
	if _, err := fl.TryLockContext(ctx, readyPoll); err != nil {
		return nil, fmt.Errorf("take the rebuild lock: %w", err)
	}

	return func() { fl.Unlock() }, nil //nolint:errcheck,gosec // the exit of the process frees it too
}

// LockRevive takes the shared side of the rebuild lock, for a connection that
// can restart the daemon. It fails while a rebuild runs.
func (d Dir) LockRevive() (unlock func(), err error) {
	fl := flock.New(d.Path(rebuildLock))

	ok, err := fl.TryRLock()
	if err != nil {
		return nil, fmt.Errorf("take the rebuild lock: %w", err)
	}

	if !ok {
		return nil, errors.New("a rebuild of this sandbox runs: connect again when it ends")
	}

	return func() { fl.Unlock() }, nil //nolint:errcheck,gosec // the exit of the process frees it too
}

// Alive reports whether a daemon holds the lock, and its PID.
func (d Dir) Alive() (bool, int) {
	if _, err := os.Stat(d.Path(lockFile)); err != nil {
		return false, 0
	}

	fl := flock.New(d.Path(lockFile))
	if ok, _ := fl.TryLock(); ok {
		fl.Unlock() //nolint:errcheck // probe only

		return false, 0
	}
	s, _ := d.Read(lockFile)
	pid, _ := strconv.Atoi(s)

	return true, pid
}

// WriteFile writes a file of the directory, atomically.
func (d Dir) WriteFile(name string, data []byte) error {
	tmp := d.Path(name + ".tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}

	return os.Rename(tmp, d.Path(name))
}

// Exists reports whether a file of the directory exists.
func (d Dir) Exists(name string) bool {
	_, err := os.Stat(d.Path(name))

	return err == nil
}

// readyPoll is how often WaitReady looks for the ready file.
const readyPoll = 200 * time.Millisecond

// ErrNotReady says that the daemon runs and cannot make the sandbox ready: each
// try gets the same error.
var ErrNotReady = errors.New("sandbox not ready")

// WaitReady waits until the daemon holds its lock and has written the ready
// file. It stops when the daemon writes StartError, when ctx is done or after
// timeout.
func (d Dir) WaitReady(ctx context.Context, timeout time.Duration) error {
	ticker := time.NewTicker(readyPoll)
	defer ticker.Stop()

	deadline := time.NewTimer(timeout)
	defer deadline.Stop()

	for {
		if alive, _ := d.Alive(); alive {
			if d.Exists(Ready) {
				return nil
			}

			if message, err := d.Read(StartError); err == nil && message != "" {
				return fmt.Errorf("%w: %s (see %s)", ErrNotReady, message, d.Path(DaemonLog))
			}
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for the daemon: %w", ctx.Err())
		case <-deadline.C:
			return fmt.Errorf("daemon not ready after %ds (see %s)", int(timeout/time.Second), d.Path(DaemonLog))
		case <-ticker.C:
		}
	}
}
