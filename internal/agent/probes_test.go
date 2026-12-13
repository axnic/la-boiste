package agent

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/axnic/la-boiste/internal/rpc"
	"github.com/axnic/la-boiste/pkg/mcpclient"
)

// The tools of the vMCP are grouped by backend: the prefix before the first underscore.
func TestToolChecksGroupByBackend(t *testing.T) {
	got := toolChecks([]mcpclient.Tool{{Name: "echo_echo"}, {Name: "echo_ping"}, {Name: "git_log"}})

	if len(got) != 2 || got[0].Name != "MCP echo" || got[0].Detail != "2 outil(s)" || got[1].Name != "MCP git" {
		t.Fatalf("tool checks = %v", got)
	}
}

// A registry that answers 200 on /v2/ is up; any other status is a failure, never a skip.
func TestRegistryVerdict(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer ok.Close()

	if c := registry(t.Context(), ok.URL); c.Verdict != rpc.Verdict_VERDICT_OK {
		t.Fatalf("registry up: %+v", c)
	}

	ko := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer ko.Close()

	if c := registry(t.Context(), ko.URL); c.Verdict != rpc.Verdict_VERDICT_KO {
		t.Fatalf("registry answering 403: %+v", c)
	}
}

// The connected line of `claude mcp list` is the one of the vMCP server, not of another.
func TestConnectedMatchesOnlyTheServer(t *testing.T) {
	if !connected.MatchString("boiste: http://vmcp:4483/mcp (HTTP) - ✓ Connected\n") {
		t.Fatal("the vMCP line is not matched")
	}

	if connected.MatchString("other: http://x (HTTP) - ✓ Connected\n") {
		t.Fatal("another server is matched")
	}
}
