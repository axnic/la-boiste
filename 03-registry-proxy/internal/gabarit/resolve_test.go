package gabarit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fake puts a shell script named name first in PATH. No test runs a real CLI.
func fake(t *testing.T, name, script string) {
	t.Helper()
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, name), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", d+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestCredentials(t *testing.T) {
	fake(t, "fnox", `echo "$*"`)
	fake(t, "gh", `echo "$*"`)
	fake(t, "gcloud", `echo "$*"`)
	t.Setenv("LB_T_SECRET", "s3cret")
	for _, c := range []struct {
		auth          Auth
		user, pass    string
		renewableWant bool
	}{
		{Auth{GHCR: &struct{}{}}, "x-access-token", "auth token --hostname github.com", true},
		{Auth{GCR: &struct{}{}}, "oauth2accesstoken", "auth print-access-token", true},
		{Auth{Username: "u", Password: Password{From: &Source{Env: "LB_T_SECRET"}}}, "u", "s3cret", false},
		{Auth{Username: "u", Password: Password{Literal: "lit"}}, "u", "lit", false},
		{Auth{Username: "u", Password: Password{From: &Source{Fnox: &Fnox{"/c.toml", "a,b", "K"}}}}, "u",
			"--config /c.toml --profile a,b --non-interactive --no-daemon get -- K", true},
	} {
		user, read, renewable := c.auth.Credential()
		pass, err := read()
		if err != nil || user != c.user || pass != c.pass || renewable != c.renewableWant {
			t.Errorf("%q %q %t %v, want %q %q %t", user, pass, renewable, err, c.user, c.pass, c.renewableWant)
		}
	}
	if _, err := (Source{Env: "LB_T_UNSET"}).Resolve(); err == nil || !strings.Contains(err.Error(), "LB_T_UNSET") {
		t.Errorf("unset env: %v", err)
	}
}

func TestCommandFailuresDoNotEchoOutput(t *testing.T) {
	old := commandTimeout
	commandTimeout = 500 * time.Millisecond
	defer func() { commandTimeout = old }()
	for name, c := range map[string]struct{ script, want string }{
		"exit":    {"echo S3CRET; echo S3CRET >&2; exit 3", "exited with code 3"},
		"empty":   {"echo S3CRET >&2", "printed nothing"},
		"timeout": {"echo S3CRET; echo S3CRET >&2; sleep 5", "timed out"},
	} {
		fake(t, "gh", c.script)
		start := time.Now()
		_, read, _ := Auth{GHCR: &struct{}{}}.Credential()
		_, err := read()
		if err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "S3CRET") || time.Since(start) > 3*time.Second {
			t.Errorf("%s: %v after %v", name, err, time.Since(start))
		}
	}
}
