package sshagent

import (
	"encoding/json"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/state"
)

// The service exists only when the configuration declares a signing key that
// can be read.
func TestNewService(t *testing.T) {
	t.Setenv("LB_T_SIGN", "  ssh-ed25519 AAAA me  ")

	tests := []struct {
		name  string
		image string // the image of the sandbox, as JSON
		key   string // "": no service
	}{
		{name: "no managed image", image: `{"from": "alpine"}`},
		{name: "no git", image: `{"from": {"mise": {}}}`},
		{name: "no signing key", image: `{"from": {"mise": {"git": {"name": "A", "email": "a@example.com"}}}}`},
		{name: "key from the Host, trimmed", image: `{"from": {"mise": {"git": {"sign": {"from": {"env": "LB_T_SIGN"}}}}}}`, key: "ssh-ed25519 AAAA me"},
		{name: "unreadable key", image: `{"from": {"mise": {"git": {"sign": {"from": {"command": "not approved"}}}}}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var spec config.Spec
			if err := json.Unmarshal([]byte(`{"sandbox": {"image": `+tt.image+`}}`), &spec); err != nil {
				t.Fatal(err)
			}

			s := NewService(state.Dir(t.TempDir()), &spec, nil)
			if tt.key == "" && s != nil || tt.key != "" && (s == nil || s.Key() != tt.key) {
				t.Errorf("NewService = %+v, want key %q", s, tt.key)
			}
		})
	}
}

// signingKey tells which field failed.
func TestSigningKeyError(t *testing.T) {
	t.Parallel()

	var spec config.Spec

	err := json.Unmarshal([]byte(`{"sandbox": {"image": {"from": {"mise": {"git": {"sign": {"from": {"command": "x"}}}}}}}}`), &spec)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := signingKey(&spec, nil); err == nil || !strings.HasPrefix(err.Error(), "git.sign: ") {
		t.Errorf("signingKey = %v, want a git.sign error", err)
	}
}
