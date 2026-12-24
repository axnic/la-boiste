package diagnostic

import "testing"

func TestReportCounts(t *testing.T) {
	r := Report{Checks: []Check{
		{Status: Passed},
		{Status: Passed, Warnings: []string{"w"}, DeadRules: 2}, // a warning turns a pass into a warning
		{Status: Passed, Problems: []Problem{{}, {}}},           // a problem fails the check
		{Status: Failed}, // a failure with no problem is one error
		{Status: Skipped},
	}}

	want := Counts{Passed: 1, Failed: 2, Warnings: 1, Skipped: 1, Errors: 3, DeadRules: 2}
	if got := r.Counts(); got != want {
		t.Errorf("Counts = %+v; want %+v", got, want)
	}

	if !r.Failed() {
		t.Error("Failed = false")
	}

	if (Report{Checks: r.Checks[:2]}).Failed() {
		t.Error("a warning is not a failure")
	}
}
