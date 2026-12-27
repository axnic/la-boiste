package cli

import (
	"testing"

	"la-boiste/internal/environment"
)

// A bare name of volume ls is the volume of one environment; two make it an error.
func TestBareVolumeName(t *testing.T) {
	t.Parallel()

	vols := []environment.Volume{
		{Name: "a_orca", Environment: "a", ConfigName: "orca"},
		{Name: "a_work", Environment: "a", ConfigName: "work"},
		{Name: "b_work", Environment: "b", ConfigName: "work"},
	}

	for in, want := range map[string]string{"orca": "a@orca", "a_work": "a@work", "a@work": "a@work", "nope": "nope"} {
		if got, err := bareVolumeName(vols, in); err != nil || got != want {
			t.Errorf("bareVolumeName(%q) = %q, %v; want %q", in, got, err, want)
		}
	}

	if _, err := bareVolumeName(vols, "work"); err == nil {
		t.Error("bareVolumeName(work): want an error for two sandboxes")
	}
}

// The completion of an environment gives nothing after the first argument.
func TestCompleteEnvironmentsOnlyFirstArg(t *testing.T) {
	t.Parallel()

	if got, _ := completeEnvironments(nil, []string{"daily"}, ""); len(got) != 0 {
		t.Errorf("completeEnvironments after one argument = %v, want none", got)
	}
}

// volume rm takes "<sandbox>@<volume>", like image rm, and the older "/".
func TestVolumesNamed(t *testing.T) {
	vols := []environment.Volume{{Name: "a_work", Environment: "a", ConfigName: "work"}, {Name: "b_work", Environment: "b", ConfigName: "work"}}
	for _, in := range []string{"b@work", "b/work", "b_work"} {
		if got, err := volumesNamed(vols, []string{in}); err != nil || len(got) != 1 || got[0].Name != "b_work" {
			t.Errorf("volumesNamed(%q) = %v, %v; want b_work", in, got, err)
		}
	}
}
