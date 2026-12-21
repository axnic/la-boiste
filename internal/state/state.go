// Package state is the state directory of one environment and its lock.
package state

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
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

var held *os.File // an open file keeps its flock: never closed

// Lock takes the lock of the daemon, or fails when another process holds it.
func (d Dir) Lock() error {
	f, err := os.OpenFile(d.F(lockFile), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return errors.New("another daemon runs for this environment")
	}
	f.Truncate(0)                            //nolint:errcheck // the PID is information only
	f.WriteString(strconv.Itoa(os.Getpid())) //nolint:errcheck // idem
	held = f
	return nil
}

// Alive reports whether a daemon holds the lock, and its PID.
func (d Dir) Alive() (bool, int) {
	f, err := os.OpenFile(d.F(lockFile), os.O_RDWR, 0)
	if err != nil {
		return false, 0
	}
	defer f.Close()
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN) //nolint:errcheck // probe only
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
func (d Dir) Exists(name string) bool { _, err := os.Stat(d.F(name)); return err == nil }

// WaitReady waits for the daemon to write "ready".
func (d Dir) WaitReady(wait int) error {
	for i := 0; i < wait*5; i++ {
		if alive, _ := d.Alive(); alive && d.Exists(Ready) {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("daemon not ready after %ds (see %s)", wait, d.F(DaemonLog))
}
