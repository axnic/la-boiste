package diagnostic

import (
	"path/filepath"
	"testing"

	"la-boiste/internal/config"
)

// Run names the environment, and checks a valid file. The Host is for Doctor.
func TestRun(t *testing.T) {
	file, err := filepath.Abs("../../examples/smoke/Boistefile.cue")
	if err != nil {
		t.Fatal(err)
	}

	asked := false

	name, report := Run(file, func(*config.Spec) []string {
		asked = true

		return nil
	})
	if name != "mvp" || !asked {
		t.Errorf("name %q, pending asked %v", name, asked)
	}

	if n := len(report.Checks); n < 2 || report.Checks[0].Status != Passed || report.Failed() {
		t.Errorf("checks = %+v", report.Checks)
	}
}
