// Command e2e runs experiment 09: the six steps of the PRD validation plan,
// end to end, from one CUE template. One sandbox for the whole series: a
// managed image with docker, declared volumes, the vsock channel of the host
// (registry proxy, filtered SSH agent, MCP, Git forge), the real ssh client
// and the real Orca server and CLI.
package main

import experiment "la-boiste/experimentations/sdk"

func main() { experiment.Main(experiment.Config{Name: "09-end-to-end-e2e"}) }
