// Command mcpsecrets runs the MCP secrets experimentations: an MCP server in
// its own micro-VM uses a host token through the placeholder substitution of
// microsandbox, reaches only its declared hosts, and reads file credentials
// from read-only mounts. One CUE template describes the VM.
package main

import experiment "la-boiste/experimentations/sdk"

func main() { experiment.Main(experiment.Config{Name: "05-mcp-secrets-mcpsecrets"}) }
