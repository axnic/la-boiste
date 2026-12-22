package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"la-boiste/experimentations/endtoend/internal/spec"
	"la-boiste/experimentations/endtoend/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// The world is the one sandbox of the series: T2 makes it, the next tests
// use it in order, T9 (last) removes it. The steps of the PRD validation
// plan depend on each other, like a real session.

// hostConfig is config.json of lbhost (cmd/lbhost/main.go).
type hostConfig struct {
	VM        string      `json:"vm"`
	Image     string      `json:"image"`
	MemoryMiB uint32      `json:"memory_mib,omitempty"`
	CPUs      uint8       `json:"cpus,omitempty"`
	Guest     string      `json:"guest_binary"`
	Allow     []string    `json:"allow,omitempty"`
	Mounts    []mountConf `json:"mounts,omitempty"`
	User      string      `json:"user"`
	Identity  string      `json:"identity"`
	Git       *gitConf    `json:"git,omitempty"`
	Registry  *regConf    `json:"registry,omitempty"`
	TCP       []tcpConf   `json:"tcp,omitempty"`
	Agent     *agentConf  `json:"agent,omitempty"`
}

type mountConf struct {
	Guest   string `json:"guest"`
	Volume  string `json:"volume"`
	Kind    string `json:"kind"`
	SizeMiB uint32 `json:"size_mib,omitempty"`
}

type gitConf struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	SigningKey string `json:"signing_key,omitempty"`
}

type regConf struct {
	Port       uint32     `json:"port"`
	Registries []struct{} `json:"registries"`
}

type tcpConf struct {
	Name        string `json:"name"`
	Port        uint32 `json:"port"`
	Target      string `json:"target"`
	GuestListen string `json:"guest_listen,omitempty"`
}

type agentConf struct {
	Port   uint32   `json:"port"`
	Source string   `json:"source"`
	Allow  []string `json:"allow"`
}

type world struct {
	dir      string // state dir of lbhost (0700)
	hostBin  string
	srcs     []string // CUE: template.cue and the overlay of the run
	sb       *spec.Sandbox
	cfg      hostConfig
	a        *testAgent
	gs       *gitServer
	repos    string // bare repositories of the Git fixture
	loginKey string // private key of the SSH login (state dir)
	mcps     map[string]*mcpVM
	orca     *orcaRT
	images   []string
}

var W world

// volName is the microsandbox name of a named volume of the template.
func volName(n string) string { return vm.Prefix + n }

// imageRef is the reference of an image version (a: template, b: rebuild).
func imageRef(ver string) string { return vm.Prefix + "agent-" + ver + ":latest" }

func (w *world) f(n string) string { return filepath.Join(w.dir, n) }

// fixtures starts what the host gives: the binaries, the dedicated SSH agent
// (K1 declared, K2 not), the Git fixture with one project, the SSH login key,
// the template with its overlay, and the MCP VMs.
func (w *world) fixtures(e *experiment.E) error {
	hb, gb, _, err := binaries()
	if err != nil {
		return err
	}
	w.hostBin = hb
	if err := vm.Ready(bg); err != nil {
		return err
	}
	if w.dir, err = os.MkdirTemp("", "lb-e2e-state-"); err != nil {
		return err
	}
	if w.dir, err = filepath.EvalSymlinks(w.dir); err != nil {
		return err
	}
	if err := os.Chmod(w.dir, 0o700); err != nil {
		return err
	}
	if w.a, err = newTestAgent(); err != nil {
		return err
	}
	addValue(w.a.secretChunk())
	if w.repos, err = os.MkdirTemp("", "lb-e2e-git-"); err != nil {
		return err
	}
	if err := initProject(w.repos); err != nil {
		return err
	}
	if w.gs, err = startGitServer(w.repos, w.a.k1, w.a.k2, func(f string, x ...any) { e.Log(f, x...) }); err != nil {
		return err
	}
	if err := w.loginKeyAuthorize(); err != nil {
		return err
	}
	tpl, err := readCUE("template.cue")
	if err != nil {
		return err
	}
	overlay := fmt.Sprintf("ssh: agent: allow: [%q]\n", authorized(w.a.k1))
	w.srcs = []string{tpl, overlay}
	if w.sb, err = spec.ParseSandbox(w.srcs...); err != nil {
		return err
	}
	e.Log("plan:\n%s", w.sb.Plan())
	w.mcps = map[string]*mcpVM{}
	port := uint32(portMCP)
	for _, n := range sortedKeys(w.sb.MCP) {
		m, err := startMCP(e, n, w.sb.MCP[n], port)
		if err != nil {
			return err
		}
		w.mcps[n] = m
		port++
	}
	w.cfg = w.render(gb, imageRef("a"))
	return nil
}

func sortedKeys[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }

