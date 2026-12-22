package environment

import (
	"path/filepath"

	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/image"
	"la-boiste/internal/plan"
)

// Plan is what the next start changes, compared with the last start. lock is
// the lock file (see LockFile); nil means no resolved host key. A plan never
// runs a command.
func (e *Environment) Plan(lock *lockfile.Lock) plan.Plan {
	return plan.Diff(e.Spec, e.frozen(), lock, e.imageHashes(), filepath.Dir(e.File))
}

// Changes lists the changes of the plan since the last start, for the
// validation of the user.
func (e *Environment) Changes() ([]plan.Change, error) {
	lock, err := e.LockFile()
	if err != nil {
		return nil, err
	}

	return plan.Changes(e.Spec, e.frozen(), lock), nil
}

// Diagram is the graph of the environment, with the changes since the last
// start.
func (e *Environment) Diagram() plan.Diagram {
	return plan.NewDiagram(e.Spec, e.frozen(), e.staleImages())
}

// imageHashes gives, for each image built from a file, the hash of its inputs
// and the hash it was built with. A plan never runs a command: when a command
// gives an input (the git signing key), the hash is unknown.
func (e *Environment) imageHashes() map[string]plan.ImageHash {
	out := map[string]plan.ImageHash{}

	for _, t := range e.targets() {
		if t.img.Ref != "" {
			continue
		}

		hash := plan.ImageHash{Built: images.built(e.Dir, t.name)}
		if m := t.img.Mise; m != nil && m.Git != nil && m.Git.Sign != nil && m.Git.Sign.From != nil && m.Git.Sign.From.Command != "" {
			hash.Unknown = true
		} else if now, err := image.Hash(t.img, e.imageOptions()); err == nil {
			hash.Now = now
		} else {
			hash.Unknown = true // an input is missing (a host key to resolve)
		}

		out[t.name] = hash
	}

	return out
}
