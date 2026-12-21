//go:build linux

// Command probe runs in the VM. It sends one HTTP(S) request and prints one
// JSON line: status, body, or error.
//
//	probe [-H "Name: value"]... [-basic user:pass] [-host Host] URL
//
// The shell of the VM expands $VARS before probe starts: the secret is the
// placeholder that the VM holds.
package main

import (
	"encoding/base64"
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type hdrs []string

func (h *hdrs) String() string     { return strings.Join(*h, ",") }
func (h *hdrs) Set(v string) error { *h = append(*h, v); return nil }

func main() {
	var hs hdrs
	flag.Var(&hs, "H", "header, Name: value")
	basic := flag.String("basic", "", "user:pass, sent as Authorization: Basic base64")
	host := flag.String("host", "", "Host header")
	flag.Parse()
	req, err := http.NewRequest(http.MethodGet, flag.Arg(0), nil)
	if err != nil {
		out(map[string]any{"error": err.Error()})
	}
	for _, h := range hs {
		k, v, _ := strings.Cut(h, ":")
		req.Header.Set(strings.TrimSpace(k), strings.TrimSpace(v))
	}
	if *basic != "" {
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(*basic)))
	}
	if *host != "" {
		req.Host = *host
	}
	c := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Do(req)
	if err != nil {
		out(map[string]any{"error": err.Error()})
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	out(map[string]any{"status": resp.StatusCode, "body": string(b)})
}

func out(m map[string]any) {
	json.NewEncoder(os.Stdout).Encode(m) //nolint:errcheck // stdout
	if _, bad := m["error"]; bad {
		os.Exit(1)
	}
}
