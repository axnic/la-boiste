package cli

import (
	"testing"

	"la-boiste/internal/environment"
)

// A bare name of volume ls is the volume of one environment; two make it an error.
func TestBareVolumeName(t *testing.T) {
	t.Parallel()

	vols := []environment.Volume{
		{Name: "a_orca", ConfigName: "orca"},
		{Name: "a_work", ConfigName: "work"},
		{Name: "b_work", ConfigName: "work"},
	}

	for in, want := range map[string]string{"orca": "a_orca", "a_work": "a_work", "nope": "nope"} {
		if got, err := bareVolumeName(vols, in); err != nil || got != want {
			t.Errorf("bareVolumeName(%q) = %q, %v; want %q", in, got, err, want)
		}
	}

	if _, err := bareVolumeName(vols, "work"); err == nil {
		t.Error("bareVolumeName(work): want an error for two environments")
	}
}

// The completion of an environment gives nothing after the first argument.
func TestCompleteEnvironmentsOnlyFirstArg(t *testing.T) {
	t.Parallel()

	if got, _ := completeEnvironments(nil, []string{"daily"}, ""); len(got) != 0 {
		t.Errorf("completeEnvironments after one argument = %v, want none", got)
	}
}
