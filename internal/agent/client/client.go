// Package client is how the CLI of the agent-sandbox reaches the agent's server: over mTLS, with the CA of the link and
// the CLI's own certificate, which the server writes in CLIDir. `la-boiste-agent status` and the banner ask through it.
package client

import (
	"context"
	"crypto/tls"
	"path/filepath"

	"github.com/axnic/la-boiste/internal/i18n"
	"github.com/axnic/la-boiste/internal/pki"
	"github.com/axnic/la-boiste/internal/rpc"
)

// PKIDir holds the certificate of the CA of the link, mounted by compose (public).
const PKIDir = "/etc/boiste/pki"

// CLIDir holds the certificate the server issues for the CLI of the agent-sandbox. The server writes it at each start and
// each renewal, owned by the agent user: the CLI reads it, and cannot sign with anything. It is not under /run/boiste,
// which the host mounts read-only.
const CLIDir = "/run/boiste-cli"

// CACert is the certificate of the CA of the link.
func CACert() string { return filepath.Join(PKIDir, "ca.crt") }

// CLICert and CLIKey are the CLI's certificate and its key, in CLIDir.
func CLICert() string { return filepath.Join(CLIDir, "agent-cli.crt") }
func CLIKey() string  { return filepath.Join(CLIDir, "agent-cli.key") }

// Checks asks the agent's server for its checks, over mTLS. The CLI holds the CA certificate and its own certificate.
// Checks asks the agent's server for its checks: with fresh, a round made now; otherwise its last round.
func Checks(ctx context.Context, fresh bool) ([]*rpc.Check, error) {
	ca, err := pki.LoadCACertificate(CACert())
	if err != nil {
		return nil, i18n.Wrap(i18n.Sprintf("agent unreachable: %v", err), err)
	}

	get := func() (tls.Certificate, error) { return pki.LoadCertificate(CLICert(), CLIKey()) }

	return rpc.AgentChecks(ctx, pki.ClientTLS(get, ca, pki.CNAgent), fresh)
}
