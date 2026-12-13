package rpc

import (
	"context"
	"crypto/tls"
	"time"

	"github.com/axnic/la-boiste/internal/i18n"
)

// AgentDial is the address of the agent's server on the loopback of the agent-sandbox: the callers that run there dial it.
const AgentDial = "127.0.0.1:4484"

// AgentCallTimeout bounds the status call to the agent's server.
const AgentCallTimeout = 10 * time.Second

// AgentChecks asks the agent's server for its checks, over mTLS with tlsConf (a client configuration of the CA). With fresh,
// the agent makes a round now; otherwise it answers with its last round.
func AgentChecks(ctx context.Context, tlsConf *tls.Config, fresh bool) ([]*Check, error) {
	conn, err := Dial(AgentDial, tlsConf)
	if err != nil {
		return nil, i18n.Wrap(i18n.Sprintf("agent unreachable: %v", err), err)
	}

	defer func() { _ = conn.Close() }()

	ctx, cancel := context.WithTimeout(ctx, AgentCallTimeout)
	defer cancel()

	res, err := NewStatusClient(conn).Get(ctx, &StatusRequest{Fresh: fresh})
	if err != nil {
		return nil, i18n.Wrap(i18n.Sprintf("agent unreachable: %v", err), err)
	}

	return res.Checks, nil
}
