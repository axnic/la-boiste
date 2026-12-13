package stack

import "github.com/axnic/la-boiste/internal/topology"

// Runner runs one external command and fails on a non-zero exit. name is the absolute path of the binary.
type Runner func(name string, args ...string) error

// Config is everything up and down touch. Each external step is a field: the CLI wires the real one, the
// tests a fake, as wake.Config does.
type Config struct {
	Root    string  // repo root: images/agent-sandbox/fs, compose.yaml
	State   string  // state root, absolute: vmcp.yaml, supervisor.pid, share/
	Compose Compose // absolute docker path and compose.yaml
	VMCP    bool    // the compose project has a vmcp service
	Run     Runner  // compose commands; the real one enforces a timeout
}

// upServices are the services `up` starts: the agent-sandbox, the registry it reads through (registry:5000: no depends_on
// links it), and the vMCP with its built-in backend when the project has them. compose adds guard, buildkit, docker and
// docker-guard. which the agent-sandbox depends on.
func (c Config) upServices() []string {
	services := []string{AgentSandbox, "registry"}
	if c.VMCP {
		services = append(services, topology.BuiltinService, "vmcp")
	}

	return services
}

// downServices are every service `down` stops, in that order: the agent-sandbox and the vMCP first (the vMCP whenever the
// project has one, since it may still run after its last backend went), then guard, which owns the namespace of the
// agent-sandbox, then registry and buildkit. The volumes stay.
func (c Config) downServices() []string {
	services := []string{AgentSandbox}
	if c.VMCP {
		services = append(services, "vmcp", topology.BuiltinService)
	}

	return append(services, "guard", "registry", "buildkit", "docker", "docker-guard")
}
