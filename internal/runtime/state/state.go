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

// ReadTrim reads a file as text without its surrounding white space.
func ReadTrim(path string) (string, error) {
	b, err := os.ReadFile(path)

	return strings.TrimSpace(string(b)), err
}

// F is the path of a file of the directory.
func (d Dir) F(name string) string { return filepath.Join(string(d), name) }

// Files of the directory.
const (
	Frozen      = "frozen.json" // resolved configuration of the last start
	ImageRef    = "image"       // msb reference of the image built by start
	DaemonLog   = "daemon.log"
	SandboxHash = "sandbox.hash" // hash of the configuration the sandbox was created with
	Ready       = "ready"
	lockFile    = "daemon.lock"
	SSHConfig   = "ssh_config"
	LoginKey    = "login_key"
)

// held is never read and never unlocked: it keeps the lock file open while the
// process lives. Without it, the GC could close the file and free the lock.
var held *flock.Flock //nolint:unused // see above

// Lock takes the lock of the daemon, or fails when another process holds it.
func (d Dir) Lock() error {
	fl := flock.New(d.F(lockFile))
	if ok, err := fl.TryLock(); err != nil || !ok {
		return errors.New("another daemon runs for this environment")
	}

	os.WriteFile(d.F(lockFile), []byte(strconv.Itoa(os.Getpid())), 0o600) //nolint:errcheck // the PID is information only

	held = fl

	return nil
}

// Alive reports whether a daemon holds the lock, and its PID.
func (d Dir) Alive() (bool, int) {
	if _, err := os.Stat(d.F(lockFile)); err != nil {
		return false, 0
	}

	fl := flock.New(d.F(lockFile))
	if ok, _ := fl.TryLock(); ok {
		fl.Unlock() //nolint:errcheck // probe only

		return false, 0
	}
	s, _ := ReadTrim(d.F(lockFile))
	pid, _ := strconv.Atoi(s)

	return true, pid
}

// WriteFile writes a file of the directory, atomically.
func (d Dir) WriteFile(name string, data []byte) error {
	tmp := d.F(name + ".tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}

	return os.Rename(tmp, d.F(name))
}

// Exists reports whether a file of the directory exists.
func (d Dir) Exists(name string) bool {
	_, err := os.Stat(d.F(name))

	return err == nil
}

// readyPoll is how often WaitReady looks for the ready file.
const readyPoll = 200 * time.Millisecond

// WaitReady waits until the daemon holds its lock and has written the ready
// file. It stops when ctx is done or after timeout.
func (d Dir) WaitReady(ctx context.Context, timeout time.Duration) error {
	ticker := time.NewTicker(readyPoll)
	defer ticker.Stop()

	deadline := time.NewTimer(timeout)
	defer deadline.Stop()

	for {
		if alive, _ := d.Alive(); alive && d.Exists(Ready) {
			return nil
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for the daemon: %w", ctx.Err())
		case <-deadline.C:
			return fmt.Errorf("daemon not ready after %ds (see %s)", int(timeout/time.Second), d.F(DaemonLog))
		case <-ticker.C:
		}
	}
}
