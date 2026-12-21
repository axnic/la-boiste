package registry

import (
	"testing"

	"la-boiste/internal/config"
)

func TestRegistries(t *testing.T) {
	t.Setenv("LB_TEST_PW", "pw")
	t.Setenv("LB_TEST_NONE", "")
	config.CommandRunner = func(string) (string, error) { return "cmdpw", nil }
	defer func() { config.CommandRunner = nil }()
	spec := &config.Spec{}
	spec.Toolset.Registries = map[string]config.Registry{
		"ok.example":      {Username: "u", Password: config.Source{Env: "LB_TEST_PW"}, Push: []string{"team/*"}},
		"missing.example": {Username: "u", Password: config.Source{Env: "LB_TEST_UNSET"}},
		"cmd.example":     {Username: "u", Password: config.Source{Command: "echo cmdpw"}},
	}
	got := map[string]string{}
	renew := map[string]bool{}
	for _, r := range Registries(spec) {
		got[r.Host] = r.Password.Reveal()
		renew[r.Host] = r.Renew != nil
	}
	if len(got) != 2 || got["ok.example"] != "pw" || got["cmd.example"] != "cmdpw" {
		t.Fatalf("got %v: the registry without password must be skipped", got)
	}
	if renew["ok.example"] || !renew["cmd.example"] {
		t.Errorf("only a command renews: %v", renew)
	}
}
