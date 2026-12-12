package cli

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"os"
	"os/user"
	"strconv"

	"google.golang.org/grpc"

	"github.com/axnic/boiste/internal/agent/client"
	"github.com/axnic/boiste/internal/agent/server"
	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/motd"
	"github.com/axnic/boiste/internal/pki"
	"github.com/axnic/boiste/internal/rpc"
	"github.com/axnic/boiste/internal/ui"
)

// The boiste-agent server listens on every address of the agent-sandbox; the agent's own commands dial it on the loopback.
const agentListen = ":4484"

// caKey is the CA key of the link as the entrypoint copies it for this server: owned by its user, 0600. The mount holds the
// original, which only root reads.
const caKey = "/run/boiste-agent/ca.key"

// agentUser owns the CLI's certificate.
const agentUser = "agent"

// Serve is `boiste-agent _ serve`: the agent's gRPC server, in the foreground, started beside sshd. It issues its own
// certificate and the CLI's one, renews them, and serves over mTLS.
type Serve struct{}

// Run serves the agent's services until the listener closes.
func (Serve) Run(app *clirun.App) error {
	ca, err := pki.LoadCA(app.P, client.CACert(), caKey)
	if err != nil {
		return i18n.Wrap(app.P.Sprintf("boiste-agent _ serve: %v", err), err)
	}

	owner, err := agentUID()
	if err != nil {
		return i18n.Wrap(app.P.Sprintf("boiste-agent _ serve: %v", err), err)
	}

	id, err := pki.NewIdentity(ca, pki.CNAgent, []string{pki.CNAgent, "localhost"}, []net.IP{net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return i18n.Wrap(app.P.Sprintf("boiste-agent _ serve: certificate: %v", err), err)
	}

	cli, err := pki.NewIdentity(ca, pki.CNAgentCLI, nil, nil)
	if err != nil {
		return i18n.Wrap(app.P.Sprintf("boiste-agent _ serve: CLI certificate: %v", err), err)
	}

	if err := writeCLI(cli, owner); err != nil {
		return i18n.Wrap(app.P.Sprintf("boiste-agent _ serve: CLI certificate: %v", err), err)
	}

	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	go id.Run(ctx, pki.RenewEvery, nil)
	go cli.Run(ctx, pki.RenewEvery, func(tls.Certificate) {
		if err := writeCLI(cli, owner); err != nil {
			_, _ = fmt.Fprintf(app.Env.Stderr, "%s\n", app.P.Sprintf("boiste-agent _ serve: renewing the CLI certificate: %v", err))
		}
	})

	lis, err := net.Listen("tcp", agentListen)
	if err != nil {
		return i18n.Wrap(app.P.Sprintf("boiste-agent _ serve: %v", err), err)
	}

	register := func(s grpc.ServiceRegistrar) { server.Register(s, app.P) }

	return rpc.Serve(lis, pki.ServerTLS(id.Certificate, ca), register, grpc.UnaryInterceptor(server.Authorize))
}

// writeCLI writes the CLI's current certificate where the client reads it.
func writeCLI(cli *pki.Identity, owner int) error {
	if err := os.MkdirAll(client.CLIDir, 0o755); err != nil {
		return err
	}

	c, err := cli.Certificate()
	if err != nil {
		return err
	}

	return pki.WriteCertificate(c, client.CLICert(), client.CLIKey(), owner)
}

// agentUID is the uid of the agent user, which owns the CLI's certificate.
func agentUID() (int, error) {
	u, err := user.Lookup(agentUser)
	if err != nil {
		return 0, err
	}

	return strconv.Atoi(u.Uid)
}

// AgentStatus is `boiste-agent status`, in the agent-sandbox: the checks the agent runs from inside, as its server reports
// them. It exits 1 on a KO.
type AgentStatus struct{}

// Run prints the checks of the agent and ends with the verdict of the whole.
func (AgentStatus) Run(app *clirun.App) error {
	clirun.Enter(app, app.P.Sprintf("State of"), app.P.Sprintf("the agent-sandbox"))

	checks, err := client.Checks(context.Background(), app.P)
	if err != nil {
		app.UI.Fail(err.Error())
		return ui.ExitError{Code: 1}
	}

	ko := false

	for _, c := range checks {
		app.UI.Line(motd.CheckLine(c))

		if c.Verdict == rpc.Verdict_VERDICT_KO || c.Verdict == rpc.Verdict_VERDICT_UNSPECIFIED {
			ko = true
		}
	}

	app.UI.Gap()

	if ko {
		app.UI.Fail(app.P.Sprintf("State KO: see above."))
		return ui.ExitError{Code: 1}
	}

	app.UI.Done(app.P.Sprintf("State OK."))

	return nil
}
