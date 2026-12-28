// Package approval decides what the user must validate before a command
// changes an environment: the new or changed commands, the changes of the plan
// and the images to build. It keeps the set of approved commands and is the
// only code that runs a command of the configuration
// (docs/cli/commands.md#approval-of-commands). It does not print and does not
// ask: the caller asks the user.
package approval

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/state"
)

// File is the approved set, in the state directory: exact command strings.
const File = "approved-commands.json"

// oldFile is the former name of File. Load renames it.
const oldFile = "approved.json"

// Load reads the approved set. A missing file is an empty set.
func Load(d state.Dir) (map[string]bool, error) {
	set := map[string]bool{}

	b, err := os.ReadFile(d.Path(File))
	if errors.Is(err, os.ErrNotExist) {
		// The format did not change: a rename migrates, and is atomic. When
		// another process renamed first, the read below finds the new file.
		if err := os.Rename(d.Path(oldFile), d.Path(File)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}

		b, err = os.ReadFile(d.Path(File))
	}

	if errors.Is(err, os.ErrNotExist) {
		return set, nil
	}

	if err != nil {
		return nil, err
	}

	var list []string
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("%s: %w", d.Path(File), err)
	}

	for _, c := range list {
		set[c] = true
	}

	return set, nil
}

func save(d state.Dir, set map[string]bool) error {
	list := slices.AppendSeq([]string{}, maps.Keys(set)) // never nil: an empty set is "[]"
	slices.Sort(list)
	b, _ := json.MarshalIndent(list, "", "  ")

	return d.WriteFile(File, b)
}

// Pending returns the commands that are not approved yet.
func Pending(d state.Dir, cmds []string) ([]string, error) {
	set, err := Load(d)
	if err != nil {
		return nil, err
	}

	var out []string

	for _, c := range cmds {
		if !set[c] {
			out = append(out, c)
		}
	}

	return out, nil
}

// Unapproved is the commands of spec that the user has not approved yet, for
// la-boiste check. check only advises: when the approvals cannot be read, it
// gets no command, and start reports the error.
func Unapproved(spec *config.Spec) []string {
	cmds := spec.Commands()
	if len(cmds) == 0 {
		return nil
	}

	dir, err := state.Open(spec.Name)
	if err != nil {
		return nil
	}

	pending, err := Pending(dir, cmds)
	if err != nil {
		return nil
	}

	return pending
}

// ID names a thing that the user must validate: a command, a build, a change.
// It is the first 8 bytes (16 hex digits) of a hash of the thing, so the same
// thing always has the same ID, and a changed thing has a new one. The user
// validates it with start --allow-<id>.
func ID(kind Kind, parts ...string) string {
	h := sha256.Sum256([]byte(string(kind) + "\x00" + strings.Join(parts, "\x00")))

	return hex.EncodeToString(h[:8])
}

// Add approves commands (exact strings) and saves them.
func Add(d state.Dir, cmds []string) error {
	set, err := Load(d)
	if err != nil {
		return err
	}

	for _, c := range cmds {
		set[c] = true
	}

	return save(d, set)
}

// Runner returns the command runner of the configuration: a command runs only
// if its exact string is in the approved set of d, and runs once for this
// runner (the output is kept). A secret output stays in memory only.
func Runner(d state.Dir) config.Runner {
	var mu sync.Mutex

	type res struct {
		out string
		err error
	}

	done := map[string]res{}

	return func(cmd string) (string, error) {
		mu.Lock()
		defer mu.Unlock()

		if r, ok := done[cmd]; ok {
			return r.out, r.err
		}

		set, err := Load(d)
		if err != nil {
			return "", err
		}

		if !set[cmd] {
			return "", fmt.Errorf("command not approved: %s", cmd)
		}
		// config.Runner has no context: a command of the configuration runs to its end.
		b, err := exec.Command("/bin/sh", "-c", cmd).Output() //nolint:noctx // see above
		out := strings.TrimRight(string(b), "\r\n")

		if err != nil {
			err = fmt.Errorf("command %q failed: %w%s", cmd, err, lastErrorLine(err)) // never the output
		}

		done[cmd] = res{out, err}

		return out, err
	}
}

// lastErrorLine is the end of what the failed command wrote on stderr, to say
// why it failed. The standard output, which holds the value, is not in it.
func lastErrorLine(err error) string {
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return ""
	}

	text := strings.TrimSpace(string(exit.Stderr))
	line := text[strings.LastIndex(text, "\n")+1:]

	if line == "" {
		return ""
	}

	return ": " + line[max(0, len(line)-200):]
}