// render turns the template into config.json of lbhost: the job of the
// la-boiste CLI. The Git service is the test fixture (a forge of the host).
func (w *world) render(guest, image string) hostConfig {
	s := w.sb
	c := hostConfig{VM: agentVM, Image: image, MemoryMiB: s.MemoryMiB(), CPUs: uint8(s.Resources.CPUs),
		Guest: guest, Allow: s.Domains(), User: "agent", Identity: w.loginKey,
		Registry: &regConf{Port: portRegistry, Registries: []struct{}{}},
		Agent:    &agentConf{Port: portAgent, Source: w.a.sock, Allow: s.SSH.Agent.Allow}}
	for _, p := range sortedKeys(s.Volumes) {
		v := s.Volumes[p]
		mc := mountConf{Guest: p, Kind: v.Kind, SizeMiB: v.SizeMiB()}
		if !v.Owned {
			mc.Volume = volName(v.Named)
		}
		c.Mounts = append(c.Mounts, mc)
	}
	if g := s.Git; g != nil {
		c.Git = &gitConf{Name: g.Name, Email: g.Email}
		if g.Sign {
			c.Git.SigningKey = s.SSH.Agent.Allow[0]
		}
	}
	for _, n := range sortedKeys(w.mcps) {
		m := w.mcps[n]
		c.TCP = append(c.TCP, tcpConf{Name: "mcp-" + n, Port: m.vsock, Target: fmt.Sprintf("127.0.0.1:%d", m.hostPort),
			GuestListen: fmt.Sprintf("127.0.0.1:%d", m.vsock)})
	}
	c.TCP = append(c.TCP, tcpConf{Name: "git", Port: portGit, Target: w.gs.Addr()})
	return c
}

func (w *world) writeConfig() error {
	b, err := json.MarshalIndent(w.cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(w.f("config.json"), b, 0o600)
}

// lbhost runs `lbhost CMD --state DIR`.
func (w *world) lbhost(cmd string, args ...string) (string, error) {
	c := exec.Command(w.hostBin, append([]string{cmd, "--state", w.dir}, args...)...)
	out, err := c.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (w *world) logTail(n int) string {
	b, _ := os.ReadFile(w.f("keeper.log"))
	l := strings.Split(strings.TrimSpace(string(b)), "\n")
	return mask(strings.Join(l[max(0, len(l)-n):], "\n"))
}

// up runs `lbhost up` and returns the VM. It also writes the test fixture of
// the agent: the SSH alias "forge" of the Git fixture.
func (w *world) up(e *experiment.E) (*vm.VM, time.Duration, error) {
	if err := w.writeConfig(); err != nil {
		return nil, 0, err
	}
	start := time.Now()
	if out, err := w.lbhost("up", "--wait", readyTimeout.String()); err != nil {
		return nil, 0, fmt.Errorf("up: %v: %s; log: %s", err, mask(out), w.logTail(20))
	}
	d := time.Since(start)
	e.Log("lbhost up in %d ms", d.Milliseconds())
	// The proxy state of the instance: token and CA (state dir, 0600).
	if b, err := os.ReadFile(w.f("token")); err == nil {
		addValue(strings.TrimSpace(string(b)))
	}
	if b, err := os.ReadFile(w.f("ca-key.pem")); err == nil {
		l := strings.Split(strings.TrimSpace(string(b)), "\n")
		addValue(l[len(l)/2])
	}
	v, err := w.vm()
	if err != nil {
		return nil, d, err
	}
	forge := fmt.Sprintf("Host forge\n  User git\n  ProxyCommand %s stdio %d\n  StrictHostKeyChecking no\n  UserKnownHostsFile /dev/null\n  LogLevel ERROR\n", guestBin, portGit)
	if err := v.WriteFile(bg, "/tmp/lb-forge", []byte(forge)); err != nil {
		return nil, d, err
	}
	_, err = rootOK(e, v, "install -d -m 700 -o agent -g agent /home/agent/.ssh && install -m 600 -o agent -g agent /tmp/lb-forge /home/agent/.ssh/config && rm /tmp/lb-forge")
	return v, d, err
}

func (w *world) vm() (*vm.VM, error) {
	v, err := vm.Get(bg, agentVM)
	if err == nil && v == nil {
		err = fmt.Errorf("vm %s not found", agentVM)
	}
	return v, err
}

// ssh runs a command in the VM through the real ssh client, ssh_config of
// the state dir and ProxyCommand lbhost connect: the path of the ADE.
func (w *world) ssh(e *experiment.E, cmd string, timeout time.Duration) (string, error) {
	c := exec.Command("ssh", "-F", w.f("ssh_config"), "-o", "BatchMode=yes", "-o", "ConnectTimeout=60", "-o", "LogLevel=ERROR", agentVM, cmd)
	done := make(chan struct{})
	var out []byte
	var err error
	go func() { out, err = c.CombinedOutput(); close(done) }()
	select {
	case <-done:
	case <-time.After(timeout):
		c.Process.Kill() //nolint:errcheck // timeout
		<-done
		err = fmt.Errorf("ssh: timeout after %s", timeout)
	}
	s := strings.TrimSpace(string(out))
	e.Log("ssh %s cmd=%q err=%v out=%q", agentVM, mask(trunc(cmd, 600)), err, mask(trunc(s, 1200)))
	if err != nil {
		return s, fmt.Errorf("ssh: %v: %s", err, mask(trunc(s, 500)))
	}
	return s, nil
}

// loginKeyAuthorize makes the SSH login key of the ADE and authorizes it in
// microsandbox (comment loginComment; T9 removes the line).
func (w *world) loginKeyAuthorize() error {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	blk, err := ssh.MarshalPrivateKey(priv, loginComment)
	if err != nil {
		return err
	}
	pemb := pem.EncodeToMemory(blk)
	w.loginKey = w.f("login_key")
	if err := os.WriteFile(w.loginKey, pemb, 0o600); err != nil {
		return err
	}
	l := strings.Split(strings.TrimSpace(string(pemb)), "\n")
	addValue(l[len(l)/2])
	s, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		return err
	}
	line := authorized(s.PublicKey()) + " " + loginComment + "\n"
	home, _ := os.UserHomeDir()
	f, err := os.OpenFile(filepath.Join(home, ".microsandbox", "ssh", "authorized_keys"), os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(line)
	return err
}

// removeLoginKey removes the lines of loginComment from the authorized keys
// of microsandbox.
func removeLoginKey() error {
	home, _ := os.UserHomeDir()
	p := filepath.Join(home, ".microsandbox", "ssh", "authorized_keys")
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	var keep []string
	for _, l := range strings.Split(string(b), "\n") {
		if l != "" && !strings.HasSuffix(l, " "+loginComment) {
			keep = append(keep, l)
		}
	}
	out := strings.Join(keep, "\n")
	if out != "" {
		out += "\n"
	}
	return os.WriteFile(p, []byte(out), 0o600)
}

// gitEnv isolates the host git commands of the fixture from the user config
// (no signing program, no hooks of the user).
var gitEnv = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")

func hostGit(dir string, args ...string) (string, error) {
	c := exec.Command("git", args...)
	c.Dir, c.Env = dir, gitEnv
	out, err := c.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out)), nil
}

