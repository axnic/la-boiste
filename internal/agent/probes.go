// Package agent holds the probes of the agent-sandbox, run from inside it: the vMCP and the tools it exposes, the
// registry, BuildKit, the forwarded SSH agent and the Claude login. Each probe returns an rpc.Check. Nothing here
// reads the supervisor's files: the supervisor is not visible from the agent-sandbox.
package agent

import (
	"context"
	"errors"
	"fmt"
	"github.com/axnic/la-boiste/internal/i18n"
	"maps"
	"net"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/axnic/la-boiste/internal/exec"
	"github.com/axnic/la-boiste/internal/rpc"
	"github.com/axnic/la-boiste/internal/topology"
	"github.com/axnic/la-boiste/pkg/mcpclient"
)

// Timeouts of the probes: a TCP or HTTP probe is short, a command or an MCP session is longer.
const (
	shortTimeout = 5 * time.Second
	longTimeout  = 60 * time.Second
)

// Checks runs every probe and returns the results: the vMCP, the tools it exposes per backend, the registry, BuildKit,
// the SSH agent and the Claude login.
// The probes are independent, so they run at once: the time of the round is the slowest probe, not their sum.
func Checks(ctx context.Context) []*rpc.Check {
	var (
		wg            sync.WaitGroup
		vmcpCheck, cl *rpc.Check
		reg, bk       *rpc.Check
		tools         []mcpclient.Tool
	)

	wg.Add(4)
	go func() { defer wg.Done(); vmcpCheck, tools = vmcp(ctx, topology.VMCPURL) }()
	go func() { defer wg.Done(); cl = claude(ctx) }()
	go func() { defer wg.Done(); reg = registry(ctx, topology.RegistryURL) }()
	go func() { defer wg.Done(); bk = buildKit(topology.BuildKitAddr) }()
	wg.Wait()

	// The Claude MCP line sits right under the vMCP one.
	out := []*rpc.Check{vmcpCheck, cl}
	out = append(out, toolChecks(tools)...)

	return append(out, reg, bk)
}

// VMCP is the vMCP probe alone, for the status of the agent-sandbox.
func VMCP(ctx context.Context, url string) *rpc.Check {
	c, _ := vmcp(ctx, url)
	return c
}

// vmcp asks the vMCP at url for its tools. The tools come back with the check, so the tools probes do not ask again.
func vmcp(ctx context.Context, url string) (*rpc.Check, []mcpclient.Tool) {
	c := &rpc.Check{Name: "vmcp"}

	ctx, cancel := context.WithTimeout(ctx, shortTimeout)
	defer cancel()

	cl, err := mcpclient.Open(ctx, url)
	if err != nil {
		// No vmcp container means no DNS name: the vMCP is not deployed, which the supervisor reports as no MCP linked.
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			c.Verdict, c.Detail = rpc.Verdict_VERDICT_SKIP, i18n.Sprintf("no MCP linked")

			return c, nil
		}

		return fail(c, i18n.Sprintf("unreachable on %s: %s", topology.VMCPAddr, err.Error())), nil
	}

	tools, err := cl.ListTools(ctx)
	if err != nil {
		return fail(c, i18n.Sprintf("tools/list: %s", err.Error())), nil
	}

	// With no MCP server linked the vMCP serves only the built-in backend, which exposes no tool: that is "no MCP linked", not a fault.
	if len(tools) == 0 {
		c.Verdict, c.Detail = rpc.Verdict_VERDICT_SKIP, i18n.Sprintf("no MCP linked")
		return c, nil
	}

	c.Verdict, c.Detail = rpc.Verdict_VERDICT_OK, i18n.Sprintf("responds, %d tool(s)", len(tools))

	return c, tools
}

// toolChecks gives one line per backend: the vMCP names each tool backend_tool, so the backend is the prefix before the
// first underscore.
func toolChecks(tools []mcpclient.Tool) []*rpc.Check {
	count := map[string]int{}

	for _, t := range tools {
		backend, _, _ := strings.Cut(t.Name, "_")
		count[backend]++
	}

	var out []*rpc.Check

	for _, backend := range slices.Sorted(maps.Keys(count)) {
		out = append(out, &rpc.Check{
			Name:    "MCP " + backend,
			Verdict: rpc.Verdict_VERDICT_OK,
			Detail:  i18n.Sprintf("%d tool(s)", count[backend]),
		})
	}

	return out
}

