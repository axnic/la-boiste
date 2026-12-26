package environment

import (
	"la-boiste/internal/config"
	"la-boiste/internal/runtime/daemon"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/sshagent"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/toolset/mcp"
	"la-boiste/internal/toolset/registry"
)

// RunDaemon is the daemon of the environment of the state directory d. It
// reads the frozen copy of the last start only, never the configuration file:
// the file can change while the daemon runs. run runs the approved commands.
func RunDaemon(d state.Dir, run config.Runner, approved mcp.Approved) error {
	spec, _, err := config.ReadFrozen(d.Path(state.Frozen))
	if err != nil {
		return err
	}

	svcs, setup := services(d, spec, run, approved)

	return daemon.Run(d, spec, run, svcs, setup.Provision)
}

// services lists the services of the daemon, each one only when the
// configuration needs it, and the setup of the sandbox (engine, git, volumes)
// that always follows them.
func services(d state.Dir, spec *config.Spec, run config.Runner, approved mcp.Approved) ([]daemon.Service, *sandbox.Provisioner) {
	var svcs []daemon.Service
	// On the Host: the registry proxy and the SSH agent filter.
	var proxy *sandbox.RegistryProxy

	if needsRegistry(spec) {
		reg := registry.New(d, spec, run)
		svcs = append(svcs, reg)
		proxy = &sandbox.RegistryProxy{CAPEM: reg.CAPEM, URL: func() string { return reg.ProxyURL().Reveal() }}
	}

	if agent := sshagent.NewService(d, spec, run); agent != nil { // nil without an SSH agent key
		svcs = append(svcs, agent)
	}

	if mcp.Needed(spec) { // the MCP servers, on the Host or in their MicroVMs
		svcs = append(svcs, mcp.NewService(d, spec, run, approved))
	}

	knownHosts, _ := d.Read(state.KnownHosts) // written by start; absent: none

	return svcs, sandbox.NewProvisioner(spec, proxy, run, knownHosts)
}

// needsRegistry reports an environment with registries or a container engine:
// its daemon runs the registry proxy.
func needsRegistry(spec *config.Spec) bool {
	return len(spec.Toolset.Registries) > 0 || spec.Sandbox.ContainerEngine != ""
}

// serviceNames lists the services that the daemon of spec runs, as services
// does, without reading a value: status shows them when no daemon answers.
func serviceNames(spec *config.Spec) []string {
	var names []string
	if needsRegistry(spec) {
		names = append(names, "registry")
	}

	if spec.Sandbox.SSHAgent != nil {
		names = append(names, "ssh-agent")
	}

	if mcp.Needed(spec) {
		names = append(names, "mcp")
	}

	return names
}
