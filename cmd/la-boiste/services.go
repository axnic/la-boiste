package main

import (
	"la-boiste/internal/config"
	"la-boiste/internal/runtime/daemon"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/sshagent"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/toolset/mcp"
	"la-boiste/internal/toolset/registry"
)

// services lists the services of the environment, each behind the condition that makes it needed.
func services(d state.Dir, spec *config.Spec, run config.Runner) []daemon.Service {
	var svcs []daemon.Service
	// host: registry proxy, SSH agent filter, provisioning (engine, git, volumes)
	var proxy *sandbox.RegistryProxy
	if m := spec.Sandbox.Image.Mise; len(spec.Toolset.Registries) > 0 || m != nil && m.ContainerEngine != nil {
		reg := registry.New(d, spec, run)
		svcs = append(svcs, reg)
		proxy = &sandbox.RegistryProxy{CAPEM: reg.CAPEM, URL: func() string { return reg.ProxyURL().Reveal() }}
	}
	key := ""
	if ag := sshagent.NewService(d, spec, run); ag != nil { // nil without a signing key
		svcs = append(svcs, ag)
		key = ag.Key()
	}
	svcs = append(svcs, sandbox.NewProvisioner(spec, proxy, key))
	if mcp.Needed(spec) { // mcp: aggregator + one MicroVM for each server
		svcs = append(svcs, mcp.NewService(d, spec, run))
	}
	return svcs
}
