package daemon

import (
	"context"
	"encoding/json"
	"maps"
	"net"
	"os"
	"sync"
	"time"

	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/state"
)

// Reporter is a Service that tells more about itself to `status`: a detail,
// and for the MCP aggregator, its servers. Report must not block: a client
// waits for it.
type Reporter interface {
	Report() state.Health
}

// askTimeout bounds a question to the daemon: a daemon that does not answer in
// this time counts as no answer.
const askTimeout = 2 * time.Second

// health keeps the outcome of the last provisioning of each service, for the
// control socket.
type health struct {
	svcs []Service

	mu     sync.Mutex
	states map[string]state.Health // by service; absent: not provisioned in this MicroVM
}

func newHealth(svcs []Service) *health {
	return &health{svcs: svcs, states: map[string]state.Health{}}
}

// set records the outcome of the provisioning of svc.
func (h *health) set(svc Service, err error) {
	st := state.Health{State: state.ServiceRunning}
	if err != nil {
		st = state.Health{State: state.ServiceFailed, Error: err.Error()}
	}

	h.mu.Lock()
	h.states[svc.Name()] = st
	h.mu.Unlock()
}

// reset forgets the provisioning: the MicroVM stopped.
func (h *health) reset() {
	h.mu.Lock()
	clear(h.states)
	h.mu.Unlock()
}

// report is the state of each service, in the order of start.
func (h *health) report() []state.Health {
	h.mu.Lock()
	states := maps.Clone(h.states)
	h.mu.Unlock()

	out := make([]state.Health, 0, len(h.svcs))

	for _, svc := range h.svcs {
		var r state.Health
		if rep, ok := svc.(Reporter); ok {
			r = rep.Report()
		}

		st, ok := states[svc.Name()]
		if !ok {
			st.State = state.ServiceStarting
		}

		r.Name, r.State, r.Error = svc.Name(), st.State, st.Error
		out = append(out, r)
	}

	return out
}

// serveControl answers the state of the services on the control socket of d:
// one JSON list for each connection. Close the listener to stop it.
func serveControl(ctx context.Context, d state.Dir, h *health) (net.Listener, error) {
	ln, err := sandbox.ListenUnix(ctx, d.Path(state.Control))
	if err != nil {
		return nil, err
	}

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}

			go func() {
				defer c.Close() //nolint:errcheck // one answer, nothing to report

				_ = c.SetWriteDeadline(time.Now().Add(askTimeout)) // a client that does not read is dropped
				_ = json.NewEncoder(c).Encode(h.report())          // the client gives up on a broken answer
			}()
		}
	}()

	return ln, nil
}

// closeControl stops the control socket and removes it.
func closeControl(d state.Dir, ln net.Listener) {
	_ = ln.Close()                       // ends the accept loop; nothing to report on exit
	_ = os.Remove(d.Path(state.Control)) // gone already is fine
}

// Ask returns the state of the services of the daemon of d. It fails when no
// daemon answers within 2 seconds.
func Ask(ctx context.Context, d state.Dir) ([]state.Health, error) {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	c, err := new(net.Dialer).DialContext(ctx, "unix", d.Path(state.Control))
	if err != nil {
		return nil, err
	}
	defer c.Close() //nolint:errcheck // one answer, nothing to report

	if deadline, ok := ctx.Deadline(); ok {
		_ = c.SetDeadline(deadline) // a failed deadline shows as a failed read
	}

	var out []state.Health
	if err := json.NewDecoder(c).Decode(&out); err != nil {
		return nil, err
	}

	return out, nil
}
