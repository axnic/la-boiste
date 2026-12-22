package diagnostic

import (
	"context"
	"path/filepath"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
)

// Run checks a configuration file and the Host: the checks of la-boiste
// check. file is absolute. pending gives the commands of a valid
// configuration that the user has not approved yet. Run returns the name of
// the environment (the one of the configuration, or else the folder of the
// file) and the report.
func Run(ctx context.Context, file string, pending func(*config.Spec) []string) (string, Report) {
	doc, loadErr := config.Load(file)

	name := filepath.Base(filepath.Dir(file))
	if n := config.Name(doc); n != "" {
		name = n
	}

	spec, checks := Configuration(doc, loadErr, file)

	host := Local{}
	if spec != nil {
		checks = Semantic(spec, Inputs{
			Dir:     filepath.Dir(file),
			Host:    host,
			Pending: pending(spec),
			Lock:    readableLock(file),
		})
	}

	return name, Report{Checks: append(checks, Tools(ctx, host))}
}

// readableLock is the lock file of the configuration file, or nil when it
// cannot be read: the check of the host keys is then skipped.
func readableLock(configFile string) *lockfile.Lock {
	lock, err := lockfile.Load(lockfile.Path(configFile))
	if err != nil {
		return nil
	}

	return lock
}
