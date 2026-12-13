// Package stack builds the argv of docker and docker compose calls and runs them through the exec adapter.
// The compose file is always passed with -f: the project directory is never inferred from the working directory.
package stack

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/axnic/la-boiste/internal/exec"
)

// AgentSandbox is the compose service name of the agent-sandbox.
const AgentSandbox = "agent-sandbox"

// Probes (ps, exec) time out at 5 s, and an expired probe counts as unknown, hence active. The other
// timeouts are ceilings so a hung call cannot block the caller forever.
const (
	probeTimeout = 5 * time.Second
	upTimeout    = 20 * time.Minute // A build can be long; ceiling, not a budget.
	stopTimeout  = 2 * time.Minute
	runTimeout   = time.Minute // One-off curl or validate; no per-call budget.
)

// dockerDirs are searched in order. PATH is never used: a ProxyCommand may run with a minimal PATH.
var dockerDirs = []string{"~/.orbstack/bin", "/usr/local/bin", "/opt/homebrew/bin", "/usr/bin", "/bin"}

// Locate returns the absolute path of docker.
func Locate() (string, error) {
	return exec.Resolve("docker", dockerDirs)
}

// Compose drives `docker compose` on one project file. Bin is the absolute path of docker, File the absolute path
// of compose.yaml.
type Compose struct {
	Bin  string
	File string
}

// UpOpts maps to --build and --force-recreate.
type UpOpts struct{ Build, ForceRecreate bool }

// Mount is a bind mount, always read-only.
type Mount struct{ Src, Dst string }

// RunOpts describes a one-off `docker run --rm` container.
type RunOpts struct {
	Image, Network string
	Mounts         []Mount
}

// Container is the state of one compose service.
type Container struct {
	ID        string
	State     string
	StartedAt time.Time
}

// UpArgv is `compose -f <file> up -d [--build] [--force-recreate] [service...]`.
func (c Compose) UpArgv(o UpOpts, services ...string) []string {
	sub := []string{"up", "-d"}
	if o.Build {
		sub = append(sub, "--build")
	}

	if o.ForceRecreate {
		sub = append(sub, "--force-recreate")
	}

	return c.compose(append(sub, services...)...)
}

// StopArgv is `compose -f <file> stop [service...]`.
func (c Compose) StopArgv(services ...string) []string {
	return c.compose(append([]string{"stop"}, services...)...)
}

// ExecArgvNoTTY is `compose -f <file> exec -T agent-sandbox <argv...>`. -T: there is no TTY on the probe path.
func (c Compose) ExecArgvNoTTY(argv ...string) []string {
	return c.compose(append([]string{"exec", "-T", AgentSandbox}, argv...)...)
}

// ExecAsArgv is ExecArgvNoTTY as user: `compose -f <file> exec -T -u <user> agent-sandbox <argv...>`. Root cannot read the
// /proc fds of the agent's processes, so the port relay asks as the agent.
func (c Compose) ExecAsArgv(user string, argv ...string) []string {
	return c.compose(append([]string{"exec", "-T", "-u", user, AgentSandbox}, argv...)...)
}

// ExecAs runs argv in the agent-sandbox as user, with the probe ceiling.
func (c Compose) ExecAs(user string, argv ...string) (exec.Result, error) {
	return exec.Run(c.cmd(c.ExecAsArgv(user, argv...), probeTimeout))
}

// PSArgv is `compose -f <file> ps --format json <service>`.
func (c Compose) PSArgv(service string) []string {
	return c.compose("ps", "--format", "json", service)
}

// RunOnceArgv is `run --rm --network <net> -v <src>:<dst>:ro... <image> <argv...>`. Not a compose call.
func RunOnceArgv(o RunOpts, argv ...string) []string {
	a := []string{"run", "--rm", "--network", o.Network}
	for _, m := range o.Mounts {
		a = append(a, "-v", m.Src+":"+m.Dst+":ro")
	}

	a = append(a, o.Image)

	return append(a, argv...)
}

// Up runs UpArgv. A non-zero exit is an error.
func (c Compose) Up(o UpOpts, services ...string) error {
	_, err := c.do(c.UpArgv(o, services...), upTimeout)
	return err
}

// Stop runs StopArgv. A non-zero exit is an error.
func (c Compose) Stop(services ...string) error {
	_, err := c.do(c.StopArgv(services...), stopTimeout)
	return err
}

// PS returns the container of service, or nil when it has none. A non-zero exit is an error.
func (c Compose) PS(service string) (*Container, error) {
	res, err := c.do(c.PSArgv(service), probeTimeout)
	if err != nil {
		return nil, err
	}

	return parsePS(res.Stdout, service)
}

// Exec runs argv in the agent-sandbox with a 5 s timeout. It returns the result even on a non-zero exit: the caller decides.
func (c Compose) Exec(argv ...string) (exec.Result, error) {
	return exec.Run(c.execCmd(argv...))
}

// RunOnce runs a one-off container. It returns the result even on a non-zero exit: the caller decides.
func (c Compose) RunOnce(o RunOpts, argv ...string) (exec.Result, error) {
	return exec.Run(c.cmd(RunOnceArgv(o, argv...), runTimeout))
}

func (c Compose) compose(sub ...string) []string { return c.Argv(sub...) }

// Argv is `compose -f <file> [-f compose.override.yaml] <sub...>`. The override sits beside File and is read when it exists,
// as compose itself does when it is given no -f: a client or a user adds volumes or settings there without touching File.
func (c Compose) Argv(sub ...string) []string {
	argv := []string{"compose", "-f", c.File}

	if override := filepath.Join(filepath.Dir(c.File), "compose.override.yaml"); fileExists(override) {
		argv = append(argv, "-f", override)
	}

	return append(argv, sub...)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (c Compose) cmd(argv []string, timeout time.Duration) exec.Cmd {
	return exec.Cmd{Name: c.Bin, Args: argv, Timeout: timeout}
}

func (c Compose) execCmd(argv ...string) exec.Cmd {
	return c.cmd(c.ExecArgvNoTTY(argv...), probeTimeout)
}

// do runs argv and turns a timeout or a non-zero exit into an error.
func (c Compose) do(argv []string, timeout time.Duration) (exec.Result, error) {
	res, err := exec.Run(c.cmd(argv, timeout))
	if err == nil && res.Code != 0 {
		err = fmt.Errorf("docker %s: code %d: %s", argv[0], res.Code, strings.TrimSpace(res.Stderr))
	}

	return res, err
}

// parsePS reads `compose ps --format json` output, one JSON object per line (the former CLI boxState). It returns nil when
// no line names service.
func parsePS(out, service string) (*Container, error) {
	for line := range strings.SplitSeq(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}

		var row struct {
			ID        string
			Service   string
			State     string
			StartedAt string
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			return nil, fmt.Errorf("docker: ps: unreadable line: %w", err)
		}

		if row.Service != service {
			continue
		}

		c := &Container{ID: row.ID, State: row.State}
		if row.StartedAt != "" {
			t, err := time.Parse(time.RFC3339Nano, row.StartedAt)
			if err != nil {
				return nil, fmt.Errorf("docker: ps: StartedAt %q: %w", row.StartedAt, err)
			}

			c.StartedAt = t
		}

		return c, nil
	}

	return nil, nil
}
