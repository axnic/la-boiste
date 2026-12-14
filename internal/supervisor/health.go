package supervisor

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/axnic/la-boiste/internal/i18n"
	"github.com/axnic/la-boiste/internal/rpc"
	"github.com/axnic/la-boiste/internal/stack"
)

// checks builds the status the API returns: the supervisor, the containers, the relay, the idle clock, the backends of the vMCP,
// and the la-boiste-agent with the checks its own server reports.
func (s *server) checks() []*rpc.Check {
	s.mu.Lock()
	sessions, ports, idleSince := s.sessions, s.ports, s.idleSince
	backends := slices.Clone(s.backends)
	agent := s.agent
	s.mu.Unlock()

	out := []*rpc.Check{check(i18n.Sprintf("supervisor"), rpc.Verdict_VERDICT_OK,
		i18n.Sprintf("running for %s, %d session(s) open", since(time.Now(), s.started), sessions), "")}

	sandbox, running := s.container(stack.AgentSandbox, "agent-sandbox", i18n.Sprintf("run la-boiste up"))
	out = append(out, sandbox)

	if len(backends) > 0 {
		vmcp, _ := s.container("vmcp", "vmcp", i18n.Sprintf("run la-boiste up"))
		out = append(out, vmcp)
	}

	registry, _ := s.container(registryService, "registry", i18n.Sprintf("run la-boiste up"))
	out = append(out, registry, s.relayCheck(ports), s.idleCheck(sessions, idleSince, time.Now()))

	if running {
		out = append(out, s.backendChecks(backends)...)
	}

	agentOut := agentChecks(agent)
	if len(backends) == 0 {
		// No backend, no vMCP: the agent's check of it is not a fault.
		for _, c := range agentOut {
			if c.Name == "vmcp" {
				c.Verdict, c.Detail, c.Hint = rpc.Verdict_VERDICT_SKIP, i18n.Sprintf("no MCP linked"), ""
			}
		}
	}

	return append(out, agentOut...)
}

// container is the check of one compose service: OK when it runs, KO when it does not, Warn when docker cannot say.
func (s *server) container(service, label, hint string) (*rpc.Check, bool) {
	c, err := s.cfg.PS(service)
	switch {
	case err != nil:
		return check(label, rpc.Verdict_VERDICT_WARN, i18n.Sprintf("state unknown: %s", oneLine(err)), ""), false
	case c == nil || c.State != "running":
		return check(label, rpc.Verdict_VERDICT_KO, i18n.Sprintf("stopped"), hint), false
	}

	return check(label, rpc.Verdict_VERDICT_OK, i18n.Sprintf("running"), ""), true
}

// relayCheck is the port relay: Skip without one, else the relays open.
func (s *server) relayCheck(ports int) *rpc.Check {
	if s.cfg.Forward == nil {
		return check(i18n.Sprintf("relay"), rpc.Verdict_VERDICT_SKIP, i18n.Sprintf("no relay"), "")
	}

	if ports == 0 {
		return check(i18n.Sprintf("relay"), rpc.Verdict_VERDICT_SKIP, i18n.Sprintf("no port relayed"), "")
	}

	return check(i18n.Sprintf("relay"), rpc.Verdict_VERDICT_OK, i18n.Sprintf("%d port(s) relayed", ports), "")
}

// idleCheck is the idle clock: how long until the stop, when no session is open.
func (s *server) idleCheck(sessions int, idleSince, now time.Time) *rpc.Check {
	limit := time.Duration(s.cfg.IdleMinutes) * time.Minute

	switch {
	case limit <= 0:
		return check(i18n.Sprintf("idle"), rpc.Verdict_VERDICT_SKIP, i18n.Sprintf("stop after idle disabled (BOISTE_IDLE_MINUTES=0)"), "")
	case sessions > 0:
		return check(i18n.Sprintf("idle"), rpc.Verdict_VERDICT_OK, i18n.Sprintf("%d session(s) open: no stop", sessions), "")
	}

	left := max(limit-now.Sub(idleSince), 0)

	return check(i18n.Sprintf("idle"), rpc.Verdict_VERDICT_OK, i18n.Sprintf("stop in %s without session", left.Round(time.Second)), "")
}

