package cli

import (
	"runtime"

	"github.com/spf13/cobra"

	"la-boiste/internal/diagnostic"
	"la-boiste/internal/render"
)

func newDoctorCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "doctor",
		GroupID: "begin",
		Short:   "Check that the Host can run a sandbox",
		Args:    maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			report := diagnostic.Doctor(cmd.Context(), diagnostic.Local{}, runtime.GOOS, runtime.GOARCH)
			render.Doctor(a.ui(), report)

			if report.Failed() {
				return silent()
			}

			return nil
		},
	}
}
