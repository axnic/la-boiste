package daemon

import (
	"context"

	"la-boiste/internal/runtime/sandbox"
)

// Service is one thing the daemon serves to the sandbox: the registry proxy,
// the SSH agent filter, the MCP service. The daemon calls
// the methods in this order: Start once, then Provision after every (re)start
// of the MicroVM, then Close when it exits.
type Service interface {
	// Name names the service in logs and errors.
	Name() string
	// Start opens the Host sockets (in the state directory, mode 0600) and
	// returns their routes. The routes go to the MicroVM when it is created.
	Start(ctx context.Context) ([]sandbox.Route, error)
	// Provision makes the service work inside the MicroVM. It is idempotent:
	// the daemon calls it again after each failure and each restart of the
	// MicroVM. restart is true until one provisioning of this daemon succeeds:
	// the connections of the previous daemon are dead (see Guest.RelayTCP).
	Provision(ctx context.Context, g *sandbox.Guest, restart bool) error
	// Close closes the sockets. It never stops the MicroVM.
	Close()
}

// Restarter is a Service with processes that `start` can run again, when the
// daemon runs already.
type Restarter interface {
	RestartDead()
}

// Setup prepares the inside of the MicroVM after the services are provisioned
// (container engine, git, volumes). It is idempotent, as Service.Provision.
type Setup func(ctx context.Context, g *sandbox.Guest) error
