package environment

import (
	"path/filepath"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/image"
	"la-boiste/internal/plan"
	"la-boiste/internal/runtime/state"
)

// Plan is what the next start changes, compared with the last start. lock is
// the lock file (see LockFile); nil means no resolved host key. A plan never
// runs a command.
func (e *Environment) Plan(lock *lockfile.Lock) plan.Plan {
	p := plan.Diff(e.Spec, e.lastStart(), lock, e.imageHashes(), filepath.Dir(e.File))
	p.Shared = e.shared

	return p
}

// lastStart is the configuration of the last start, with the host keys that the
// sandbox got: the lock file can have another key now, and that is a change.
func (e *Environment) lastStart() *config.Spec {
	old := e.frozen()
	if old == nil {
		return nil
	}

	got, _ := e.Dir.Read(state.KnownHosts) // absent: the keys of the lock file stand for them
	for line := range strings.Lines(got) {
		domain, key, _ := strings.Cut(strings.TrimSpace(line), " ")
		if _, ok := old.Sandbox.KnownHosts[domain]; ok {
			old.Sandbox.KnownHosts[domain] = key
		}
	}

	return old
}

// Changes lists the changes of the plan since the last start, for the
// validation of the user.
func (e *Environment) Changes() ([]plan.Change, error) {
	lock, err := e.LockFile()
	if err != nil {
		return nil, err
	}

	return plan.Changes(e.Spec, e.lastStart(), lock), nil
}

// Diagram is the graph of the environment, with the changes since the last
// start.
func (e *Environment) Diagram() plan.Diagram {
	return plan.NewDiagram(e.Spec, e.frozen(), e.staleImages())
}

// imageHashes gives, for each image built from a file, the hash of its inputs
// and the hash it was built with.
func (e *Environment) imageHashes() map[string]plan.ImageHash {
	out := map[string]plan.ImageHash{}

	for _, t := range e.targets() {
		if t.img.Ref != "" {
			continue
		}

		hash := plan.ImageHash{Built: images.built(e.Dir, t.name)}
		if now, err := image.Current(t.img); err == nil {
			hash.Now, hash.Dockerfile = now.Hash, now.Dockerfile

			if last, ok := image.LastBuild(e.Dir, t.name); ok {
				hash.BuiltDockerfile, hash.ContextChanged = last.Dockerfile, last.Context != now.Context
			} else if hash.Built != "" {
				hash.BuiltDockerfile = e.frozenDockerfile(t.name, hash.Built)
			}
		} else {
			hash.Unknown = true // an input is missing (a Dockerfile that cannot be read)
		}

		out[t.name] = hash
	}

	return out
}

// frozenDockerfile is the Dockerfile of the last start, for an image that was
// built before the builds recorded theirs. "" when it is not the one of the
// build: its hash tells.
func (e *Environment) frozenDockerfile(name, built string) string {
	old := e.frozen()
	if old == nil {
		return ""
	}

	for m := range old.Machines() {
		if m.ImageName() != name || m.Image.Ref != "" {
			continue
		}

		if in, err := image.Current(m.Image); err == nil && in.Hash == built {
			return in.Dockerfile
		}
	}

	return ""
}
