// Package environment runs the use cases of one environment of the Host: load
// it, start, stop, rebuild, build, remove, report its status, resolve its host
// keys, compute its plan, and run its daemon. It also finds the volumes and the
// images that the environments leave on the Host.
//
// Start runs in this order:
//
//  1. The caller checks the owner of the name (CheckOwner) and gets the
//     validation of the user. It then calls Start on WithRunner(run), where
//     run is the runner of the approved commands.
//  2. Start rebuilds when an image or the sandbox configuration changed.
//     Otherwise it stops a daemon that runs an older configuration.
//  3. Start resolves the missing host keys and builds the missing images.
//  4. Start freezes the configuration, makes the login key and the SSH
//     configuration, and spawns the daemon.
//  5. Start waits until the daemon is ready, then removes the image that the
//     new sandbox replaced.
//
// The package does not print and does not ask questions. It sends its progress
// to a Reporter as typed values, and returns typed values and errors. The
// approval of commands, builds and changes is the job of the caller: this
// package gives the data that the validation needs (PendingBuilds,
// RebuildTargets, InputHash, Changes) and runs commands only through the runner of WithRunner.
package environment

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/state"
)

// fileRecord is the file of the state directory that keeps the path of the
// configuration file of the last start. List and ByName read it.
const fileRecord = "config_file"

// Errors of ByName, FrozenByName, CheckOwner and Remove.
var (
	// ErrNotFound: no environment has this name on the Host.
	ErrNotFound = errors.New("environment: not found")
	// ErrNeverStarted: the environment has no configuration file recorded,
	// because it never started.
	ErrNeverStarted = errors.New("environment: never started")
	// ErrRunning: the operation needs a stopped environment.
	ErrRunning = errors.New("environment: running")
)

// MissingImageError tells that a start with no build needs an image that was
// never built.
type MissingImageError struct {
	Image string // "sandbox" or "mcp-<server>"
}

// Error names the image.
func (e *MissingImageError) Error() string { return "environment: image not built: " + e.Image }

// FileGoneError tells that the configuration file of the last start is gone.
type FileGoneError struct {
	File string // the path recorded at the last start
}

// Error describes the missing file.
func (e *FileGoneError) Error() string { return "environment: configuration file gone: " + e.File }

// OwnerError tells that another configuration file owns the environment name.
type OwnerError struct {
	Name  string // the environment name
	Owner string // the configuration file that started it before
}

// Error names the owner.
func (e *OwnerError) Error() string { return fmt.Sprintf("the name %q belongs to %s", e.Name, e.Owner) }

// Environment is one environment of the Host: its configuration and its state
// directory.
type Environment struct {
	Dir  state.Dir    // the state directory
	File string       // the configuration file; "" when it is not known
	Spec *config.Spec // the decoded configuration
	// run runs the commands of the configuration (see WithRunner). Nil means
	// that no command can run: the images whose inputs come from a command
	// then have an unknown hash.
	run config.Runner
	// noCache builds the images without the layer cache (see WithoutCache).
	noCache bool
	// skipBuild starts with the images that exist (see WithoutBuild).
	skipBuild bool

	json   []byte              // the frozen form of Spec; nil when it is not known
	shared []config.SharedFile // the values that come from other files
}

// WithRunner returns a copy of e that runs the commands of the configuration
// with run. The caller gives the runner of the approved commands, once the
// user approved them; e itself does not change.
func (e *Environment) WithRunner(run config.Runner) *Environment {
	withRun := *e
	withRun.run = run

	return &withRun
}

// WithoutCache returns a copy of e that runs every step of its builds again:
// a build then reads nothing in the layer cache.
func (e *Environment) WithoutCache() *Environment {
	fresh := *e
	fresh.noCache = true

	return &fresh
}

// WithoutBuild returns a copy of e that starts with the images that exist, also
// the stale ones. Start then applies the other changes only.
func (e *Environment) WithoutBuild() *Environment {
	skip := *e
	skip.skipBuild = true

	return &skip
}

// Load reads and decodes the configuration file (an absolute path).
func Load(file string) (*Environment, error) {
	doc, err := config.Load(file)
	if err != nil {
		return nil, err
	}

	spec, js, err := config.Decode(doc, filepath.Dir(file))
	if err != nil {
		return nil, err
	}

	dir, err := state.Open(spec.Name)

	return &Environment{File: file, Spec: spec, json: js, Dir: dir, shared: config.SharedFiles(doc, file)}, err
}

// ByName loads an environment that started before, from the configuration file
// recorded at its last start. No configuration file is needed in the current
// folder.
func ByName(name string) (*Environment, error) {
	_, file, err := open(name)
	if err != nil {
		return nil, err
	}

	if file == "" {
		return nil, fmt.Errorf("load %s: %w", name, ErrNeverStarted)
	}

	if _, err := os.Stat(file); err != nil {
		return nil, &FileGoneError{File: file}
	}

	return Load(file)
}

// FrozenByName loads an environment from the frozen copy of its last start.
// It works when the configuration file moved or is gone, so stop and remove
// use it. An environment that never started has only its name.
func FrozenByName(name string) (*Environment, error) {
	dir, file, err := open(name)
	if err != nil {
		return nil, err
	}

	spec, js, err := config.ReadFrozen(dir.Path(state.Frozen))
	if err != nil {
		spec, js = &config.Spec{Name: name}, nil // never started: only the state to remove
	}

	return &Environment{File: file, Spec: spec, json: js, Dir: dir}, nil
}

// open finds the state directory of name and the configuration file recorded
// in it ("" when there is none).
func open(name string) (state.Dir, string, error) {
	dir, err := state.Open(name)
	if err != nil {
		return "", "", err
	}

	if _, err := os.Stat(string(dir)); err != nil || strings.HasPrefix(name, "_") || strings.ContainsAny(name, "/\\") {
		return "", "", fmt.Errorf("find %s: %w", name, ErrNotFound)
	}

	file, _ := dir.Read(fileRecord) // no record: never started

	return dir, file, nil
}

// Names lists the environments of the Host: the folders of the state. A name
// that starts with "_" is not an environment.
func Names() []string {
	base, err := state.Open("")
	if err != nil {
		return nil
	}

	entries, _ := os.ReadDir(string(base)) // no state yet: no environment

	var names []string

	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), "_") {
			names = append(names, entry.Name())
		}
	}

	return names
}

// CheckOwner refuses a configuration file that uses the name of an environment
// that another configuration file started. It returns an *OwnerError.
func (e *Environment) CheckOwner() error {
	if owner, _ := e.Dir.Read(fileRecord); owner != "" && owner != e.File {
		return &OwnerError{Name: e.Spec.Name, Owner: owner}
	}

	return nil
}

// configChanged reports a configuration that differs from the frozen copy of
// the last start. never is the answer when there is no frozen copy.
func (e *Environment) configChanged(never bool) bool {
	frozen, _ := os.ReadFile(e.Dir.Path(state.Frozen))
	if len(frozen) == 0 {
		return never
	}

	return !bytes.Equal(frozen, e.json)
}

// frozen is the configuration of the last start; nil when it never started.
func (e *Environment) frozen() *config.Spec {
	old, _, err := config.ReadFrozen(e.Dir.Path(state.Frozen))
	if err != nil {
		return nil
	}

	return old
}
