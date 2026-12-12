package cli

import (
	"fmt"
	"net"
	"path/filepath"
	"strconv"
	"time"

	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/supervisor/client"
	"github.com/axnic/boiste/internal/ui"
)

// The dependencies of `boiste ssh`. The tests replace them: a connection never starts a real supervisor.
var (
	sshCertCheckFn = func(p *message.Printer, state string, now time.Time) error {
		return checkCertificate(p, filepath.Join(state, "ssh", "boiste-cert.pub"), now)
	}
	sshEnsureFn = client.Ensure
	sshRelayFn  = client.Ssh
)

// sshSteps shows the steps the agent-sandbox takes to start, on stderr: ssh owns stdout, which carries the connection. Each
// step is a spinner, done when the next one starts or the agent-sandbox is ready. Nothing shows when it was already up.
func sshSteps(p *message.Printer, u *ui.UI) (step func(string), finish func(st ui.State)) {
	var sp *ui.Spinner

	end := func(st ui.State) {
		if sp != nil {
			result := p.Sprintf("done")
			if st == ui.KO {
				result = p.Sprintf("failure")
			}
			sp.Stop(st, result, "")
			sp = nil
		}
	}

	step = func(label string) {
		end(ui.OK)

		if label != "" {
			sp = u.Spin(label)
		}
	}

	return step, end
}

// Ssh is `boiste ssh`, the ssh ProxyCommand. It checks the user certificate (it never signs one: a missing or expiring
// certificate is renewed with `mise run ssh:certificate:renew`), starts the supervisor when needed, opens a session on it
// for the whole connection (which brings the agent-sandbox up when its sshd is down), then relays ssh to the
// agent-sandbox's sshd. Host and Port are that sshd, on loopback by default. ssh owns stdin and stdout: only the relay
// bytes go to stdout.
type Ssh struct {
	Host string
	Port int
}

// Run is `boiste ssh`.
func (s *Ssh) Run(app *clirun.App) error {
	if err := sshCertCheckFn(app.P, app.Paths.State, time.Now()); err != nil {
		return fmt.Errorf("boiste: %w", err)
	}

	argv, err := supervisorArgv()
	if err != nil {
		return err
	}

	if err := sshEnsureFn(client.EnsureConfig{
		State:  app.Paths.State,
		Argv:   argv,
		Launch: client.StartDetached,
		P:      app.P,
	}); err != nil {
		return fmt.Errorf("boiste: %w", err)
	}

	step, finish := sshSteps(app.P, ui.New(app.Env.Stderr))

	err = sshRelayFn(app.P, app.Paths.State, net.JoinHostPort(s.Host, strconv.Itoa(s.Port)), app.Env.Stdin, app.Env.Stdout, step)
	if err != nil {
		finish(ui.KO)
	}

	return err
}
