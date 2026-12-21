package secrets

import (
	"strings"
	"testing"

	"la-boiste/internal/config"
)

func TestEntries(t *testing.T) {
	t.Setenv("LB_T_SECRET", "real-value-123")
	e, err := Entries(map[string]config.Secret{"TOKEN": {From: config.Source{Env: "LB_T_SECRET"}, SendTo: []string{"api.example.com"}}}, nil)
	if err != nil || len(e) != 1 || e[0].EnvVar != "TOKEN" || e[0].Placeholder != "LB_PH_TOKEN" || e[0].Allow[0] != "api.example.com" {
		t.Fatalf("%+v %v", e, err)
	}
	// An error names the variable, never a value.
	_, err = Entries(map[string]config.Secret{"X": {From: config.Source{Env: "LB_T_UNSET"}}}, nil)
	if err == nil || !strings.Contains(err.Error(), "LB_T_UNSET") {
		t.Errorf("unset: %v", err)
	}
	t.Setenv("LB_T_EMPTY", "")
	if _, err = Entries(map[string]config.Secret{"X": {From: config.Source{Env: "LB_T_EMPTY"}}}, nil); err == nil {
		t.Error("an empty value is refused")
	}
}
