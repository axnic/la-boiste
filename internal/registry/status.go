package registry

import (
	"golang.org/x/text/message"
	"os"
	"path/filepath"
	"time"
)

// Row is one target of `creds status`: its module, whether the module gives a token, and where the token sits.
// Never the value.
type Row struct {
	Host, Module      string
	OK                bool
	Reason            string
	InCredentialsFile bool
	CredentialsDate   time.Time // mtime of credentials.json; zero when the host is not in it
	TokenFile         bool      // static: the token file exists
	TokenDate         time.Time // static: mtime of the token file
}

// Status checks each target: its module must give a token (for gcr, that runs gcloud), and the state of the token
// is reported. Nothing is written.
func Status(p *message.Printer, cfg Config, d Dirs, mods map[string]Module) ([]Row, error) {
	targets, err := TokenTargets(p, cfg)
	if err != nil {
		return nil, err
	}

	in, err := ReadCredentials(d.Zot)
	if err != nil {
		return nil, err
	}

	var credsDate time.Time
	if fi, err := os.Stat(filepath.Join(d.Zot, "credentials.json")); err == nil {
		credsDate = fi.ModTime()
	}

	rows := make([]Row, 0, len(targets))
	for _, t := range targets {
		row := Row{Host: t.Host, Module: t.Creds}
		if _, err := fetch(p, mods, t); err != nil {
			row.Reason = err.Error()
		} else {
			row.OK = true
		}

		if _, ok := in[t.Host]; ok {
			row.InCredentialsFile, row.CredentialsDate = true, credsDate
		}

		if t.Creds == "static" {
			row.TokenFile, row.TokenDate, _ = Presence(p, filepath.Join(d.Creds, t.Host))
		}

		rows = append(rows, row)
	}

	return rows, nil
}
