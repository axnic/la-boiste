package main

import (
	"la-boiste/internal/config"
	"la-boiste/internal/daemon"
	"la-boiste/internal/mcp"
	"la-boiste/internal/provision"
	"la-boiste/internal/registry"
	"la-boiste/internal/sshagent"
	"la-boiste/internal/state"
)

// services lists the services of the environment. Each worker adds its own
// line here, behind the condition that makes it needed:
//
//	if len(spec.Toolset.Registries) > 0 { svcs = append(svcs, registry.New(d, spec)) }
func services(d state.Dir, spec *config.Spec) []daemon.Service {
	var svcs []daemon.Service
	// host: registry proxy, SSH agent filter, provisioning (engine, git, volumes)
	var reg *registry.Service
	if m := spec.Sandbox.Image.Mise; len(spec.Toolset.Registries) > 0 || m != nil && m.ContainerEngine != nil {
		reg = registry.New(d, spec)
		svcs = append(svcs, reg)
	}
	ag := sshagent.NewService(d, spec) // nil without a signing key
	if ag != nil {
		svcs = append(svcs, ag)
	}
	svcs = append(svcs, provision.New(d, spec, reg, ag))
	if mcp.Needed(spec) { // mcp: aggregator + one MicroVM for each server
		svcs = append(svcs, mcp.NewService(d, spec))
	}
	return svcs
}
