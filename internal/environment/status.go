package environment

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"la-boiste/internal/runtime/state"
)

// staleSandbox tells that the sandbox runs an older configuration.
const staleSandbox = "sandbox is stale: la-boiste start recreates it"

// Items of a StaleItem that the presentation tests.
const (
	StaleConfiguration = "configuration"
	StaleSandbox       = "sandbox"
	StaleVolume        = "volume " // the prefix of a volume with another kind or size: "volume <msb name>"
)

// StaleItem is a thing that the next start changes, or, for a volume, that
// start refuses until the user removes the volume.
type StaleItem struct {
	Item   string `json:"item"`   // StaleConfiguration, StaleSandbox, "image <name>" or "volume <name>"
	Reason string `json:"reason"` // plain text
}

// Status is the state of one environment. Its JSON form is the output of
// "la-boiste status --format json".
type Status struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	Daemon struct {
		Running bool `json:"running"`
		PID     int  `json:"pid"`
	} `json:"daemon"`
	Ready   bool                  `json:"ready"`
	Images  map[string]ImageState `json:"images"`
	Sandbox string                `json:"sandbox"` // the status of the MicroVM, see sandbox.Status
	Stale   []StaleItem           `json:"stale"`   // never nil: an empty list is "[]"

	Uptime time.Duration     `json:"-"` // how long the sandbox has run, or UptimeUnknown
	Built  map[string]string `json:"-"` // the input hash of each built image
}

// IsUp reports a daemon that runs and is ready.
func (s Status) IsUp() bool { return s.Daemon.Running && s.Ready }

// Status reads the state of the environment: the daemon, the sandbox, the
// images, and what the next start changes. It changes nothing.
func (e *Environment) Status(ctx context.Context) Status {
	s := Status{Name: e.Spec.Name, File: e.File, Stale: []StaleItem{}}
	s.Daemon.Running, s.Daemon.PID = e.Dir.Alive()
	s.Ready = e.Dir.Exists(state.Ready)

	s.Sandbox = sandboxStatus(ctx, e.Spec.Name)
	if s.IsUp() {
		s.Uptime = uptime(ctx, e.Spec.Name)
	}

	if e.configChanged(false) {
		s.Stale = append(s.Stale, StaleItem{Item: StaleConfiguration, Reason: "the file changed since start: run la-boiste start"})
	}

	if e.sandboxStale(s.Sandbox) {
		s.Stale = append(s.Stale, StaleItem{Item: StaleSandbox, Reason: staleSandbox})
	}

	s.Images, s.Built = map[string]ImageState{}, map[string]string{}
	for _, t := range e.targets() {
		s.Images[t.name], _ = e.imageState(t) // a state that cannot be known shows as ""
		s.Built[t.name] = images.built(e.Dir, t.name)
	}

	for _, name := range slices.Sorted(maps.Keys(e.staleImages())) {
		s.Stale = append(s.Stale, StaleItem{Item: "image " + name, Reason: "its inputs changed: la-boiste start rebuilds it"})
	}

	for _, v := range e.volumeMismatches(ctx) {
		s.Stale = append(s.Stale, StaleItem{
			Item:   StaleVolume + v.Name,
			Reason: fmt.Sprintf("%s on the Host, the file declares %s: save its data, then la-boiste volume rm %s", v.Have, v.Want, v.Name),
		})
	}

	return s
}

// sandboxStale reports a sandbox created with another configuration: msb
// applies the network, the resources, the mounts and the environment variables
// only at creation. status is the one of sandbox.Status.
func (e *Environment) sandboxStale(status string) bool {
	hash, err := e.Dir.Read(state.SandboxHash)

	return err == nil && status != sandboxAbsent && hash != e.Spec.SandboxHash()
}

// Summary is one environment in List. Its JSON form is the output of
// "la-boiste list --format json".
type Summary struct {
	Name    string `json:"name"`
	File    string `json:"file"`
	Status  string `json:"status"` // "running", "stopped", "starting" or "never-started"
	Running bool   `json:"running"`
	Ready   bool   `json:"ready"`
	Sandbox string `json:"sandbox"`
	Changes int    `json:"changes"` // to apply at the next start; -1 when the file cannot be loaded

	Uptime time.Duration `json:"-"` // how long the sandbox of a running environment has run, or UptimeUnknown
}

// List gives a summary of each environment of the Host, by name. It is never
// nil.
func List(ctx context.Context) []Summary {
	summaries := []Summary{}

	for _, name := range Names() {
		dir, _ := state.Open(name) // Names opened the same base without error
		s := Summary{Name: name, Changes: -1}
		s.File, _ = dir.Read(fileRecord) // no record: never started
		s.Running, _ = dir.Alive()
		s.Ready = dir.Exists(state.Ready)

		s.Sandbox = sandboxStatus(ctx, name)
		switch {
		case s.Running && s.Ready:
			s.Status = "running"
			s.Uptime = uptime(ctx, name)
		case s.Running:
			s.Status = "starting"
		case dir.Exists(state.Frozen):
			s.Status = "stopped"
		default:
			s.Status = "never-started"
		}

		if env, err := ByName(name); err == nil {
			s.Changes = len(env.Status(ctx).Stale)
		}

		summaries = append(summaries, s)
	}

	return summaries
}