// registry reads the root of the registry API. zot answers 200 to a client that may read it and 401 to one that must
// authenticate: the agent-sandbox has no credentials, so 401 is the expected answer and proves the registry is up.
func registry(ctx context.Context, base string) *rpc.Check {
	c := &rpc.Check{Name: i18n.Sprintf("registry")}

	ctx, cancel := context.WithTimeout(ctx, shortTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v2/", nil)
	if err != nil {
		return fail(c, err.Error())
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fail(c, err.Error())
	}

	_ = res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK:
		c.Verdict, c.Detail = rpc.Verdict_VERDICT_OK, i18n.Sprintf("zot %s (read only)", topology.RegistryAddr)
	case http.StatusUnauthorized:
		c.Verdict, c.Detail = rpc.Verdict_VERDICT_OK, i18n.Sprintf("zot %s reachable, authentication required", topology.RegistryAddr)
	default:
		return fail(c, fmt.Sprintf("HTTP %d", res.StatusCode))
	}

	return c
}

// buildKit dials the BuildKit daemon of the compose network.
func buildKit(addr string) *rpc.Check {
	c := &rpc.Check{Name: "buildkit"}

	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return fail(c, i18n.Sprintf("%s unreachable", addr))
	}

	_ = conn.Close()

	c.Verdict, c.Detail = rpc.Verdict_VERDICT_OK, addr

	return c
}

// claude reads `claude mcp list`: the vMCP must be connected there. Without claude on the PATH the check is skipped.
func claude(ctx context.Context) *rpc.Check {
	c := &rpc.Check{Name: "claude mcp"}

	claudeBin := os.Getenv("BOISTE_CLAUDE")
	if _, err := os.Stat(claudeBin); claudeBin == "" || err != nil {
		c.Verdict, c.Detail = rpc.Verdict_VERDICT_SKIP, i18n.Sprintf("claude not in PATH")
		return c
	}

	// la-boiste-agent runs this, not the agent: claude is the image's binary, and it reads the agent's config from the agent's
	// home (the mise shims need a home la-boiste-agent cannot write).
	res, err := exec.Run(exec.Cmd{
		Name:    claudeBin,
		Args:    []string{"mcp", "list"},
		Env:     []string{"HOME=" + agentHome, "CLAUDE_CONFIG_DIR=" + agentHome + "/.claude"},
		Timeout: longTimeout,
	})
	if err != nil {
		return fail(c, err.Error())
	}

	if !connected.MatchString(res.Stdout + res.Stderr) {
		// A setting of the user's Claude, not a fault of the stack: a warning, as for the agent's SSH key.
		c.Verdict, c.Detail = rpc.Verdict_VERDICT_WARN, i18n.Sprintf("%s not connected (claude mcp add)", topology.MCPServerName)
		return c
	}

	c.Verdict, c.Detail = rpc.Verdict_VERDICT_OK, i18n.Sprintf("%s connected", topology.MCPServerName)

	return c
}

// agentHome is the agent's home, which holds its Claude config. The claude binary is BOISTE_CLAUDE, set by the image
// (images/agent-sandbox): claude is installed outside mise, under /runtimes/claude.
const agentHome = "/home/agent"

// connected matches the line of the vMCP server in `claude mcp list`, which reads "<name>: ... Connected".
var connected = regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(topology.MCPServerName) + `:.*Connected`)

// fail, warn: a check that has a verdict and a detail. A probe that never sets its verdict stays UNSPECIFIED, which the
// readers show as KO.
func fail(c *rpc.Check, detail string) *rpc.Check {
	c.Verdict, c.Detail = rpc.Verdict_VERDICT_KO, detail
	return c
}

func warn(c *rpc.Check, detail string) *rpc.Check {
	c.Verdict, c.Detail = rpc.Verdict_VERDICT_WARN, detail
	return c
}