// initProject makes the bare repository project.git with one commit, and
// the empty other.git (the push target of K2).
func initProject(root string) error {
	for _, r := range []string{"project.git", "other.git"} {
		if _, err := hostGit(root, "init", "-q", "--bare", "-b", "main", r); err != nil {
			return err
		}
	}
	tmp, err := os.MkdirTemp("", "lb-e2e-seed-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for _, a := range [][]string{
		{"init", "-q", "-b", "main"},
		{"-c", "user.name=seed", "-c", "user.email=seed@lb.test", "commit", "-q", "--allow-empty", "-m", "seed"},
		{"push", "-q", filepath.Join(root, "project.git"), "main"},
	} {
		if _, err := hostGit(tmp, a...); err != nil {
			return err
		}
	}
	return nil
}

// stopWorld removes everything of the series: Orca forward, keeper, daemon
// and VMs, MCP VMs, volumes, images, the login key, the temporary dirs.
func stopWorld(e *experiment.E) {
	w := &W
	if w.orca != nil {
		w.orca.close()
	}
	if w.dir != "" && w.hostBin != "" {
		if out, err := w.lbhost("down"); err != nil {
			e.Warn("cleanup: lbhost down: %v: %s", err, mask(out))
		}
	}
	vm.Remove(bg, agentVM) //nolint:errcheck // cleanup
	for _, m := range w.mcps {
		vm.Remove(bg, m.name) //nolint:errcheck // cleanup
	}
	out, _ := exec.Command("msb", "volume", "ls", "-q").Output()
	for _, v := range strings.Fields(string(out)) {
		if strings.HasPrefix(v, vm.Prefix) {
			if o, err := exec.Command("msb", "volume", "rm", v).CombinedOutput(); err != nil {
				e.Warn("cleanup: volume rm %s: %v: %s", v, err, o)
			}
		}
	}
	for _, r := range []string{imageRef("a"), imageRef("b")} {
		exec.Command("msb", "image", "rm", "-f", r).Run() //nolint:errcheck // cleanup
	}
	if err := removeLoginKey(); err != nil {
		e.Warn("cleanup: login key: %v", err)
	}
	if w.gs != nil {
		w.gs.Close()
	}
	if w.a != nil {
		w.a.close()
	}
	for _, d := range []string{w.dir, w.repos} {
		if d != "" {
			os.RemoveAll(d)
		}
	}
	builderMu.Lock()
	bk.Stop(e)
	builderMu.Unlock()
}

// need fails a test early when the world is not up (T2 failed).
func need(e *experiment.E) (*vm.VM, error) {
	if W.dir == "" || W.cfg.VM == "" {
		return nil, errors.New("no sandbox: T2 did not run or failed")
	}
	return W.vm()
}
