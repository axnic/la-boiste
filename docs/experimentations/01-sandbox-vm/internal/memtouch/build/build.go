// Package build compiles the memtouch guest program on the host.
package build

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	experiment "la-boiste/experimentations/sdk"
)

// pkg is the import path of the guest program.
const pkg = "la-boiste/experimentations/internal/memtouch"

var (
	once sync.Once
	path string
	err  error
)

// Binary builds memtouch for linux (static, same architecture as the host: the
// micro-VM runs the host architecture) into a temporary directory. It builds
// once per run; every later call returns the same path. The directory is
// removed by the operating system's temporary-file cleanup, not by the run.
func Binary(e *experiment.E) (string, error) {
	once.Do(func() {
		var dir string
		if dir, err = os.MkdirTemp("", "memtouch-"); err != nil {
			err = fmt.Errorf("temp dir: %w", err)
			return
		}
		path, err = Build(e.Exec, dir, runtime.GOARCH)
	})
	return path, err
}

// execFunc is the signature of experiment.E.Exec.
type execFunc func(name, cmd string, args ...string) (string, error)

// Build compiles memtouch into dir for linux/goarch with run (E.Exec) and
// returns the path of the binary.
func Build(run execFunc, dir, goarch string) (string, error) {
	out := filepath.Join(dir, "memtouch")
	if !filepath.IsAbs(out) {
		return "", fmt.Errorf("build dir %q must be absolute", dir)
	}
	// go build must run inside the module: cd to the source directory of this package.
	_, file, _, _ := runtime.Caller(0)
	script := fmt.Sprintf("cd %s && CGO_ENABLED=0 GOOS=linux GOARCH=%s go build -trimpath -ldflags=-s\\ -w -o %s %s", shellQuote(filepath.Dir(file)), goarch, shellQuote(out), pkg)
	if _, err := run("build-memtouch", "sh", "-c", script); err != nil {
		return "", fmt.Errorf("build memtouch for linux/%s: %w", goarch, err)
	}
	return out, nil
}

// shellQuote quotes s for sh.
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
