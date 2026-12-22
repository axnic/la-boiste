// Command fakeserver is a small MCP server for the VM tests of internal/toolset/mcp. It
// runs in a MicroVM (linux, the architecture of the Host): `fakeserver stdio` or `fakeserver http ADDR`.
// Its tool "fetch" does a GET with the header "Authorization: Bearer
// $FAKE_TOKEN" and shows what the process holds in FAKE_TOKEN. `fakeserver
// probe URL` does the same once, for the sandbox.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func fetch(url string) string {
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	req.Header.Set("Authorization", "Bearer "+os.Getenv("FAKE_TOKEN"))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "error: " + err.Error()
	}

	defer func() { _ = resp.Body.Close() }()

	b, _ := io.ReadAll(io.LimitReader(resp.Body, 300))

	return fmt.Sprintf("status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(b)))
}

func server() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "fakeserver", Version: "0"}, nil)
	obj := map[string]any{"type": "object"}
	text := func(t string) *mcp.CallToolResult {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: t}}}
	}

	s.AddTool(&mcp.Tool{Name: "fetch", InputSchema: map[string]any{"type": "object", "properties": map[string]any{"url": map[string]any{"type": "string"}}}},
		func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var a struct{ URL string }
			if err := json.Unmarshal(req.Params.Arguments, &a); err != nil {
				return nil, err
			}

			return text(fetch(a.URL)), nil
		})
	s.AddTool(&mcp.Tool{Name: "token", InputSchema: obj}, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return text("FAKE_TOKEN=" + os.Getenv("FAKE_TOKEN")), nil
	})

	return s
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: fakeserver stdio | http ADDR | probe URL")
		os.Exit(2)
	}

	switch os.Args[1] {
	case "stdio":
		if err := server().Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "http":
		h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server() }, nil)
		fmt.Fprintln(os.Stderr, http.ListenAndServe(os.Args[2], h))
		os.Exit(1)
	case "probe":
		fmt.Println(fetch(os.Args[2]))
	}
}
