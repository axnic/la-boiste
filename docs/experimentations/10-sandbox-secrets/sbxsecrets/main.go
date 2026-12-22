// Command sbxsecrets runs the sandbox secrets experimentations: what a coding
// agent in the sandbox can see and send when a secret is a microsandbox
// placeholder. The agent is simulated by commands in the VM, as root, and by
// an SSH session of msb.
package main

import experiment "la-boiste/experimentations/sdk"

func main() { experiment.Main(experiment.Config{Name: "10-sandbox-secrets-sbxsecrets"}) }
