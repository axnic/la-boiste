package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// health keeps the outcome of the last setup of the sandbox and of the last
// provisioning of each service, for the control socket.
type health struct {
	svcs []Service

	mu     sync.Mutex
	setup  error                   // the last setup; errNotSetUp: not set up in this MicroVM
	states map[string]state.Health // by service; absent: not provisioned in this MicroVM
}

// errNotSetUp marks a sandbox that is not set up in the current MicroVM yet.
var errNotSetUp = errors.New("not set up")

func newHealth(svcs []Service) *health {
	return &health{svcs: svcs, setup: errNotSetUp, states: map[string]state.Health{}}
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

// setUp records the outcome of the setup of the sandbox.
func (h *health) setUp(err error) {
	h.mu.Lock()
	h.setup = err
	h.mu.Unlock()
}

// reset forgets the setup and the provisioning: the MicroVM stopped.
func (h *health) reset() {
	h.mu.Lock()
	h.setup = errNotSetUp
	clear(h.states)
	h.mu.Unlock()
}

// report is the setup of the sandbox, and the state of each service in the
// order of start.
func (h *health) report() state.Answer {
	h.mu.Lock()
	setup, states := h.setup, maps.Clone(h.states)
	h.mu.Unlock()

	out := state.Answer{Setup: state.Setup{State: state.SetupDone}, Services: make([]state.Health, 0, len(h.svcs))}

	switch {
	case errors.Is(setup, errNotSetUp):
		out.Setup.State = state.SetupPending
	case setup != nil:
		out.Setup = state.Setup{State: state.SetupFailed, Error: setup.Error()}
	}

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
		out.Services = append(out.Services, r)
	}

	return out
}

// serveControl answers the setup of the sandbox and the state of the services
// on the control socket of d: one JSON object for each connection. Close the listener to stop it.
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

// ErrUnreadable is the error of Ask when the daemon answered, but in a form
// that this CLI cannot read: a daemon of another version of la boiste.
var ErrUnreadable = errors.New("unreadable answer")

// Ask returns the setup of the sandbox and the state of the services of the
// daemon of d. It fails when no daemon answers within 2 seconds, and with
// ErrUnreadable when the answer is not one that it knows.
func Ask(ctx context.Context, d state.Dir) (state.Answer, error) {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	c, err := new(net.Dialer).DialContext(ctx, "unix", d.Path(state.Control))
	if err != nil {
		return state.Answer{}, err
	}
	defer c.Close() //nolint:errcheck // one answer, nothing to report

	if deadline, ok := ctx.Deadline(); ok {
		_ = c.SetDeadline(deadline) // a failed deadline shows as a failed read
	}

	var raw json.RawMessage
	if err := json.NewDecoder(c).Decode(&raw); err != nil { // a read that fails or ends early: no answer
		return state.Answer{}, err
	}

	var out state.Answer
	if err := json.Unmarshal(raw, &out); err == nil {
		return out, nil
	}

	var list []state.Health
	if err := json.Unmarshal(raw, &list); err != nil {
		return state.Answer{}, fmt.Errorf("%w: %w", ErrUnreadable, err)
	}

	return legacyAnswer(list), nil
}

// legacySetup gives the setup state of each state of the old service
// "provision".
var legacySetup = map[string]string{
	state.ServiceRunning:  state.SetupDone,
	state.ServiceStarting: state.SetupPending,
	state.ServiceFailed:   state.SetupFailed,
}

// legacyAnswer reads the answer of an older daemon: one list of services,
// where the service "provision" was the setup of the sandbox.
// ponytail: remove when no daemon of before the Answer object can run.
func legacyAnswer(list []state.Health) state.Answer {
	out := state.Answer{Setup: state.Setup{State: state.SetupPending}, Services: []state.Health{}}

	for _, h := range list {
		if h.Name != "provision" {
			out.Services = append(out.Services, h)

			continue
		}

		out.Setup = state.Setup{State: legacySetup[h.State], Error: h.Error}
	}

	return out
}
