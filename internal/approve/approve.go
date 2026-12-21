// Package approve keeps the set of approved commands and is the only code that
// runs a command of the configuration (docs/cli/commands.md#approval-of-commands).
package approve

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"la-boiste/internal/config"
	"la-boiste/internal/state"
)

// File is the approved set, in the state directory: exact command strings.
const File = "approved.json"

// Load reads the approved set. A missing file is an empty set.
func Load(d state.Dir) (map[string]bool, error) {
	set := map[string]bool{}
	b, err := os.ReadFile(d.F(File))
	if errors.Is(err, os.ErrNotExist) {
		return set, nil
	}
	if err != nil {
		return nil, err
	}
	var list []string
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("%s: %w", d.F(File), err)
	}
	for _, c := range list {
		set[c] = true
	}
	return set, nil
}

func save(d state.Dir, set map[string]bool) error {
	list := make([]string, 0, len(set))
	for c := range set {
		list = append(list, c)
	}
	sort.Strings(list)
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

// Ask approves the pending commands of a start. trust approves all with no
// question. Without trust, each command needs a "y" from in, and in must be a
// terminal (tty): otherwise Ask fails and approves nothing. One refusal fails the
// whole call: nothing is saved, nothing runs.
// ID names a thing that the user must validate: a command, a build, a change.
// It is the first 8 bytes (16 hex digits) of a hash of the thing, so the same
// thing always has the same ID, and a changed thing has a new one. The user
// validates it with start --allow-<id>.
func ID(kind string, parts ...string) string {
	h := sha256.Sum256([]byte(kind + "\x00" + strings.Join(parts, "\x00")))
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

// Install sets config.CommandRunner: a command runs only if its exact string
// is in the approved set of d, and runs once per process (the output is kept).
// A secret output stays in memory only.
func Install(d state.Dir) {
	var mu sync.Mutex
	type res struct {
		out string
		err error
	}
	done := map[string]res{}
	config.CommandRunner = func(cmd string) (string, error) {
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
		out, err := config.RunShell(cmd)
		if err != nil {
			err = fmt.Errorf("command %q failed: %w", cmd, err) // never the output
		}
		done[cmd] = res{out, err}
		return out, err
	}
}
