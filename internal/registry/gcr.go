package registry

import (
	"errors"
	"github.com/axnic/la-boiste/internal/i18n"
	"strings"
	"time"

	"github.com/axnic/la-boiste/internal/exec"
)

// GCR is the module of the gcr hosts: the access token of gcloud. bin is the absolute path of gcloud. Its
// stdin is /dev/null, so it cannot prompt; when it fails, the reason is a line the owner can act on.
func GCR(bin string) Module {
	return func(string) (Entry, error) {
		r, err := exec.Run(exec.Cmd{Name: bin, Args: []string{"auth", "print-access-token"}, Timeout: 30 * time.Second})
		if err != nil {
			return Entry{}, err
		}

		if token := strings.TrimSpace(r.Stdout); r.Code == 0 && token != "" {
			return Entry{Username: "oauth2accesstoken", Password: token}, nil
		}

		if strings.Contains(strings.ToLower(r.Stderr), "reauth") {
			return Entry{}, errors.New(i18n.Sprintf("gcloud auth login on the host"))
		}

		reason, _, _ := strings.Cut(strings.TrimSpace(r.Stderr), "\n")
		if reason == "" {
			reason = i18n.Sprintf("gcloud auth print-access-token failed")
		}

		return Entry{}, errors.New(reason)
	}
}
