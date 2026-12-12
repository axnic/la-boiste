package motd

import (
	"context"
	"os/user"

	"github.com/axnic/boiste/internal/agent"
	"github.com/axnic/boiste/internal/agent/client"
	"github.com/axnic/boiste/internal/rpc"
	"github.com/axnic/boiste/internal/store"
)

// Banner is the login banner of the agent-sandbox, as printed: the checks come from the agent's server, the user and host
// from the environment, the facts from the disk. An agent that cannot be asked is a KO line, never an error.
func Banner(ctx context.Context, env store.Env) string {
	checks, err := client.Checks(ctx, env.P)
	if err != nil {
		checks = []*rpc.Check{{Name: "agent", Verdict: rpc.Verdict_VERDICT_KO, Detail: err.Error()}}
	}

	return Render(Input{
		Color:  true,
		User:   currentUser(),
		Host:   hostname(env),
		Checks: checks,
		Facts:  agent.ReadFacts(env.Getenv("HOME")),
		P:      env.P,
	})
}

func currentUser() string {
	if u, err := user.Current(); err == nil {
		return u.Username
	}

	return "?"
}

func hostname(env store.Env) string {
	if h, err := env.Hostname(); err == nil {
		return h
	}

	return "?"
}
