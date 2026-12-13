// Command boiste-mcp is the built-in MCP server of the vMCP's default backend. See internal/mcpbuiltin.
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/axnic/la-boiste/internal/mcpbuiltin"
)

func main() {
	addr := flag.String("addr", ":4486", "address to listen on, on the compose network only")
	flag.Parse()

	log.Fatal(http.ListenAndServe(*addr, mcpbuiltin.Handler()))
}
