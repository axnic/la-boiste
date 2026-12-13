package stack

import (
	"fmt"
	"github.com/axnic/la-boiste/internal/i18n"
	"path/filepath"

	"github.com/axnic/la-boiste/internal/store"
)

// CheckState refuses a state dir that is not absolute: the bind mounts of compose need an absolute path. p formats the
// error.
func (c Config) CheckState() error {
	if !filepath.IsAbs(c.State) {
		return fmt.Errorf("%s", i18n.Sprintf("absolute state directory required, got %q", c.State))
	}

	return nil
}

// Start starts the agent-sandbox: the share dir (a bind mount of compose), then compose up with --build, which builds
// the image at each start (the layer cache keeps it short). The registry starts with it, and the vMCP when the project
// has one and backends. The host vMCP is not started here.
func (c Config) Start() error {
	if err := store.EnsureDir(filepath.Join(c.State, "share"), 0o755); err != nil {
		return err
	}

	return c.Run(c.Compose.Bin, c.Compose.UpArgv(UpOpts{Build: true}, c.upServices()...)...)
}
