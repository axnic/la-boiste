// Command mcp-fake is a test MCP server for the end-to-end suite (tests/e2e). It speaks streamable HTTP on POST /mcp
// with JSON answers, and answers initialize, ping, tools/list and tools/call (one tool, echo). With -fail, every
// request gets a 500: a backend that is down.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
)

// supported are the protocol versions, newest first. The server answers with the one the client asks for, when it
// knows it, and with the newest otherwise.
var supported = []string{"2025-06-18", "2025-03-26"}

var echoTool = map[string]any{
	"name":        "echo",
	"description": "Returns the message it gets, unchanged.",
	"inputSchema": map[string]any{
		"type":       "object",
		"properties": map[string]any{"message": map[string]any{"type": "string"}},
		"required":   []string{"message"},
	},
}

type rpcRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func main() {
	name := flag.String("name", "echo", "server name, in serverInfo")
	addr := flag.String("addr", ":8080", "listen address")
	fail := flag.Bool("fail", false, "answer 500 to every request (a backend that is down)")

	flag.Parse()

	http.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if *fail {
			http.Error(w, "mcp-fake: simulated failure (-fail)", http.StatusInternalServerError)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "mcp-fake: POST seulement", http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		var req rpcRequest
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if req.ID == nil { // a notification has no answer
			w.WriteHeader(http.StatusAccepted)
			return
		}

		res := rpcResponse{JSONRPC: "2.0", ID: req.ID}
		switch req.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", "mcp-fake-session")

			res.Result = initResult(req.Params, *name)
		case "ping":
			res.Result = map[string]any{}
		case "tools/list":
			res.Result = map[string]any{"tools": []any{echoTool}}
		case "tools/call":
			res.Result = callTool(req.Params)
		default:
			res.Error = &rpcError{Code: -32601, Message: "method not found: " + req.Method}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(res)
	})
	log.Printf("mcp-fake %s listening on %s", *name, *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

func initResult(params json.RawMessage, name string) map[string]any {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}

	_ = json.Unmarshal(params, &p)

	version := supported[0]
	for _, v := range supported {
		if v == p.ProtocolVersion {
			version = v
		}
	}

	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      map[string]any{"name": name, "version": "0.0.0-e2e"},
	}
}

func callTool(params json.RawMessage) map[string]any {
	var p struct {
		Name      string `json:"name"`
		Arguments struct {
			Message string `json:"message"`
		} `json:"arguments"`
	}

	_ = json.Unmarshal(params, &p)
	if p.Name != "echo" {
		return map[string]any{"isError": true, "content": []any{text("outil inconnu : " + p.Name)}}
	}

	return map[string]any{"isError": false, "content": []any{text(p.Arguments.Message)}}
}

func text(s string) map[string]any { return map[string]any{"type": "text", "text": s} }
