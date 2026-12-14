package cli

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/axnic/la-boiste/internal/clirun"
	"github.com/axnic/la-boiste/internal/i18n"
	"github.com/axnic/la-boiste/internal/rpc"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"time"

	"github.com/axnic/la-boiste/internal/exec"
	"github.com/axnic/la-boiste/internal/mcp"
	"github.com/axnic/la-boiste/internal/pki"
	"github.com/axnic/la-boiste/internal/registry"
	"github.com/axnic/la-boiste/internal/stack"
	"github.com/axnic/la-boiste/internal/store"
	"github.com/axnic/la-boiste/internal/supervisor"
	"github.com/axnic/la-boiste/internal/supervisor/client"
	"github.com/axnic/la-boiste/internal/topology"
)

// forwardHost is the ssh alias of the agent-sandbox without ProxyCommand: the supervisor runs only while the agent-sandbox is up.
const forwardHost = "la-boiste-direct"

// sshTimeout bounds one ssh call of the port relay: a master that cannot reach the agent-sandbox must not hold the supervisor.
const sshTimeout = 30 * time.Second

// The real dependencies. The tests replace them.
var (
	supervisorRun = supervisor.Run
	dockerLocate  = stack.Locate
	executable    = os.Executable
)

// defaultIdleMinutes is the idle time after which the agent-sandbox stops: 30 min without a session.
const defaultIdleMinutes = 30

// registryService is the compose service of the registry.
const registryService = "registry"

const guardService = "guard"

// buildkitService is recreated with the registry: it reads buildkitd.toml, written from the registries at each up.
const buildkitService = "buildkit"

// dockerService is the rootless Docker daemon the agent runs its containers with; dockerGuardService owns its network
// namespace and refuses the host from its containers.
const (
	dockerService      = "docker"
	dockerGuardService = "docker-guard"
)

// vmcpService is the compose service of the vMCP.
const vmcpService = "vmcp"

// Supervisor is `la-boiste supervisor`: the supervisor of the agent-sandbox, which runs on the host. Only its detached start uses it,

// SupervisorRun is `la-boiste supervisor run`: the loop of the detached supervisor. Its exit code is the one of supervisor.Run.
type SupervisorRun struct{}

// Run is `la-boiste supervisor run`. It has no screen: its messages and its errors are timestamped lines on stderr, which the
// detached start sends to supervisor.log. A non-zero exit is an ExitStatusError, without a message.
func (*SupervisorRun) Run(app *clirun.App) error {
	logf := supervisorLog(app.Env.Stderr)

	fail := func(err error, code int) error {
		logf("%s", err)
		return clirun.ExitStatusError{Code: code}
	}

	idle, err := idleMinutes(app.Env.Getenv)
	if err != nil {
		return fail(err, 1)
	}

	dc, err := newCompose(app.Paths)
	if err != nil {
		return fail(err, 1)
	}

	ssh, err := sshRunner(false)
	if err != nil {
		return fail(err, 1)
	}

	sshStart, err := sshRunner(true)
	if err != nil {
		return fail(err, 1)
	}

	forward := supervisor.NewForwarder(forwardHost, filepath.Join(app.Paths.State, "forward.sock"), ssh, logf)
	forward.Start = sshStart

	// The certificate of the supervisor lasts as long as the loop: it is renewed in the background until the loop ends.
	ctx, stopRenew := context.WithCancel(context.Background())
	defer stopRenew()

	agentTLS, err := supervisorTLS(ctx, app.Paths)
	if err != nil {
		return fail(err, 1)
	}

	// A signal ends the loop, so the relay's master is closed with the supervisor, not left behind.
	signals := make(chan os.Signal, 1)

	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(signals)

	code, err := supervisorRun(supervisor.Config{
		State:       app.Paths.State,
		IdleMinutes: idle,
		Backends:    func() ([]string, error) { return readBackends(app.Paths.MCP) },
		Share:       app.Paths.Share,
		Start:       func() error { return startSandbox(app, dc) },
		Stop:        dc.Stop,
		Restart: func(service string) error {
			return dc.Up(stack.UpOpts{ForceRecreate: true}, service)
		},
		Up:          func(pull bool) error { return recreateSandbox(app, dc, pull) },
		PS:          dc.PS,
		InSandbox:   dc.Exec,
		InSandboxAs: dc.ExecAs,
		Probe: func(ctx context.Context) ([]*rpc.Check, error) {
			// Fresh: the supervisor and la-boiste status must see a change (an mcp add, a stopped vMCP) at once.
			return rpc.AgentChecks(ctx, agentTLS, true)
		},
		Forward: forward,
		Logf:    logf,
		Signals: signals,
	})
	if err != nil {
		return fail(err, 1)
	}

	if code != 0 {
		return clirun.ExitStatusError{Code: code}
	}

	return nil
}

