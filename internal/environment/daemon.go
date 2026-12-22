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
func RunDaemon(d state.Dir, run config.Runner) error {
	spec, _, err := config.ReadFrozen(d.Path(state.Frozen))
	if err != nil {
		return err
	}

	return daemon.Run(d, spec, run, services(d, spec, run))
}

// services lists the services of the daemon. Each one comes only when the
// configuration needs it.
func services(d state.Dir, spec *config.Spec, run config.Runner) []daemon.Service {
	var svcs []daemon.Service
	// On the Host: the registry proxy, the SSH agent filter, and the
	// provisioning of the sandbox (engine, git, volumes).
	var proxy *sandbox.RegistryProxy

	if m := spec.Sandbox.Image.Mise; len(spec.Toolset.Registries) > 0 || m != nil && m.ContainerEngine != nil {
		reg := registry.New(d, spec, run)
		svcs = append(svcs, reg)
		proxy = &sandbox.RegistryProxy{CAPEM: reg.CAPEM, URL: func() string { return reg.ProxyURL().Reveal() }}
	}

	signingKey := ""

	if agent := sshagent.NewService(d, spec, run); agent != nil { // nil without a signing key
		svcs = append(svcs, agent)
		signingKey = agent.Key()
	}

	svcs = append(svcs, sandbox.NewProvisioner(spec, proxy, signingKey))
	if mcp.Needed(spec) { // the MCP aggregator and one MicroVM for each server
		svcs = append(svcs, mcp.NewService(d, spec, run))
	}

	return svcs
}
