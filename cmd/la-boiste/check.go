package main

import (
	"context"
	"path/filepath"

	"la-boiste/cmd/la-boiste/approval"
	"la-boiste/internal/diagnostic"
	"la-boiste/internal/render"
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

	name, report := diagnostic.Run(ctx, abs, approval.Unapproved)
	render.Check(u, name, file, report)

	if report.Failed() {
		return silent()
	}

	return nil
}
