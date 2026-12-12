// Package mcpbuiltin is the built-in MCP server: the backend the vMCP always links, so that it has a session to serve
// when the user has linked no server of their own. It speaks MCP over streamable HTTP and exposes no tool.
package mcpbuiltin

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
)

// ProtocolVersions are the MCP versions the server answers, the newest first.
var ProtocolVersions = []string{"2025-06-18", "2025-03-26"}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Handler serves /mcp. A request is answered with its JSON-RPC result, a notification with 202, and GET with 405: the
// server does not push messages.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", serve)

	return mux
}

func serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)

		return
	}

	var req request
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, response{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse error"}})

		return
	}

	// A notification has no id and gets no response body.
	if req.ID == nil {
		w.WriteHeader(http.StatusAccepted)

		return
	}

	res := response{JSONRPC: "2.0", ID: req.ID}

	switch req.Method {
	case "initialize":
		res.Result = initializeResult(req.Params)
		w.Header().Set("Mcp-Session-Id", newSessionID())
	case "ping":
		res.Result = map[string]any{}
	case "tools/list":
		res.Result = map[string]any{"tools": []any{}}
	case "resources/list":
		res.Result = map[string]any{"resources": []any{}}
	case "prompts/list":
		res.Result = map[string]any{"prompts": []any{}}
	default:
		res.Error = &rpcError{Code: -32601, Message: "method not found: " + req.Method}
	}

	writeJSON(w, http.StatusOK, res)
}

// initializeResult answers with the client's protocol version when the server speaks it, else its newest one.
func initializeResult(params json.RawMessage) map[string]any {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(params, &p)

	version := ProtocolVersions[0]
	for _, v := range ProtocolVersions {
		if v == p.ProtocolVersion {
			version = v
		}
	}

	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      map[string]any{"name": "boiste", "version": "builtin"},
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func newSessionID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)

	return hex.EncodeToString(b)
}
