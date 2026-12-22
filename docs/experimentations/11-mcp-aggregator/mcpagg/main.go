// Command mcpagg runs the MCP aggregator experimentations: one Go aggregator
// serves a stdio server and an HTTP server, each in its own micro-VM, on one
// URL.
package main

import experiment "la-boiste/experimentations/sdk"

func main() { experiment.Main(experiment.Config{Name: "11-mcp-aggregator-mcpagg"}) }
