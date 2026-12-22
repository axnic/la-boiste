//go:build linux

// Command mcptest is the MCP server of the tests. It runs in the MCP VM and
// serves MCP (JSON-RPC 2.0) over streamable HTTP, with JSON answers only.
// Its tools show what the VM sees and send requests out of the VM.
//
//	mcptest LISTEN_ADDR SECRET_ENV_VAR
package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"syscall"
	"time"
)

var secretVar string

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: mcptest LISTEN_ADDR SECRET_ENV_VAR")
	}
	secretVar = os.Args[2]
	http.HandleFunc("/mcp", serve)
	srv := &http.Server{Addr: os.Args[1], ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

type rpcReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcErr struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var q rpcReq
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&q); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if q.ID == nil { // notification
		w.WriteHeader(http.StatusAccepted)
		return
	}
	res, rerr := dispatch(r.Context(), q)
	out := map[string]any{"jsonrpc": "2.0", "id": q.ID}
	if rerr != nil {
		out["error"] = rerr
	} else {
		out["result"] = res
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Mcp-Session-Id", "lb-ms")
	json.NewEncoder(w).Encode(out) //nolint:errcheck // client gone
}

func dispatch(ctx context.Context, q rpcReq) (any, *rpcErr) {
	switch q.Method {
	case "initialize":
		return map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "mcptest", "version": "0.1.0"},
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": tools}, nil
	case "tools/call":
		var p struct {
			Name string            `json:"name"`
			Args map[string]string `json:"arguments"`
		}
		if err := json.Unmarshal(q.Params, &p); err != nil {
			return nil, &rpcErr{-32602, err.Error()}
		}
		f, ok := handlers[p.Name]
		if !ok {
			return nil, &rpcErr{-32602, "unknown tool " + p.Name}
		}
		out := f(ctx, p.Args)
		b, _ := json.Marshal(out)
		return map[string]any{"content": []any{map[string]any{"type": "text", "text": string(b)}}}, nil
	}
	return nil, &rpcErr{-32601, "method not found: " + q.Method}
}

func schema(props ...string) map[string]any {
	p := map[string]any{}
	for _, k := range props {
		p[k] = map[string]any{"type": "string"}
	}
	return map[string]any{"type": "object", "properties": p}
}

var tools = []map[string]any{
	{"name": "env", "description": "Value of the secret env var, as the VM sees it.", "inputSchema": schema()},
	{"name": "call", "description": "Send the secret env var to url, in where=header|query|body; follow=yes|no.", "inputSchema": schema("url", "where", "follow", "header", "host")},
	{"name": "fetch", "description": "GET url with no secret; status or error class.", "inputSchema": schema("url")},
	{"name": "readfile", "description": "mode=read: content of path; mode=write: try to write path.", "inputSchema": schema("path", "mode")},
}

var handlers = map[string]func(context.Context, map[string]string) map[string]any{
	"env": func(context.Context, map[string]string) map[string]any {
		v, ok := os.LookupEnv(secretVar)
		return map[string]any{"var": secretVar, "set": ok, "value": v}
	},
	"call":     call,
	"fetch":    fetch,
	"readfile": readfile,
}

func client(follow bool) *http.Client {
	c := &http.Client{Timeout: 15 * time.Second}
	if !follow {
		c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	return c
}

func call(ctx context.Context, a map[string]string) map[string]any {
	tok := os.Getenv(secretVar)
	u, err := url.Parse(a["url"])
	if err != nil {
		return map[string]any{"error": "bad url"}
	}
	method, body := http.MethodGet, io.Reader(nil)
	switch a["where"] {
	case "query": // raw: "$" of the placeholder is not escaped
		if u.RawQuery != "" {
			u.RawQuery += "&"
		}
		u.RawQuery += "token=" + tok
	case "query-encoded":
		q := u.Query()
		q.Set("token", tok)
		u.RawQuery = q.Encode()
	case "body":
		method, body = http.MethodPost, strings.NewReader("token="+tok)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	if a["where"] == "" || a["where"] == "header" {
		if h := a["header"]; h != "" {
			req.Header.Set(h, tok)
		} else {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	// host overrides the Host header: the URL gives the real destination.
	if h := a["host"]; h != "" {
		req.Host = h
	}
	// follow=yes is a naive client: it sends the same headers again to the
	// redirect target, whatever its host (the Go client would drop them).
	resp, err := client(false).Do(req)
	if err != nil {
		return map[string]any{"error": classify(err), "detail": err.Error()}
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	out := map[string]any{"status": resp.StatusCode, "body": string(b), "location": resp.Header.Get("Location")}
	if loc := resp.Header.Get("Location"); a["follow"] == "yes" && loc != "" && resp.StatusCode/100 == 3 {
		req2, err := http.NewRequestWithContext(ctx, http.MethodGet, loc, nil)
		if err != nil {
			return out
		}
		req2.Header = req.Header.Clone()
		resp2, err := client(false).Do(req2)
		if err != nil {
			out["second"] = map[string]any{"error": classify(err), "detail": err.Error()}
			return out
		}
		defer resp2.Body.Close()
		b2, _ := io.ReadAll(io.LimitReader(resp2.Body, 64<<10))
		out["second"] = map[string]any{"status": resp2.StatusCode, "body": string(b2)}
	}
	return out
}

func fetch(ctx context.Context, a map[string]string) map[string]any {
	c := client(false)
	c.Timeout = 6 * time.Second
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a["url"], nil)
	if err != nil {
		return map[string]any{"error": "other", "detail": err.Error()}
	}
	resp, err := c.Do(req)
	if err != nil {
		return map[string]any{"error": classify(err), "detail": err.Error()}
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	return map[string]any{"status": resp.StatusCode, "body": string(b)}
}

// classify gives the class of a network error: refused, timeout, dns, tls,
// reset or other.
func classify(err error) string {
	var dns *net.DNSError
	var cert *tls.CertificateVerificationError
	var ne net.Error
	switch {
	case errors.As(err, &dns):
		return "dns"
	case errors.As(err, &cert), strings.Contains(err.Error(), "tls:"), strings.Contains(err.Error(), "x509:"):
		return "tls"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "refused"
	case errors.Is(err, syscall.ECONNRESET), errors.Is(err, io.EOF):
		return "reset"
	case errors.As(err, &ne) && ne.Timeout():
		return "timeout"
	}
	return "other"
}

func readfile(_ context.Context, a map[string]string) map[string]any {
	p := a["path"]
	if a["mode"] == "write" {
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_APPEND, 0)
		if err != nil {
			return map[string]any{"written": false, "error": err.Error()}
		}
		defer f.Close()
		if _, err := f.WriteString("x"); err != nil {
			return map[string]any{"written": false, "error": err.Error()}
		}
		return map[string]any{"written": true}
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	st, _ := os.Stat(p)
	out := map[string]any{"content": string(b)}
	if s, ok := st.Sys().(*syscall.Stat_t); ok {
		out["mode"] = fmt.Sprintf("%04o", st.Mode().Perm())
		out["uid"], out["gid"] = s.Uid, s.Gid
	}
	return out
}
