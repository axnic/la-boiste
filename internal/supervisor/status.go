package supervisor

import (
	"encoding/json"
	"github.com/axnic/la-boiste/internal/i18n"
	"path/filepath"
	"slices"
	"time"

	"github.com/axnic/la-boiste/internal/stack"
	"github.com/axnic/la-boiste/internal/store"
)

// statusFile is the file the agent-sandbox reads (share/, mounted read-only): the supervisor's view of the stack. It holds
// names and states only, never a credential.
const statusFile = "status"

// statusDoc is share/status. updated_at moves at each write, so a reader can tell a new round from an old one.
type statusDoc struct {
	Started   time.Time `json:"started"`
	UpdatedAt time.Time `json:"updated_at"`
	Sessions  int       `json:"sessions"`
	Sandbox   stateDoc  `json:"sandbox"`
	Registry  stateDoc  `json:"registry"`
	VMCP      vmcpDoc   `json:"vmcp"`
}

type stateDoc struct {
	State string `json:"state"`
}

// vmcpDoc is the vMCP: "none" when no backend is linked, else its container state and the state of each backend.
type vmcpDoc struct {
	State    string       `json:"state"`
	Backends []backendDoc `json:"backends"`
}

type backendDoc struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

// writeStatus writes share/status. Nothing is written when no share directory is configured (the tests). A failed write is
// logged and the round goes on.
func (s *server) writeStatus() {
	if s.cfg.Share == "" {
		return
	}

	s.mu.Lock()
	sessions := s.sessions
	backends := slices.Clone(s.backends)
	s.mu.Unlock()

	doc := statusDoc{
		Started:   s.started,
		UpdatedAt: time.Now(),
		Sessions:  sessions,
		Sandbox:   stateDoc{containerState(s.cfg.PS, stack.AgentSandbox)},
		Registry:  stateDoc{containerState(s.cfg.PS, registryService)},
		VMCP:      vmcpDoc{State: "none", Backends: []backendDoc{}},
	}

	if len(backends) > 0 {
		doc.VMCP.State = containerState(s.cfg.PS, vmcpService)

		health := map[string]string{}
		if doc.VMCP.State == "running" {
			if h, err := s.vmcpHealth(); err == nil {
				health = h
			}
		}

		for _, name := range backends {
			st, ok := health[name]
			if !ok {
				st = "unknown"
			}

			doc.VMCP.Backends = append(doc.VMCP.Backends, backendDoc{Name: name, State: st})
		}
	}

	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		s.logf(i18n.Sprintf("share/status: %v", err))
		return
	}

	if err := store.WriteAtomicNoBak(filepath.Join(s.cfg.Share, statusFile), append(data, '\n'), 0o644); err != nil {
		s.logf(i18n.Sprintf("share/status: %v", err))
	}
}

// containerState is the state of a compose service: running, stopped, or unknown when docker cannot say.
func containerState(ps func(string) (*stack.Container, error), service string) string {
	c, err := ps(service)
	switch {
	case err != nil:
		return "unknown"
	case c == nil || c.State != "running":
		return "stopped"
	default:
		return "running"
	}
}
