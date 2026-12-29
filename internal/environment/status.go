package environment

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/daemon"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/toolset/mcp"
)

// staleSandbox tells that the sandbox runs an older configuration.
const staleSandbox = "sandbox is stale: la-boiste start recreates it"

// Items of a StaleItem that the presentation tests.
const (
	StaleConfiguration = "configuration"
	StaleSandbox       = "sandbox"
	StaleVolume        = "volume " // the prefix of a volume with another kind or size: "volume <env>@<volume>"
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
		Running    bool `json:"running"`
		PID        int  `json:"pid"`
		Unreadable bool `json:"unreadable"` // it answered in a form that this CLI cannot read
	} `json:"daemon"`
	Ready      bool                  `json:"ready"`
	Images     map[string]ImageState `json:"images"`
	Sandbox    string                `json:"sandbox"`      // the status of the MicroVM, see sandbox.Status
	Setup      string                `json:"sandboxSetup"` // the setup of its inside: one of the Setup* states, "" when no daemon answers
	SetupError string                `json:"sandboxError"` // why the last setup failed
	Stale      []StaleItem           `json:"stale"`        // never nil: an empty list is "[]"

	ImageRefs  map[string]ImageRef `json:"imageRefs"`  // the msb image of each image, by name
	Services   []Service           `json:"services"`   // the services of the daemon, in order; never nil
	MCP        []MCPServer         `json:"mcpServers"` // the declared MCP servers, by name; never nil
	Registries []Registry          `json:"registries"` // the declared registries, by host; never nil

	Uptime time.Duration     `json:"-"` // how long the sandbox has run, or UptimeUnknown
	Built  map[string]string `json:"-"` // the input hash of each built image
}

// ImageRef is the image of msb that an image of the environment uses.
type ImageRef struct {
	Ref     string    `json:"ref"`              // "" when the image is not built
	Present bool      `json:"present"`          // the store of msb holds it
	Bytes   int64     `json:"bytes"`            // its size; 0 when msb does not know it
	Created time.Time `json:"created,omitzero"` // when msb made it, if it knows
}

// States of a Service. The daemon gives the first three.
const (
	ServiceRunning    = state.ServiceRunning
	ServiceStarting   = state.ServiceStarting
	ServiceFailed     = state.ServiceFailed
	ServiceNotRunning = "not-running" // no daemon
	ServiceNoAnswer   = "no-answer"   // the daemon runs but did not answer in time
)

// States of the setup of the sandbox. The daemon gives them.
const (
	SetupDone    = state.SetupDone
	SetupPending = state.SetupPending
	SetupFailed  = state.SetupFailed
)

// Service is one service of the daemon. State is one of the Service* states.
type Service struct {
	Name   string `json:"name"` // "registry", "ssh-agent" or "mcp"
	State  string `json:"state"`
	Detail string `json:"detail"`
	Error  string `json:"error"`

	// Since the start of the daemon; only the registry service counts.
	Requests int64 `json:"requests"` // requests of the sandbox to the registry proxy
	Bytes    int64 `json:"bytes"`    // bytes of the answers sent to the sandbox
}

// Failed reports a service that does not work: its provisioning failed, or the
// daemon did not answer.
func (s Service) Failed() bool { return s.State == ServiceFailed || s.State == ServiceNoAnswer }

// MCPServer is one declared MCP server: where it runs, and what the daemon
// tells of it.
type MCPServer struct {
	Name      string `json:"name"`
	MicroVM   string `json:"microVM,omitempty"` // see sandbox.Status; "" for a Host server
	HTTP      bool   `json:"http"`              // one process for all the connections
	State     string `json:"state"`             // a state.Server constant, or "" when no daemon answered
	Processes int    `json:"processes"`         // the stdio processes, one for each connection

	// A Host server whose command does not start a known sandbox (see
	// config.SandboxSuggestion): it runs with the rights of the user.
	Unsandboxed bool `json:"unsandboxed"`
}

// Registry is a registry of the proxy, as the configuration declares it.
type Registry struct {
	Host     string        `json:"host"`
	Username string        `json:"username"`
	Push     []string      `json:"push"`     // the repositories that the agent may push to; empty: none
	Password config.Source `json:"password"` // where the password is read on the Host: never its value
}

// Down reports a server that does not run.
func (m MCPServer) Down() bool { return m.State == state.ServerDead }

