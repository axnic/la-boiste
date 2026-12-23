package environment

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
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

// knownHostsFile is /etc/ssh/ssh_known_hosts of the sandbox: one line "domain
// type key" for each known host of the configuration, with "auto" resolved by the
// lock file. "" when the configuration has none.
func knownHostsFile(known map[string]string, lock *lockfile.Lock) (string, error) {
	var b strings.Builder

	for _, domain := range slices.Sorted(maps.Keys(known)) {
		key := known[domain]
		if key == "auto" {
			var ok bool
			if key, ok = lock.Key(domain); !ok {
				return "", fmt.Errorf("known host %s is \"auto\" and not in the lock file: run `la-boiste lock`", domain)
			}
		}

		// A line break would add a host that the file does not declare.
		if strings.ContainsFunc(domain+key, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
			return "", fmt.Errorf("known host %q: no control character allowed", domain)
		}

		fmt.Fprintf(&b, "%s %s\n", domain, key)
	}

	return b.String(), nil
}
