package environment

import (
	"context"
	"fmt"
	"slices"
	"time"

	"la-boiste/internal/config/lockfile"
)

// lockWait bounds the resolution of the host keys by Lock: a host that does
// not answer must not hold the command forever.
const lockWait = 2 * time.Minute

// LockFile reads the lock file of the configuration file. A missing lock file
// is an empty lock.
func (e *Environment) LockFile() (*lockfile.Lock, error) {
	return lockfile.Load(lockfile.Path(e.File))
}

// Lock resolves the "auto" host keys of the configuration that the lock file
// lacks, or all of them when update is true, and saves the lock file. The
// fingerprints go to rep as Info lines: the user must check them.
func (e *Environment) Lock(ctx context.Context, rep Reporter, update bool) error {
	ctx, cancel := context.WithTimeout(ctx, lockWait)
	defer cancel()

	o := &operation{Environment: e, rep: rep}

	return o.resolveHostKeys(ctx, update)
}

// resolveHostKeys resolves the "auto" host keys that the lock file lacks (all
// of them when all is true), tells their fingerprints and saves the lock
// file. It saves nothing when there is nothing to resolve.
func (o *operation) resolveHostKeys(ctx context.Context, all bool) error {
	path := lockfile.Path(o.File)

	lock, err := lockfile.Load(path)
	if err != nil {
		return err
	}

	var todo []string

	for domain, key := range o.Spec.KnownHosts() {
		if key == "auto" && (all || len(lock.KnownHosts[domain]) == 0) {
			todo = append(todo, domain)
		}
	}

	if len(todo) == 0 {
		return nil
	}

	slices.Sort(todo)

	for _, domain := range todo {
		warning, err := lock.Resolve(ctx, domain)
		if err != nil {
			return err
		}

		if warning != "" {
			o.rep.Warn("warning: " + warning)
		}

		for _, key := range lock.KnownHosts[domain] {
			o.rep.Info(fmt.Sprintf("%s: %s %s", domain, key.Type, key.Fingerprint))
		}
	}

	o.rep.Info(fmt.Sprintf("recorded in %s - check the fingerprints", path))

	return lock.Save(path)
}
