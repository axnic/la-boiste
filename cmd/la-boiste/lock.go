package main

import (
	"context"
	"fmt"
	"slices"
	"time"

	"la-boiste/internal/config/lockfile"
)

// resolveHostKeys resolves the "auto" host keys that the lock file lacks (all
// of them with all) and shows their fingerprints.
func (e *environment) resolveHostKeys(ctx context.Context, all bool) error {
	path := lockfile.Path(e.file)
	lk, err := lockfile.Load(path)
	if err != nil {
		return err
	}
	var todo []string
	for d, v := range e.spec.KnownHosts() {
		if v == "auto" && (all || len(lk.KnownHosts[d]) == 0) {
			todo = append(todo, d)
		}
	}
	slices.Sort(todo)
	for _, d := range todo {
		if err := lk.Resolve(ctx, d); err != nil {
			return err
		}
		for _, k := range lk.KnownHosts[d] {
			e.rep.Info(fmt.Sprintf("%s: %s %s", d, k.Type, k.Fingerprint))
		}
	}
	if len(todo) == 0 {
		return nil
	}
	e.rep.Info(fmt.Sprintf("recorded in %s - check the fingerprints", path))
	return lk.Save(path)
}

func (e *environment) lock(ctx context.Context, update bool) error {
	if len(e.spec.KnownHosts()) == 0 {
		e.ui.Info("no knownHosts in the file: nothing to resolve")
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if err := e.resolveHostKeys(ctx, update); err != nil {
		return err
	}
	e.ui.Info("Boistefile.lock is up to date (la-boiste lock --update resolves again)")
	return nil
}
