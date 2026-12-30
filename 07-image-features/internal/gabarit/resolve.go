package gabarit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"la-boiste/experimentations/imagefeatures/internal/proxy"
)

// commandTimeout is how long fnox, gh or gcloud may run.
var commandTimeout = 30 * time.Second

// Secret is a string that never prints (proxy.Secret).
type Secret = proxy.Secret

// Fnox names one secret of fnox.
type Fnox struct {
	Config  string `json:"config"` // absolute after Parse
	Profile string `json:"profile"`
	Key     string `json:"key"`
}

// Source says where a secret comes from. Exactly one field is set.
type Source struct {
	Env  string `json:"env"`
	Fnox *Fnox  `json:"fnox"`
}

// Password is a literal or a source.
type Password struct {
	Literal Secret
	From    *Source
}

// UnmarshalJSON reads the string or the {from: ...} object.
func (p *Password) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		return json.Unmarshal(b, (*string)(&p.Literal))
	}
	var o struct {
		From *Source `json:"from"`
	}
	err := json.Unmarshal(b, &o)
	p.From = o.From
	return err
}

// Auth is the credential of an upstream registry: GHCR, GCR, or a username
// and a password.
type Auth struct {
	GHCR     *struct{} `json:"ghcr"`
	GCR      *struct{} `json:"gcr"`
	Username string    `json:"username"`
	Password Password  `json:"password"`
}

// The usernames that go with the host tokens. "oauth2accesstoken" is the one
// Google documents. GitHub takes any non-empty name with a token.
const (
	ghcrUser = "x-access-token"
	gcrUser  = "oauth2accesstoken"
)

// Credential returns the username, the function that reads the password, and
// whether reading it again can give a new one (after a 401).
func (a Auth) Credential() (user string, read func() (string, error), renewable bool) {
	switch {
	case a.GHCR != nil:
		// --hostname: GH_HOST must not send the token of another host to ghcr.io.
		return ghcrUser, func() (string, error) { return run("gh", "auth", "token", "--hostname", "github.com") }, true
	case a.GCR != nil:
		return gcrUser, func() (string, error) { return run("gcloud", "auth", "print-access-token") }, true
	case a.Password.From != nil:
		src := *a.Password.From
		return a.Username, src.Resolve, src.Fnox != nil
	}
	return a.Username, func() (string, error) {
		if a.Password.Literal == "" {
			return "", errors.New("empty password")
		}
		return a.Password.Literal.Reveal(), nil
	}, false
}

// Resolve reads the secret. The errors never contain the secret or the output
// of a command (it could print the secret).
func (s Source) Resolve() (string, error) {
	switch {
	case s.Env != "":
		v, ok := os.LookupEnv(s.Env)
		if !ok || v == "" {
			return "", fmt.Errorf("environment variable %s is not set", s.Env)
		}
		return v, nil
	case s.Fnox != nil:
		v, err := run("fnox", "--config", s.Fnox.Config, "--profile", s.Fnox.Profile,
			"--non-interactive", "--no-daemon", "get", "--", s.Fnox.Key)
		if err != nil {
			return "", fmt.Errorf("fnox secret %q: %w", s.Fnox.Key, err)
		}
		return v, nil
	}
	return "", errors.New("empty secret source")
}

// run returns what the command prints, trimmed.
func run(command string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	var out bytes.Buffer
	c := exec.CommandContext(ctx, command, args...)
	c.Stdout = &out           // stderr is dropped on purpose
	c.WaitDelay = time.Second // a child of the command can keep the pipe open
	if err := c.Run(); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("command %q timed out", command)
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return "", fmt.Errorf("command %q exited with code %d", command, ee.ExitCode())
		}
		return "", fmt.Errorf("command %q: %w", command, errors.Unwrap(err))
	}
	v := strings.TrimSpace(out.String())
	if v == "" {
		return "", fmt.Errorf("command %q printed nothing", command)
	}
	return v, nil
}