// backendChecks is one check per backend the vMCP links, from the vMCP's own health check, read through the agent-sandbox. A
// backend the vMCP does not report, or a vMCP the agent-sandbox cannot ask, is not OK, and the detail says which.
func (s *server) backendChecks(backends []string) []*rpc.Check {
	if len(backends) == 0 {
		return nil
	}

	health, err := s.vmcpHealth()

	out := make([]*rpc.Check, 0, len(backends))
	for _, name := range backends {
		label := "mcp " + name

		switch status, ok := health[name]; {
		case err != nil:
			out = append(out, check(label, rpc.Verdict_VERDICT_KO, i18n.Sprintf("vMCP unreachable from the agent-sandbox: %s", oneLine(err)), ""))
		case ok && status == "healthy":
			out = append(out, check(label, rpc.Verdict_VERDICT_OK, i18n.Sprintf("linked"), ""))
		case ok && status == "unhealthy":
			out = append(out, check(label, rpc.Verdict_VERDICT_KO, i18n.Sprintf("vMCP: failing backend"), ""))
		case ok:
			out = append(out, check(label, rpc.Verdict_VERDICT_WARN, i18n.Sprintf("vMCP: %s", status), ""))
		default:
			out = append(out, check(label, rpc.Verdict_VERDICT_WARN, i18n.Sprintf("missing from the vMCP health state"), ""))
		}
	}

	return out
}

// vmcpHealth returns the status the vMCP gives each backend: healthy, degraded, unhealthy or unknown.
func (s *server) vmcpHealth() (map[string]string, error) {
	res, err := s.cfg.InSandbox("curl", "-fsS", vmcpHealthURL)
	if err != nil {
		return nil, err
	}

	if res.Code != 0 {
		return nil, fmt.Errorf("curl code %d : %s", res.Code, strings.Join(strings.Fields(res.Stderr), " "))
	}

	var doc struct {
		Backends map[string]struct {
			Status string
		} `json:"backends"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &doc); err != nil {
		return nil, i18n.Wrap(i18n.Sprintf("vMCP response unreadable: %v", err), err)
	}

	out := make(map[string]string, len(doc.Backends))
	for name, b := range doc.Backends {
		out[name] = b.Status
	}

	return out, nil
}

// agentChecks is the la-boiste-agent as the supervisor sees it: Skip until a probe ran; KO after
// AgentFailures failed probes in a row, Warn while the failures stay below that. Else OK, with the checks la-boiste-agent reports itself.
func agentChecks(a agentState) []*rpc.Check {
	switch {
	case !a.probed:
		return []*rpc.Check{check("la-boiste-agent", rpc.Verdict_VERDICT_SKIP, i18n.Sprintf("not probed yet"), "")}
	case a.fails >= AgentFailures:
		return []*rpc.Check{check("la-boiste-agent", rpc.Verdict_VERDICT_KO, i18n.Sprintf("la-boiste-agent KO: %d failures: %s", a.fails, a.err), "")}
	case a.fails > 0:
		return []*rpc.Check{check("la-boiste-agent", rpc.Verdict_VERDICT_WARN, i18n.Sprintf("%d failure(s): %s", a.fails, a.err), "")}
	}

	return append([]*rpc.Check{check("la-boiste-agent", rpc.Verdict_VERDICT_OK, i18n.Sprintf("responds"), "")}, a.checks...)
}

// check builds one check.
func check(name string, v rpc.Verdict, detail, hint string) *rpc.Check {
	return &rpc.Check{Name: name, Verdict: v, Detail: detail, Hint: hint}
}

// since is the age of t at now, to the second: "2 h 3 min 4 s" is written "2h3m4s".
func since(now, t time.Time) string {
	return now.Sub(t).Round(time.Second).String()
}
