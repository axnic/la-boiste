package cli

import (
	"errors"
	"os"
	"regexp"
	"strings"
	"time"

	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/exec"
)

// certRenewTask is the mise task that signs a new user certificate. The messages name it.
const certRenewTask = "mise run ssh:certificate:renew"

// minRemaining is how much validity a certificate must still have to be used: less is refused, with the renewal to run.
const minRemaining = 30 * 24 * time.Hour

// errCertMissing means there is no certificate yet: the renewal task makes one.
func errCertMissing(p *message.Printer) error {
	return errors.New(p.Sprintf("SSH certificate missing: run `%s`", certRenewTask))
}

var validRE = regexp.MustCompile(`Valid: from \S+ to (\S+)`)

// checkCertificate tells whether the certificate at cert can be used at now: it exists, it is not expired, and it has at
// least minRemaining of validity left. It only reads the file: the certificate is signed by the renewal task, never here.
func checkCertificate(p *message.Printer, cert string, now time.Time) error {
	if _, err := os.Stat(cert); errors.Is(err, os.ErrNotExist) {
		return errCertMissing(p)
	}

	res, err := exec.Run(exec.Cmd{Name: "/usr/bin/ssh-keygen", Args: []string{"-L", "-f", cert}, Timeout: 10 * time.Second})
	if err != nil || res.Code != 0 {
		return errors.New(p.Sprintf("SSH certificate unreadable: %s", strings.TrimSpace(res.Stderr)))
	}

	m := validRE.FindStringSubmatch(res.Stdout)
	if m == nil {
		return errors.New(p.Sprintf("SSH certificate unreadable: no end date"))
	}

	to, err := time.ParseInLocation("2006-01-02T15:04:05", m[1], time.Local)
	if err != nil {
		return errors.New(p.Sprintf("SSH certificate unreadable: end date %q", m[1]))
	}

	switch left := to.Sub(now); {
	case left <= 0:
		return errors.New(p.Sprintf("SSH certificate expired on %s: run `%s`", to.Format("2006-01-02"), certRenewTask))
	case left < minRemaining:
		return errors.New(p.Sprintf("SSH certificate valid until %s, less than 30 days: run `%s`", to.Format("2006-01-02"), certRenewTask))
	}

	return nil
}
