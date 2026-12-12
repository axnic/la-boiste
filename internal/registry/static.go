package registry

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/text/message"
)

// Static is the module of the static hosts: the token is the content of dir/host, which must be 0600 (outside the
// repo; `creds set` writes it).
func Static(p *message.Printer, dir string) Module {
	return func(host string) (Entry, error) {
		path := filepath.Join(dir, host)

		present, _, reason := Presence(p, path)
		if !present {
			return Entry{}, errors.New(p.Sprintf("absent: boiste creds set %s", host))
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
func Presence(p *message.Printer, path string) (present bool, date time.Time, reason string) {
	fi, err := os.Stat(path)
	if err != nil {
		return false, time.Time{}, p.Sprintf("absent")
	}

	if fi.Mode().Perm()&0o077 != 0 {
		return true, fi.ModTime(), p.Sprintf("permissions too wide (chmod 600)")
	}

	return true, fi.ModTime(), ""
}