// supervisorTLS is the mTLS configuration of the supervisor towards the agent's server: the CA of the link, and a certificate
// the supervisor issues for itself, renewed by a goroutine until ctx ends.
func supervisorTLS(ctx context.Context, p store.Paths) (*tls.Config, error) {
	if _, err := os.Stat(p.CACert); errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s", i18n.Sprintf("gRPC CA missing: %s: run `mise run install` (or `mise run grpc:ca`) before the supervisor", p.CACert))
	}

	ca, err := pki.LoadCA(p.CACert, p.CAKey)
	if err != nil {
		return nil, i18n.Wrap(i18n.Sprintf("mTLS: %v", err), err)
	}

	id, err := pki.NewIdentity(ca, pki.CNSupervisor, nil, nil)
	if err != nil {
		return nil, i18n.Wrap(i18n.Sprintf("mTLS: supervisor certificate: %v", err), err)
	}

	go id.Run(ctx, pki.RenewEvery, nil)

	return pki.ClientTLS(id.Certificate, ca, pki.CNAgent), nil
}

// startSandbox brings the agent-sandbox up with the registry, and the vMCP when there are backends. compose up is idempotent.
func startSandbox(app *clirun.App, dc stack.Compose) error {
	if err := ensureZotFiles(app); err != nil {
		return err
	}

	if err := ensureVMCPFile(app); err != nil {
		return err
	}

	return dc.Up(stack.UpOpts{}, sandboxServices(app)...)
}

// recreateSandbox is the up that the supervisor runs for Refresh(TARGET_SANDBOX): the registry files, the images built (pulled
// first when pull), then the services recreated. The build runs at each up: the layer cache keeps it short.
func recreateSandbox(app *clirun.App, dc stack.Compose, pull bool) error {
	if err := ensureZotFiles(app); err != nil {
		return err
	}

	if err := ensureVMCPFile(app); err != nil {
		return err
	}

	// Written at each up, even when the zot files exist: ensureZotFiles returns early then.
	cfg, err := loadRegistryConfig(app)
	if err != nil {
		return err
	}

	if err := registry.WriteBuildKitFile(app.Paths.BuildKitDir, cfg); err != nil {
		return err
	}

	// Every image is built at each up, the vMCP included: its image is the one `mcp add` validates with, even with no backend.
	if err := dc.Build(pull); err != nil {
		return err
	}

	return dc.Up(stack.UpOpts{Build: true, ForceRecreate: true}, sandboxServices(app)...)
}

// sandboxServices are the services of the project that up starts: the agent-sandbox, the registry it reads through, and the
// vMCP when there are backends (vmcp.yaml exists only with backends).
func sandboxServices(app *clirun.App) []string {
	// guard owns the network namespace of the agent-sandbox and publishes its ssh port: it is recreated with it at each up,
	// or a container made with older ports keeps them.
	return []string{guardService, stack.AgentSandbox, registryService, buildkitService, dockerService, dockerGuardService, topology.BuiltinService, vmcpService}
}

