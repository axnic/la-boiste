package registry

import (
	"errors"
	"github.com/axnic/la-boiste/internal/i18n"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Static is the module of the static hosts: the token is the content of dir/host, which must be 0600 (outside the
// repo; `creds set` writes it).
func Static(dir string) Module {
	return func(host string) (Entry, error) {
		path := filepath.Join(dir, host)

		present, _, reason := Presence(path)
		if !present {
			return Entry{}, errors.New(i18n.Sprintf("absent: la-boiste creds set %s", host))
		}

		if reason != "" {
			return Entry{}, errors.New(reason)
		}

		b, err := os.ReadFile(path)
		if err != nil {
			return Entry{}, err
		}

		return Entry{Username: "token", Password: strings.TrimSpace(string(b))}, nil
	}
}

// Presence says whether the token file at path exists, its mtime, and why it cannot be used ("" when it can).
// It never reads the value.
func Presence(path string) (present bool, date time.Time, reason string) {
	fi, err := os.Stat(path)
	if err != nil {
		return false, time.Time{}, i18n.Sprintf("absent")
	}

	if fi.Mode().Perm()&0o077 != 0 {
		return true, fi.ModTime(), i18n.Sprintf("permissions too wide (chmod 600)")
	}

	return true, fi.ModTime(), ""
}
