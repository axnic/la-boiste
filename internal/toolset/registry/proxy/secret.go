package proxy

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
)

// Secret is a string that never prints: %v, %+v, %#v and JSON show a placeholder.
type Secret string

// String returns the placeholder, for %v and %s.
func (Secret) String() string { return "[REDACTED]" }

// GoString returns the placeholder, for %#v.
func (Secret) GoString() string { return "[REDACTED]" }

// MarshalText returns the placeholder, for JSON and every text encoding.
func (Secret) MarshalText() ([]byte, error) { return []byte("[REDACTED]"), nil }

// Reveal returns the secret. Call it only where the secret must be written.
func (s Secret) Reveal() string { return string(s) }

// loadOrNewToken reads the token of a state directory, or makes one (and
// writes it there when dir is set).
func loadOrNewToken(dir string) (Secret, error) {
	path := ""
	if dir != "" {
		path = filepath.Join(dir, "token")
		if b, err := os.ReadFile(path); err == nil && len(b) == 64 {
			return Secret(b), nil
		}
	}

	b := make([]byte, 32)
	rand.Read(b) //nolint:errcheck // never fails

	t := hex.EncodeToString(b)
	if path != "" {
		if err := os.WriteFile(path, []byte(t), 0o600); err != nil {
			return "", err
		}
	}

	return Secret(t), nil
}