// The calls to a running supervisor. They are variables so that the tests replace them.
var (
	supervisorEnsure  = client.Ensure
	supervisorRefresh = client.Refresh
)

// supervisorArgv is the absolute path of this binary followed by `supervisor run`: the command the detached supervisor runs.
func supervisorArgv() ([]string, error) {
	exe, err := executable()
	if err != nil {
		return nil, err
	}

	abs, err := filepath.Abs(exe)
	if err != nil {
		return nil, err
	}

	return []string{abs, "supervisor", "run"}, nil
}

// newCompose drives docker compose on the compose.yaml of the repository, with docker found by its absolute path.
func newCompose(p store.Paths) (stack.Compose, error) {
	bin, err := dockerLocate()
	if err != nil {
		return stack.Compose{}, err
	}

	root, err := filepath.Abs(p.Root)
	if err != nil {
		return stack.Compose{}, err
	}

	return stack.Compose{Bin: bin, File: filepath.Join(root, "compose.yaml")}, nil
}

// idleMinutes reads BOISTE_IDLE_MINUTES: 30 by default, 0 never stops the agent-sandbox.
func idleMinutes(getenv func(string) string) (int, error) {
	v := getenv("BOISTE_IDLE_MINUTES")
	if v == "" {
		return defaultIdleMinutes, nil
	}

	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s", i18n.Sprintf("BOISTE_IDLE_MINUTES: positive integer expected, got %q", v))
	}

	return n, nil
}

// sshRunner is the ssh the relay runs: the absolute path of ssh, with the ssh config of the account. ssh reads that config
// from the account, not from $HOME, so it is named here: the e2e suite runs under an isolated HOME and names its config too.
// Each call has the ceiling of sshTimeout.
// sshRunner runs ssh with the config of the user. detach is for the call that starts a master (see exec.Cmd.Detach).
func sshRunner(detach bool) (func(args ...string) (exec.Result, error), error) {
	bin, err := exec.Resolve("ssh", []string{usrBin})
	if err != nil {
		return nil, err
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	cfg := filepath.Join(home, ".ssh", "config")

	return func(args ...string) (exec.Result, error) {
		return exec.Run(exec.Cmd{Name: bin, Args: append([]string{"-F", cfg}, args...), Timeout: sshTimeout, Detach: detach})
	}, nil
}

// supervisorLog writes the supervisor's messages to w, which is supervisor.log when the supervisor runs detached.
func supervisorLog(w io.Writer) func(string, ...any) {
	return func(format string, args ...any) {
		fmt.Fprintf(w, time.Now().Format("2006-01-02T15:04:05-07:00")+" "+format+"\n", args...)
	}
}

// readBackends returns the names of the url entries of mcp.json that the vMCP links, sorted. A stdio entry or an
// invalid one is left out, as `mcp` shows it. Their state is the vMCP's health check, read by the supervisor in the agent-sandbox.
func readBackends(path string) ([]string, error) {
	var doc struct {
		MCPServers map[string]struct {
			URL      string                     `json:"url"`
			Type     string                     `json:"type"`
			Command  string                     `json:"command"`
			Headers  map[string]json.RawMessage `json:"headers"`
			Disabled bool                       `json:"disabled"`
		} `json:"mcpServers"`
	}
	if _, err := store.ReadJSON(path, &doc); err != nil {
		return nil, err
	}

	var out []string

	for _, name := range slices.Sorted(maps.Keys(doc.MCPServers)) {
		s := doc.MCPServers[name]

		res, err := mcp.Normalise(name, mcp.RawEntry{URL: s.URL, Type: s.Type, Command: s.Command, Headers: len(s.Headers) > 0, Disabled: s.Disabled})
		if err != nil || res.Entry == nil {
			continue
		}

		out = append(out, name)
	}

	return out, nil
}
