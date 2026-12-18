// Command channel runs the host-channel experimentations: one host↔VM channel
// over vsock (microsandbox routes) carries the registry proxy, the MCP servers
// and a filtered SSH agent. The agent VM has no route to the host. A keeper
// and a daemon (cmd/lbhost) keep the VM and its services alive together.
package main

import experiment "la-boiste/experimentations/sdk"

func main() { experiment.Main(experiment.Config{Name: "04-host-channel-channel"}) }
