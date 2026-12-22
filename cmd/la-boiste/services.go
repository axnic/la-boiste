package main

import (
	"la-boiste/internal/config"
	"la-boiste/internal/daemon"
	"la-boiste/internal/provision"
	"la-boiste/internal/runtime/sshagent"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/toolset/mcp"
	"la-boiste/internal/toolset/registry"
)

// services lists the services of the environment, each behind the condition that makes it needed.
func services(d state.Dir, spec *config.Spec, run config.Runner) []daemon.Service {
	var svcs []daemon.Service
	// host: registry proxy, SSH agent filter, provisioning (engine, git, volumes)
	var reg *registry.Service
	if m := spec.Sandbox.Image.Mise; len(spec.Toolset.Registries) > 0 || m != nil && m.ContainerEngine != nil {
		reg = registry.New(d, spec, run)
		svcs = append(svcs, reg)
	}
	ag := sshagent.NewService(d, spec, run) // nil without a signing key
	if ag != nil {
		svcs = append(svcs, ag)
	}
	svcs = append(svcs, provision.New(spec, reg, ag))
	if mcp.Needed(spec) { // mcp: aggregator + one MicroVM for each server
		svcs = append(svcs, mcp.NewService(d, spec, run))
	}
	return svcs
}
