// Package mcpclient is a minimal MCP client over streamable HTTP: JSON-RPC POSTs whose answer is
// plain JSON or an SSE stream. It does what la-boiste needs: probe, open a session, list tools, call one.
package mcpclient

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	protocolVersion = "2025-06-18"
	probeTimeout    = 5 * time.Second
)

var initParams = map[string]any{
	"protocolVersion": protocolVersion,
	"capabilities":    map[string]any{},
	"clientInfo":      map[string]any{"name": "la-boiste", "version": "0"},
}

// errSessionGone: the server answered 404 to a request carrying our session id.
var errSessionGone = errors.New("mcp: session gone")

// request is a JSON-RPC request, or a notification when ID is 0.
type request struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

// response is the JSON-RPC answer to one request.
type response struct {
	ID     int             `json:"id"`
	Method string          `json:"method"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Client is an open MCP session on one endpoint.
type Client struct {
	url     string
	session string
	nextID  int
}

// Probe returns an error unless url answers initialize with HTTP 200 within 5 s.
func Probe(url string) error {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()

	resp, err := send(ctx, url, "", request{JSONRPC: "2.0", ID: 1, Method: "initialize", Params: initParams})
	if err != nil {
		return err
	}

	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("mcp probe %s: HTTP %d", url, resp.StatusCode)
	}

	return nil
}

// Open starts a session on url: initialize, then notifications/initialized.
func Open(ctx context.Context, url string) (*Client, error) {
	c := &Client{url: url}
	if err := c.initialize(ctx); err != nil {
		return nil, err
	}

	return c, nil
}

// Tool is one entry of tools/list: its name, the read-only hint the server gives it (annotations.readOnlyHint), and
// whether its inputSchema names a required argument.
type Tool struct {
	Name        string
	ReadOnly    bool
	HasRequired bool
}

// ListTools returns the tools the server exposes, in the order it lists them.
func (c *Client) ListTools(ctx context.Context) ([]Tool, error) {
	res, err := c.do(ctx, "tools/list", nil)
	if err != nil {
		return nil, err
	}

	var list struct {
		Tools []struct {
			Name        string `json:"name"`
			Annotations struct {
				ReadOnlyHint bool `json:"readOnlyHint"`
			} `json:"annotations"`
			InputSchema struct {
				Required []string `json:"required"`
			} `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(res, &list); err != nil {
		return nil, err
	}

	tools := make([]Tool, 0, len(list.Tools))
	for _, t := range list.Tools {
		tools = append(tools, Tool{
			Name:        t.Name,
			ReadOnly:    t.Annotations.ReadOnlyHint,
			HasRequired: len(t.InputSchema.Required) > 0,
		})
	}

	return tools, nil
}

// Call runs tools/call and returns the result object. A JSON-RPC error or a tool error (isError) fails.
func (c *Client) Call(ctx context.Context, name string, args any) (json.RawMessage, error) {
	if args == nil {
		args = map[string]any{}
	}

	res, err := c.do(ctx, "tools/call", map[string]any{"name": name, "arguments": args})
	if err != nil {
		return nil, err
	}

	var r struct {
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(res, &r); err != nil {
		return nil, err
	}

	if r.IsError {
		return nil, fmt.Errorf("mcp: tool %s failed: %s", name, res)
	}

	return res, nil
}

func (c *Client) initialize(ctx context.Context) error {
	c.session = ""
	if _, err := c.rpc(ctx, "initialize", initParams); err != nil {
		return err
	}

	return c.notify(ctx, "notifications/initialized")
}

// do runs one request. If the server dropped our session (404), it opens a new one and retries once.
func (c *Client) do(ctx context.Context, method string, params any) (json.RawMessage, error) {
	res, err := c.rpc(ctx, method, params)
	if errors.Is(err, errSessionGone) {
		if err := c.initialize(ctx); err != nil {
			return nil, err
		}

		return c.rpc(ctx, method, params)
	}

	return res, err
}

// rpc sends one request and returns its result. A session id in the answer is kept for later calls.
func (c *Client) rpc(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.nextID++
	id := c.nextID

	resp, err := send(ctx, c.url, c.session, request{JSONRPC: "2.0", ID: id, Method: method, Params: params})
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound && c.session != "" {
		return nil, errSessionGone
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mcp %s: HTTP %d", method, resp.StatusCode)
	}

	if s := resp.Header.Get("Mcp-Session-Id"); s != "" {
		c.session = s
	}

	msg, err := readResponse(resp.Body, resp.Header.Get("Content-Type"), id)
	if err != nil {
		return nil, fmt.Errorf("mcp %s: %w", method, err)
	}

	if msg.Error != nil {
		return nil, fmt.Errorf("mcp %s: %s", method, msg.Error.Message)
	}

	if len(msg.Result) == 0 {
		return nil, fmt.Errorf("mcp %s: no result", method)
	}

	return msg.Result, nil
}

// notify sends a notification. The server answers 202 with no body.
func (c *Client) notify(ctx context.Context, method string) error {
	resp, err := send(ctx, c.url, c.session, request{JSONRPC: "2.0", Method: method})
	if err != nil {
		return err
	}

	_ = resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("mcp %s: HTTP %d", method, resp.StatusCode)
	}

	return nil
}

// send POSTs one JSON-RPC message. The caller closes the response body.
func send(ctx context.Context, url, session string, msg request) (*http.Response, error) {
	body, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")

	if session != "" {
		req.Header.Set("Mcp-Session-Id", session)
	}

	return http.DefaultClient.Do(req)
}

// readResponse returns the answer to request id, from a plain JSON body or an SSE stream.
func readResponse(body io.Reader, contentType string, id int) (*response, error) {
	if !strings.HasPrefix(contentType, "text/event-stream") {
		var msg response
		if err := json.NewDecoder(body).Decode(&msg); err != nil {
			return nil, err
		}

		return &msg, nil
	}
	// An event is its data lines, joined with a newline, up to the blank line that ends it.
	sc := bufio.NewScanner(body)
	sc.Buffer(make([]byte, 0, 64<<10), 16<<20)

	var data []string

	answer := func() *response {
		var msg response
		if json.Unmarshal([]byte(strings.Join(data, "\n")), &msg) == nil && msg.Method == "" && msg.ID == id {
			return &msg
		}

		return nil
	}

	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			if msg := answer(); msg != nil {
				return msg, nil
			}

			data = data[:0]

			continue
		}

		if rest, ok := strings.CutPrefix(line, "data:"); ok {
			data = append(data, strings.TrimPrefix(rest, " "))
		}
	}

	if err := sc.Err(); err != nil {
		return nil, err
	}

	if msg := answer(); msg != nil {
		return msg, nil
	}

	return nil, fmt.Errorf("no answer to request %d in the stream", id)
}