// Problems counts what does not work: an unreadable daemon, a failed setup
// of the sandbox, the failed services and the MCP servers that are down.
func (s Status) Problems() int {
	n := 0
	if s.Daemon.Unreadable {
		n++
	}

	if s.Setup == SetupFailed {
		n++
	}

	for _, sv := range s.Services {
		if sv.Failed() {
			n++
		}
	}

	for _, m := range s.MCP {
		if m.Down() {
			n++
		}
	}

	return n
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

	e.imageStatus(&s)
	e.health(ctx, &s)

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

// imageStatus fills the state of each image, and its image in msb.
func (e *Environment) imageStatus(s *Status) {
	store := map[string]ImageRef{}

	if l, err := images.list(); err == nil { // no list: every image shows as absent
		for _, i := range l {
			store[i.Ref] = ImageRef{Ref: i.Ref, Present: true, Bytes: i.Bytes, Created: i.Created}
		}
	}

	s.Images, s.Built, s.ImageRefs = map[string]ImageState{}, map[string]string{}, map[string]ImageRef{}
	for _, t := range e.targets() {
		s.Images[t.name], _ = e.imageState(t) // a state that cannot be known shows as ""
		s.Built[t.name] = images.built(e.Dir, t.name)

		ref := t.img.Ref
		if ref == "" {
			ref = images.ref(e.Dir, t.name)
		}

		info := store[ref]
		info.Ref = ref
		s.ImageRefs[t.name] = info
	}
}

// health asks the daemon the setup of the sandbox and the state of its
// services, and msb the state of the MicroVM of each MCP server. With no answer, it lists the services that the
// daemon runs, as not running or as no answer.
func (e *Environment) health(ctx context.Context, s *Status) {
	answer, err := state.Answer{}, errors.New("no daemon")
	if s.Daemon.Running {
		answer, err = askDaemon(ctx, e.Dir)
	}

	s.Services, s.MCP, s.Registries = []Service{}, []MCPServer{}, []Registry{}
	servers := map[string]state.ServerHealth{}
	s.Daemon.Unreadable = errors.Is(err, daemon.ErrUnreadable)

	switch {
	case s.Daemon.Unreadable: // one problem for the daemon, not one for each service
		answer = state.Answer{}
	case err != nil:
		missing := ServiceNotRunning
		if s.Daemon.Running {
			missing = ServiceNoAnswer
		}

		for _, n := range serviceNames(e.Spec) {
			s.Services = append(s.Services, Service{Name: n, State: missing})
		}

		answer = state.Answer{}
	}

	s.Setup, s.SetupError = answer.Setup.State, answer.Setup.Error

	for _, h := range answer.Services {
		s.Services = append(s.Services, Service{Name: h.Name, State: h.State, Detail: h.Detail, Error: h.Error, Requests: h.Requests, Bytes: h.Bytes})
		for _, srv := range h.Servers {
			servers[srv.Name] = srv
		}
	}

	for _, host := range slices.Sorted(maps.Keys(e.Spec.Toolset.Registries)) {
		r := e.Spec.Toolset.Registries[host]
		s.Registries = append(s.Registries, Registry{Host: host, Username: r.Username, Push: slices.Clone(r.Push), Password: r.Password.From})
	}

	s.MCP = e.mcpServers(ctx, servers)
}

// mcpServers lists the declared MCP servers, by name, with what the daemon
// told of each one (servers, by name). An empty map: no daemon answered.
func (e *Environment) mcpServers(ctx context.Context, servers map[string]state.ServerHealth) []MCPServer {
	list := []MCPServer{}

	for _, n := range slices.Sorted(maps.Keys(e.Spec.Toolset.MCP.Servers)) {
		srv := servers[n]
		cfg := e.Spec.Toolset.MCP.Servers[n]
		m := MCPServer{Name: n, HTTP: cfg.HTTP(), State: srv.State, Processes: srv.Processes}
		m.Unsandboxed = cfg.Host() && config.SandboxSuggestion(cfg.Command) != ""

		if !cfg.Host() {
			m.MicroVM = sandboxStatus(ctx, mcp.VMName(e.Spec.Name, n))
		}

		list = append(list, m)
	}

	return list
}

// askDaemon is daemon.Ask. A test replaces it.
var askDaemon = daemon.Ask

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
