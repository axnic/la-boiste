// Command proxy runs the registry-proxy experimentations: a small HTTPS
// forward proxy (internal/proxy) started inside the program, one per VM, and
// microsandbox VMs whose docker daemon pulls and pushes through it.
package main

import experiment "la-boiste/experimentations/sdk"

func main() { experiment.Main(experiment.Config{Name: "03-registry-proxy-proxy"}) }
