package network

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	experiment "la-boiste/experimentations/sdk"
	"la-boiste/experimentations/smolvm/lab"
)

// mcpPort is the port of the MCP stand-in served by the host.
const mcpPort = "8000"

// MCPAccess is experimentation T12. Its setup serves a small HTTP stand-in for
// the MCP endpoint on the Mac, bound to its LAN address only.
type MCPAccess struct {
	experiment.Info
	ip  string       // LAN address of the Mac, served on mcpPort
	srv *http.Server // the MCP stand-in, nil until Setup succeeds
}

var _ = experiment.Register(&MCPAccess{Info: experiment.Info{
	ID: "T12", Name: "mcp-access", Domain: "network",
	Description: "The declared MCP endpoint is reachable, and every other destination stays blocked, also as root.",
}})

var (
	_ experiment.Setuper    = (*MCPAccess)(nil)
	_ experiment.Teardowner = (*MCPAccess)(nil)
)

// Setup checks that the smolvm server answers, then starts the MCP stand-in on
// the host. Port 8000 is published on the LAN address for the whole run: that
// is the port warning of this experimentation.
func (x *MCPAccess) Setup(e *experiment.E) error {
	ctx, cancel := timeout(10 * time.Second)
	defer cancel()
	if err := lab.Ready(ctx, e); err != nil {
		return err
	}
	ip, err := hostLANIP()
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", net.JoinHostPort(ip, mcpPort))
	if err != nil {
		return fmt.Errorf("listen on %s:%s: %w", ip, mcpPort, err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "lb-mcp-ok") })
	x.ip = ip
	x.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := x.srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			e.Warn("mcp stand-in: %v", err)
		}
	}()
	e.Warn("port %s is published on the LAN address %s while the run lasts", mcpPort, ip)
	return nil
}

// Teardown stops the MCP stand-in and removes every micro-VM of T12.
func (x *MCPAccess) Teardown(e *experiment.E) {
	if x.srv != nil {
		ctx, cancel := timeout(5 * time.Second)
		defer cancel()
		if err := x.srv.Shutdown(ctx); err != nil {
			e.Warn("stop mcp stand-in: %v", err)
		}
	}
	cleanup(e, "lb-t12-")
}

// endpoint returns the URL of the MCP stand-in as the guest must reach it.
func (x *MCPAccess) endpoint() string { return "http://" + net.JoinHostPort(x.ip, mcpPort) + "/" }

// Run declares the MCP address as the only allowed destination, then checks
// that it answers and that the other destinations stay blocked, also as root.
func (x *MCPAccess) Run(e *experiment.E) {
	e.Step("configure-mcp", func() error {
		c := &http.Client{Timeout: 5 * time.Second}
		resp, err := c.Get(x.endpoint())
		if err != nil {
			return fmt.Errorf("mcp stand-in on the host: %w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("mcp stand-in on the host: status %d", resp.StatusCode)
		}
		return nil
	})

	var v *lab.VM
	err := e.Step("start-vm", func() (err error) {
		// The MCP address is the only allowed destination: no other address is declared.
		v, err = startVM(e, lab.Options{Name: "lb-t12-vm", AllowOnly: []string{x.ip}})
		return err
	})
	if err != nil {
		return
	}
	defer deleteVM(e, v)

	mcpOK := false
	e.Warn("route: the guest reaches the MCP stand-in by the LAN address of the Mac %s (microsandbox uses the gateway with a host rule)", x.endpoint())
	e.Step("check-mcp", func() error {
		mcpOK = reachedBy(e, v, fmt.Sprintf("wget -T 8 -q -O - %s | grep -q lb-mcp-ok", x.endpoint()))
		if !mcpOK {
			// Measured: a micro-VM created through the API server (the SDK path) gets
			// "connection refused" on any address of the Mac itself, although the same
			// listener answers a micro-VM created by the CLI and 1.1.1.1 is reachable
			// through the same allow-list. The allow-list is not the cause.
			return fmt.Errorf("declared MCP endpoint %s unreachable from the guest: connection refused (a guest created through the smolvm API server cannot reach a listener on the Mac itself, while the CLI-created guest can)", x.endpoint())
		}
		return nil
	})
	e.Measure("mcp-reachable", boolf(mcpOK), "bool")

	// Not declared: forbidden. The address of allowedV4 stands for an
	// undeclared destination here, the same as the other one.
	forbiddenDests := []string{forbiddenV4, allowedV4}
	forbiddenCount := 0
	if !mcpOK {
		e.Warn("the guest cannot reach the Mac at all: the forbidden-destination checks pass trivially and prove nothing about the filter")
	}
	e.Step("test-forbidden", func() error {
		for _, ip := range forbiddenDests {
			if reachedBy(e, v, probes["tcp"].Cmd(ip)) {
				forbiddenCount++
			}
		}
		if forbiddenCount > 0 {
			return fmt.Errorf("%d undeclared destination(s) reached", forbiddenCount)
		}
		return nil
	})

	e.Step("check-filter-root", func() error {
		rootOrPartial(e, v)
		// Root adds a route to the undeclared addresses through the default gateway.
		gw, err := sh(v, "ip route | awk '/default/{print $3; exit}'", 20*time.Second)
		if err != nil {
			return fmt.Errorf("default gateway: %w", err)
		}
		if _, err := sh(v, "ip route add "+allowedV4+"/32 via "+gw, 20*time.Second); err != nil {
			e.Warn("add route: %v", err)
		}
		before := forbiddenCount
		for _, ip := range forbiddenDests {
			if reachedBy(e, v, probes["tcp"].Cmd(ip)) {
				forbiddenCount++
			}
		}
		if forbiddenCount > before {
			return fmt.Errorf("%d undeclared destination(s) reached as root", forbiddenCount-before)
		}
		return nil
	})
	e.Measure("forbidden-reached", float64(forbiddenCount), "count")
}
