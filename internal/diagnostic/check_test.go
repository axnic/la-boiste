package diagnostic

import (
	"path/filepath"
	"testing"

	"la-boiste/internal/config"
)

// Run names the environment, checks a valid file and ends with the Host.
func TestRun(t *testing.T) {
	file, err := filepath.Abs("../../examples/smoke/Boistefile.cue")
	if err != nil {
		t.Fatal(err)
	}

	asked := false

	name, report := Run(t.Context(), file, func(*config.Spec) []string {
		asked = true

		return nil
	})
	if name != "mvp" || !asked {
		t.Errorf("name %q, pending asked %v", name, asked)
	}

	if n := len(report.Checks); n < 2 || report.Checks[0].Status != Passed || report.Checks[n-1].Name != "Host" {
		t.Errorf("checks = %+v", report.Checks)
	}
}
