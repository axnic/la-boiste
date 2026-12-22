// Package sandbox is the MicroVM of an environment, and the pieces that the
// MCP servers share with it.
//
// It creates or takes back the MicroVM from the configuration (Ensure), stops
// and removes it (Stop, Remove, Status), and gives the services of the daemon a
// Guest: run commands, write files, install the guest program lbguest, and
// keep a relay of a vsock Route alive. Provisioner makes the MicroVM usable for
// the agent: container engine, git identity, owner of the volumes.
//
// It does not keep the MicroVM alive and handles no signal: that is
// internal/runtime/daemon, which imports this package. The services
// (internal/toolset/..., internal/runtime/sshagent) import it for Guest and
// Route, never the daemon. All calls to microsandbox go through
// internal/runtime/msb.
package sandbox
