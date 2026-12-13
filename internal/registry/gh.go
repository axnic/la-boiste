package registry

import (
	"errors"
	"github.com/axnic/la-boiste/internal/i18n"
	"strings"
	"time"

	"github.com/axnic/la-boiste/internal/exec"
)

// GH is the module of the ghcr.io host: the token of `gh auth token`, the one the GitHub CLI holds on the host. bin is the
// absolute path of gh. Its stdin is /dev/null, and it takes no argument: the token is read from gh, never from the owner.
// Such a token carries the rights of the whole GitHub account; a host declared static with a fine-grained PAT is the
// narrower choice.
func GH(bin string) Module {
	return func(string) (Entry, error) {
		r, err := exec.Run(exec.Cmd{Name: bin, Args: []string{"auth", "token"}, Timeout: 30 * time.Second})
		if err != nil {
			return Entry{}, err
		}

		if token := strings.TrimSpace(r.Stdout); r.Code == 0 && token != "" {
			return Entry{Username: "token", Password: token}, nil
		}

		reason, _, _ := strings.Cut(strings.TrimSpace(r.Stderr), "\n")
		if reason == "" {
			reason = i18n.Sprintf("gh auth token failed")
		}

		return Entry{}, errors.New(reason)
	}
}
