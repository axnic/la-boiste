package main

import (
	"context"
	"path/filepath"

	"la-boiste/cmd/la-boiste/approval"
	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/diagnostic"
	"la-boiste/internal/render"
	"la-boiste/internal/runtime/state"
)

// checkCmd is la-boiste check: it reports every problem of the configuration
// and of the Host, and runs nothing. A failed check ends with exit code 1.
func checkCmd(ctx context.Context, u *render.Terminal, file string) error {
	if file == "" {
		f, err := discover()
		if err != nil {
			return err
		}
		file = f
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	doc, loadErr := config.Load(abs)
	name := filepath.Base(filepath.Dir(abs))
	if n := config.Name(doc); n != "" {
		name = n
	}

	spec, checks := diagnostic.Configuration(doc, loadErr, abs)
	host := diagnostic.Local{}
	if spec != nil {
		checks = diagnostic.Semantic(spec, diagnostic.Inputs{
			Dir:     filepath.Dir(abs),
			Host:    host,
			Pending: pendingCommands(spec),
			Lock:    readableLock(abs),
		})
	}
	report := diagnostic.Report{Checks: append(checks, diagnostic.Tools(ctx, host))}
	render.Check(u, name, file, report)
	if report.Failed() {
		return silent()
	}
	return nil
}

// pendingCommands is the commands of spec that the user has not approved yet.
// check only advises: when the approvals cannot be read, it shows no pending
// command, and start reports the error.
func pendingCommands(spec *config.Spec) []string {
	cmds := spec.Commands()
	if len(cmds) == 0 {
		return nil
	}
	dir, err := state.Open(spec.Name)
	if err != nil {
		return nil
	}
	pending, err := approval.Pending(dir, cmds)
	if err != nil {
		return nil
	}
	return pending
}

// readableLock is the lock file of the configuration file, or nil when it
// cannot be read: the host keys check is then skipped.
func readableLock(configFile string) *lockfile.Lock {
	lock, err := lockfile.Load(lockfile.Path(configFile))
	if err != nil {
		return nil
	}
	return lock
}
