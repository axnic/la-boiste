package diagnostic

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"golang.org/x/sys/unix"

	"la-boiste/internal/config"
)

// Host is what the checks read on the machine that runs la-boiste. Tests give
// a fake one, so that a check does not depend on the machine.
type Host interface {
	// Exists reports whether a path exists. The path is absolute.
	Exists(path string) bool
	// LookupEnv reads an environment variable, as os.LookupEnv does.
	LookupEnv(name string) (string, bool)
	// Output runs a program and returns its standard output, as
	// exec.CommandContext(ctx, name, args...).Output does.
	Output(ctx context.Context, name string, args ...string) ([]byte, error)
	// LookPath finds a program in the PATH, as exec.LookPath does.
	LookPath(file string) (string, error)
	// FreeDisk returns the free bytes of the disk that holds path.
	FreeDisk(path string) (uint64, error)
}

// Local is the Host that runs this process.
type Local struct{}

// Exists reports whether path exists.
func (Local) Exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

// LookupEnv calls os.LookupEnv.
func (Local) LookupEnv(name string) (string, bool) { return os.LookupEnv(name) }

// Output runs the program and returns its standard output.
func (Local) Output(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).Output()
}

// LookPath calls exec.LookPath.
func (Local) LookPath(file string) (string, error) { return exec.LookPath(file) }

// FreeDisk returns the bytes that the user can still write on the disk of path.
func (Local) FreeDisk(path string) (uint64, error) {
	var st unix.Statfs_t
	if err := unix.Statfs(path, &st); err != nil {
		return 0, fmt.Errorf("read the free space of %s: %w", path, err)
	}

	return st.Bavail * uint64(st.Bsize), nil //nolint:gosec // a block size is never negative
}

// expand returns the path on the Host of a path of the configuration: "~/" is
// the home folder. When the home folder is unknown, the path stays as it is.
func expand(path string) string {
	if p, err := config.HostPath(path); err == nil {
		return p
	}

	return path
}
