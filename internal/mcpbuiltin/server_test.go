package mcpbuiltin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func post(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body)))

	return rec
}

// initialize answers with the client's protocol version and a session id, which the vMCP needs for the next requests.
func TestInitializeGivesSession(t *testing.T) {
	rec := post(t, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}

	if rec.Header().Get("Mcp-Session-Id") == "" {
		t.Error("no Mcp-Session-Id")
	}

	var res struct {
		Result struct {
			ProtocolVersion string `json:"protocolVersion"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}

	if res.Result.ProtocolVersion != "2025-03-26" {
		t.Errorf("protocolVersion %q, want the client's", res.Result.ProtocolVersion)
	}
}

// The list methods answer empty, so the vMCP has no tool to aggregate from this backend.
func TestListsAreEmpty(t *testing.T) {
	for method, key := range map[string]string{"tools/list": "tools", "resources/list": "resources", "prompts/list": "prompts"} {
		rec := post(t, `{"jsonrpc":"2.0","id":2,"method":"`+method+`"}`)

		var res struct {
			Result map[string]any `json:"result"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatal(err)
		}

		if list, ok := res.Result[key].([]any); !ok || len(list) != 0 {
			t.Errorf("%s: %v, want an empty %s", method, res, key)
		}
	}
}

// A notification has no id: it gets 202 and no body.
func TestNotificationIsAccepted(t *testing.T) {
	rec := post(t, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if rec.Code != http.StatusAccepted || rec.Body.Len() != 0 {
		t.Errorf("status %d, body %q; want 202 and no body", rec.Code, rec.Body.String())
	}
}

func TestUnknownMethodIsAnError(t *testing.T) {
	rec := post(t, `{"jsonrpc":"2.0","id":3,"method":"nope"}`)
	if !strings.Contains(rec.Body.String(), `"code":-32601`) {
		t.Errorf("body %q, want method not found", rec.Body.String())
	}
}

func TestGetIsRefused(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mcp", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET status %d, want 405", rec.Code)
	}
}
