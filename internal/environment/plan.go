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
// and the hash it was built with.
func (e *Environment) imageHashes() map[string]plan.ImageHash {
	out := map[string]plan.ImageHash{}

	for _, t := range e.targets() {
		if t.img.Ref != "" {
			continue
		}

		hash := plan.ImageHash{Built: images.built(e.Dir, t.name)}
		if now, err := image.Hash(t.img); err == nil {
			hash.Now = now
		} else {
			hash.Unknown = true // an input is missing (a Dockerfile that cannot be read)
		}

		out[t.name] = hash
	}

	return out
}
