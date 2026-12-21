// Command la-boiste is the CLI of la boiste, and the host of its daemon.
//
//	la-boiste [-c file] check|start|stop|status|ssh|logs|remove
//
// Internal: connect (the SSH ProxyCommand) and daemon (the process of start).
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"la-boiste/internal/approve"
	"la-boiste/internal/config"
	"la-boiste/internal/daemon"
	"la-boiste/internal/guestbin"
	"la-boiste/internal/image"
	"la-boiste/internal/mcp"
	"la-boiste/internal/state"
	"la-boiste/internal/ui"
)

const readyWait = 180 // seconds

func main() {
	file := new(string)
	flag.StringVar(file, "config", "", "configuration file (default: Boistefile, then Boistefile.cue)")
	flag.StringVar(file, "c", "", "same as --config")
	mode := flag.String("color", "auto", "auto, always or never")
	flag.CommandLine.SetOutput(io.Discard)
	flag.Usage = func() {}
	if err := flag.CommandLine.Parse(os.Args[1:]); err != nil {
		u := ui.New(os.Stdout, os.Stderr, *mode)
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(u.Out, helpText(u.Pen))
			return
		}
		fail(u, &ui.Error{Msg: strings.TrimPrefix(err.Error(), "flag provided but not defined: -") + " is not an option", Usage: usageOf(""), Code: 2})
	}
	if *mode != "auto" && *mode != "always" && *mode != "never" {
		fail(ui.New(os.Stdout, os.Stderr, "auto"), &ui.Error{Msg: "invalid value for '--color <WHEN>'", Extra: "[possible values: auto, always, never]", Usage: usageOf(""), Code: 2})
	}
	u := ui.New(os.Stdout, os.Stderr, *mode)
	if flag.NArg() == 0 {
		fmt.Fprint(u.Err, helpText(u.ErrPen))
		os.Exit(2)
	}
	cmd, args := flag.Arg(0), flag.Args()[1:]
	switch cmd {
	case "daemon": // internal: la-boiste daemon <state dir>
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
		fail(u, runDaemon(state.Dir(args[0])))
		return
	case "help":
		fmt.Fprint(u.Out, helpText(u.Pen))
		return
	case "connect":
	default:
		c := canonical(cmd)
		if c == "" {
			fail(u, &ui.Error{Msg: fmt.Sprintf("unrecognized subcommand '%s'", cmd), Word: cmd, Tip: similarTip("subcommand", cmd, commandNames()), Usage: usageOf(""), Code: 2})
		}
		cmd = c
	}
	for _, a := range args {
		if a == "--help" || a == "-h" {
			fmt.Fprintf(u.Out, "%s\n\n%s %s\n", describe(cmd), u.Pen.S("1;33", "Usage:"), u.Pen.UsageLine(usageOf(cmd)))
			return
		}
	}
	switch cmd {
	case "list":
		fail(u, list(u, args))
		return
	case "check":
		fail(u, checkCmd(u, *file, args))
		return
	case "volume":
		fail(u, volumeCmd(u, args))
		return
	case "image":
		fail(u, imageCmd(u, args))
		return
	}
	name, args := takeName(cmd, args)
	var env *environment
	if name != "" {
		if *file != "" {
			fail(u, usageError{"a name and --config together: give one"})
		}
		var err error
		env, err = byName(name, cmd)
		fail(u, err)
	} else {
		if *file == "" {
			f, err := discover()
			fail(u, err)
			*file = f
		}
		abs, err := filepath.Abs(*file)
		fail(u, err)
		env, err = load(abs)
		fail(u, err)
	}
	env.ui, env.rep = u, u
	switch cmd {
	case "plan":
		fail(u, env.plan(args))
	case "start":
		fail(u, env.start(args))
	case "stop":
		_, err := parseFlags("stop", args, 0, nil)
		fail(u, err)
		fail(u, env.stopCmd())
	case "status":
		fail(u, env.status(args))
	case "ssh":
		fail(u, env.ssh(args))
	case "build":
		fail(u, env.build(args))
	case "rebuild":
		fail(u, env.rebuild(args))
	case "logs":
		fail(u, env.logs(args))
	case "remove":
		_, err := parseFlags("remove", args, 0, nil)
		fail(u, err)
		fail(u, env.remove())
	case "lock":
		fail(u, env.lock(args))
	case "connect":
		fail(u, env.connect())
	}
}

// describe is the one-line description of a command.
func describe(name string) string {
	for _, c := range commands {
		if c.name == name {
			return c.desc
		}
	}
	return ""
}

// takeName takes the name of an environment from the arguments of a command that
// works on one: the first argument, when it is not a flag.
func takeName(cmd string, args []string) (string, []string) {
	switch cmd {
	case "start", "stop", "remove", "status", "build", "rebuild", "plan", "logs", "ssh":
		if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
			return args[0], args[1:]
		}
	}
	return "", args
}

// byName finds an environment that was started before, from its state
// directory, so that no Boistefile is needed in the folder. start, build,
// rebuild and status read the file recorded at the last start. stop and remove
// use the frozen copy: they work when the file moved or is gone.
func byName(name, cmd string) (*environment, error) {
	dir, err := state.Open(name)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(string(dir)); err != nil || strings.HasPrefix(name, "_") || strings.ContainsAny(name, "/\\") {
		tip := similarTip("environment", name, environmentNames())
		if tip != "" {
			tip += "  (la-boiste list shows all of them)"
		} else {
			tip = "la-boiste list shows the environments of this Host"
		}
		return nil, &ui.Error{Msg: fmt.Sprintf("no environment named '%s'", name), Word: name, Tip: tip, Code: 1}
	}
	b, _ := os.ReadFile(dir.F(fileRecord))
	file := strings.TrimSpace(string(b))
	if cmd == "stop" || cmd == "remove" || cmd == "logs" || cmd == "ssh" {
		spec, js, err := config.ReadFrozen(dir.F(state.Frozen))
		if err != nil {
			spec, js = &config.Spec{Name: name}, nil // never started: nothing but the state to remove
		}
		return &environment{file: file, spec: spec, json: js, dir: dir}, nil
	}
	if file == "" {
		return nil, fmt.Errorf("%s was never started: go to its folder, or use --config <file>", name)
	}
	if _, err := os.Stat(file); err != nil {
		return nil, fmt.Errorf("the file of %s is gone (%s): use --config <file>, or la-boiste remove %s", name, file, name)
	}
	return load(file)
}

// fail prints the error and exits: 3 when the user must validate, 2 for a usage
// error, 1 for the others.
func fail(u *ui.UI, err error) {
	if err == nil {
		return
	}
	var nu *needsUser
	if errors.As(err, &nu) {
		fmt.Fprint(u.Err, nu.render(isAgent()))
		os.Exit(3)
	}
	if errors.As(err, new(silentError)) {
		os.Exit(1)
	}
	fmt.Fprint(u.Err, ui.RenderError(u.ErrPen, err))
	var ce *ui.Error
	if errors.As(err, &ce) {
		os.Exit(ce.Code)
	}
	var ue usageError
	if errors.As(err, &ue) {
		os.Exit(2)
	}
	os.Exit(1)
}

// environmentNames lists the environments of the Host (the folders of the state).
func environmentNames() []string {
	base, err := state.Open("")
	if err != nil {
		return nil
	}
	entries, _ := os.ReadDir(string(base))
	var l []string
	for _, en := range entries {
		if en.IsDir() && !strings.HasPrefix(en.Name(), "_") {
			l = append(l, en.Name())
		}
	}
	return l
}

type environment struct {
	file string
	spec *config.Spec
	json []byte
	dir  state.Dir
	ui   *ui.UI        // the output (set by main; nil in tests that do not print)
	rep  ui.Reporter   // where the actions tell what they do: ui, or a fake in tests
	run  config.Runner // runs the approved commands: nil until the user approved them

	imagesOnly bool   // the plan shown to validate is the images only (build)
	verb       string // the header of the feedback: Starting, Updating, Rebuilding, Building
	headed     bool
}

// head prints the header of the feedback once: "[+] Starting quickstart".
func (e *environment) head() {
	if e.headed {
		return
	}
	e.headed = true
	if e.verb != "" { // stop and remove have no header
		e.rep.Info(e.ui.Pen.Header(e.verb, e.spec.Name))
	}
}

// say prints one line of the feedback under the header.
func (e *environment) say(s ui.Step) {
	e.head()
	e.rep.Step(s)
}

func load(file string) (*environment, error) {
	v, err := config.Load(file)
	if err != nil {
		return nil, err
	}
	spec, js, err := config.Decode(v, filepath.Dir(file))
	if err != nil {
		return nil, err
	}
	dir, err := state.Open(spec.Name)
	return &environment{file: file, spec: spec, json: js, dir: dir}, err
}

// start approves the commands, resolves the host keys, builds the missing
// images, freezes the configuration, makes the login key and the SSH
// configuration, starts the daemon, and waits for it.
func (e *environment) start(args []string) error {
	if _, err := parseFlags("start", takeAllows(args), 0, nil); err != nil {
		return err
	}
	if err := e.checkOwner(); err != nil {
		return err
	}
	e.verb = "Starting"
	return e.apply()
}

// apply makes start follow a changed configuration: an image whose inputs
// changed is rebuilt, a stale sandbox is recreated, a changed daemon
// configuration restarts the daemon.
func (e *environment) apply() error {
	if err := e.validate("start", func() map[string]string { return e.pendingBuilds(false) }, true); err != nil {
		return err
	}
	stale := e.staleImages() // after the validation: a command may be one of its inputs
	switch {
	case stale[image.Sandbox]: // a new image of the sandbox: a new sandbox
		e.verb = "Updating"
		return e.rebuildWith(stale, true, "its image changed")
	case len(stale) > 0: // only MCP servers: the sandbox stays
		e.verb = "Updating"
		return e.rebuildWith(stale, false, "")
	case e.sandboxStale(daemon.Status(context.Background(), e.spec.Name)):
		e.verb = "Updating"
		return e.rebuildWith(map[string]bool{}, true, "its configuration changed")
	}
	if frozen, _ := os.ReadFile(e.dir.F(state.Frozen)); len(frozen) > 0 && string(frozen) != string(e.json) {
		if alive, _ := e.dir.Alive(); alive {
			e.verb = "Updating"
			e.head()
			if err := e.stopSteps(); err != nil {
				return err
			}
		}
	}
	return e.startWith()
}

// checkOwner refuses a second configuration file with the name of an
// environment that another file already owns.
func (e *environment) checkOwner() error {
	b, _ := os.ReadFile(e.dir.F(fileRecord))
	if owner := strings.TrimSpace(string(b)); owner != "" && owner != e.file {
		return fmt.Errorf("the name %q belongs to %s: run la-boiste remove there, or rename this environment", e.spec.Name, owner)
	}
	return nil
}

func (e *environment) startWith() error {
	e.warnStale()
	ctx := context.Background()
	if alive, _ := e.dir.Alive(); alive {
		e.say(step(ui.Skip, "Sandbox", e.spec.Name, "Running", "already, up "+e.uptime()))
		return nil
	}
	began := time.Now()
	if err := e.resolveHostKeys(ctx, false); err != nil {
		return err
	}
	e.run = approve.Runner(e.dir) // the CLI reads values too (build secrets)
	if err := e.buildImages(ctx); err != nil {
		return err
	}
	if err := e.dir.WriteFile(state.Frozen, e.json); err != nil {
		return err
	}
	if err := e.dir.WriteFile(fileRecord, []byte(e.file)); err != nil {
		return err
	}
	if err := e.loginKey(); err != nil {
		return err
	}
	before, had := e.volumeSet(ctx), daemon.Status(ctx, e.spec.Name) != "absent"
	spawned := time.Now()
	if err := e.spawn(); err != nil {
		return err
	}
	if err := e.dir.WaitReady(readyWait); err != nil {
		return err
	}
	for _, v := range keys(e.volumeSet(ctx)) {
		if !before[v] {
			e.say(step(ui.Done, "Volume", v, "Created", ""))
		}
	}
	verb := "Created"
	if had {
		verb = "Started"
	}
	e.say(step(ui.Done, "Sandbox", e.spec.Name, verb, ""))
	e.say(step(ui.Done, "Daemon", e.spec.Name, "Ready", took(spawned)))
	for _, o := range image.Prune(e.dir) { // the sandbox runs the new image: the one it replaced can go
		e.say(step(ui.Done, "Image", o, "Removed", "replaced"))
	}
	p := e.ui.Pen
	e.rep.Info(fmt.Sprintf("\n%s is running (%s).\n  %s   open a shell in the sandbox\n  %s  stop it\n  %s", p.S("1;32", e.spec.Name), took(began),
		p.S("1;34", "la-boiste ssh"), p.S("1;34", "la-boiste stop"), p.S("2", "ssh config: "+home(e.dir.F(state.SSHConfig)))))
	return nil
}

// volumeSet is the set of the msb volumes of the environment.
func (e *environment) volumeSet(ctx context.Context) map[string]bool {
	vols, _ := e.volumes(ctx)
	out := map[string]bool{}
	for n := range vols {
		out[n] = true
	}
	return out
}

// took is a duration for the feedback: "0.3s", "1m16s".
func took(since time.Time) string {
	d := time.Since(since)
	if d < 10*time.Second {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return d.Round(time.Second).String()
}

// uptime is how long the daemon has run, in words: "12 minutes".
func (e *environment) uptime() string {
	st, err := os.Stat(e.dir.F(state.Ready))
	if err != nil {
		return "a moment"
	}
	return words(time.Since(st.ModTime()))
}

func words(d time.Duration) string {
	n, unit := int(d.Seconds()), "second"
	switch {
	case d < time.Second:
		return "less than a second"
	case d >= 24*time.Hour:
		n, unit = int(d.Hours()/24), "day"
	case d >= time.Hour:
		n, unit = int(d.Hours()), "hour"
	case d >= time.Minute:
		n, unit = int(d.Minutes()), "minute"
	}
	if n != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", n, unit)
}

// loginKey makes the login key of the environment, registers it in msb, and
// writes the SSH configuration. It never edits ~/.ssh.
func (e *environment) loginKey() error {
	key := e.dir.F(state.LoginKey)
	if !e.dir.Exists(state.LoginKey) {
		if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "la-boiste:"+e.spec.Name, "-f", key).CombinedOutput(); err != nil {
			return fmt.Errorf("ssh-keygen: %v: %s", err, out)
		}
	}
	if out, err := exec.Command("msb", "ssh", "authorize", "--file", key+".pub").CombinedOutput(); err != nil {
		return fmt.Errorf("msb ssh authorize: %v: %s", err, out)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	user := "root" // a plain image has no "agent" user
	if e.spec.Sandbox.Image.Ref == "" {
		user = "agent" // a built image has
	}
	conf := fmt.Sprintf("Host %s\n  User %s\n  ProxyCommand %q -c %q connect\n  UserKnownHostsFile %q\n  StrictHostKeyChecking accept-new\n  LogLevel ERROR\n  IdentityFile %q\n  IdentitiesOnly yes\n",
		e.spec.Name, user, exe, e.file, e.dir.F("known_hosts"), key)
	return e.dir.WriteFile(state.SSHConfig, []byte(conf))
}

// spawn runs the daemon in its own session, with no terminal. It keeps the
// environment of the CLI (SSH_AUTH_SOCK, the variables of "from: env" sources).
func (e *environment) spawn() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	log, err := os.OpenFile(e.dir.F(state.DaemonLog), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer log.Close()
	cmd := exec.Command(exe, "daemon", string(e.dir))
	cmd.Stdout, cmd.Stderr = log, log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// runDaemon reads the frozen copy only, never the file.
func runDaemon(d state.Dir) error {
	spec, _, err := config.ReadFrozen(d.F(state.Frozen))
	if err != nil {
		return err
	}
	run := approve.Runner(d)
	return daemon.Run(d, spec, run, services(d, spec, run), guestbin.Binary)
}

func (e *environment) stop() error {
	alive, pid := e.dir.Alive()
	if !alive {
		err := daemon.Stop(context.Background(), e.spec.Name)
		if k := daemon.Killed(); k != "" {
			e.rep.Warn("killed after TERM timeout: " + k)
		}
		return err
	}
	os.Remove(e.dir.F(daemon.StopReportFile))
	if err := syscall.Kill(pid, syscall.SIGUSR1); err != nil {
		return err
	}
	for start := time.Now(); time.Since(start) < 3*time.Minute; time.Sleep(200 * time.Millisecond) {
		if alive, _ := e.dir.Alive(); !alive {
			if b, err := os.ReadFile(e.dir.F(daemon.StopReportFile)); err == nil {
				e.rep.Warn("killed after TERM timeout: " + strings.TrimSpace(string(b)))
				os.Remove(e.dir.F(daemon.StopReportFile))
			}
			if b, err := os.ReadFile(e.dir.F(daemon.StopErrorFile)); err == nil {
				return errors.New(strings.TrimSpace(string(b)))
			}
			return nil
		}
	}
	return fmt.Errorf("the daemon does not stop (see %s)", e.dir.F(state.DaemonLog))
}

// stopCmd is stop with its feedback.
func (e *environment) stopCmd() error {
	alive, _ := e.dir.Alive()
	if !alive && daemon.Status(context.Background(), e.spec.Name) != "running" {
		e.rep.Step(step(ui.Skip, "Sandbox", e.spec.Name, "Stopped", "it was not running"))
		return nil
	}
	return e.stopSteps()
}

// stopSteps stops the daemon and the sandbox, and tells it.
func (e *environment) stopSteps() error {
	began := time.Now()
	if err := e.stop(); err != nil {
		return err
	}
	e.say(step(ui.Done, "Sandbox", e.spec.Name, "Stopped", took(began)))
	e.say(step(ui.Done, "Daemon", e.spec.Name, "Stopped", ""))
	return nil
}

func (e *environment) ssh(args []string) error {
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		return err
	}
	argv := append([]string{"ssh", "-F", e.dir.F(state.SSHConfig), e.spec.Name}, args...)
	return syscall.Exec(ssh, argv, os.Environ())
}

func (e *environment) logs(args []string) error {
	tail, err := exec.LookPath("tail")
	if err != nil {
		return err
	}
	return syscall.Exec(tail, append([]string{"tail"}, append(args, e.dir.F(state.DaemonLog))...), os.Environ())
}

// connect is the SSH ProxyCommand. It restarts a dead daemon only while the
// file is the one of the last start, then becomes the msb SSH stream.
func (e *environment) connect() error {
	if alive, _ := e.dir.Alive(); !alive {
		frozen, _ := os.ReadFile(e.dir.F(state.Frozen))
		if !bytes.Equal(frozen, e.json) {
			return fmt.Errorf("%s changed since the last start: run la-boiste start", e.file)
		}
		if err := e.spawn(); err != nil {
			return err
		}
	}
	if err := e.dir.WaitReady(readyWait); err != nil {
		return err
	}
	msb, err := exec.LookPath("msb")
	if err != nil {
		return err
	}
	return syscall.Exec(msb, []string{"msb", "ssh", "serve", "--stdio", e.spec.Name}, os.Environ())
}

func (e *environment) remove() error {
	ctx := context.Background()
	if alive, _ := e.dir.Alive(); alive {
		return &ui.Error{Msg: fmt.Sprintf("%s is running", e.spec.Name), Word: e.spec.Name, Tip: fmt.Sprintf("run 'la-boiste stop %s' first", e.spec.Name), Code: 1}
	}
	vols := keys(e.volumeSet(ctx))
	var steps []ui.Step
	if daemon.Status(ctx, e.spec.Name) != "absent" {
		if err := daemon.Remove(ctx, e.spec.Name); err != nil {
			return err
		}
		steps = append(steps, step(ui.Done, "Sandbox", e.spec.Name, "Removed", ""))
	}
	mcp.RemoveServers(ctx, e.spec)
	size := map[string]string{}
	for _, n := range []string{image.Sandbox} {
		if r := image.Ref(e.dir, n); r != "" {
			size[r] = image.Size(r)
		}
	}
	refs, err := image.Remove(e.dir)
	for _, r := range refs {
		steps = append(steps, step(ui.Done, "Image", r, "Removed", size[r]))
	}
	if err != nil {
		e.rep.Steps(steps...)
		return err
	}
	e.forgetLoginKey()
	if err := os.RemoveAll(string(e.dir)); err != nil {
		return err
	}
	for _, r := range image.Prune(e.dir) {
		steps = append(steps, step(ui.Done, "Image", r, "Removed", "left by a rebuild"))
	}
	steps = append(steps, step(ui.Done, "State", e.spec.Name, "Removed", ""))
	if len(vols) > 0 {
		steps = append(steps, step(ui.Warn, "Volume", strings.Join(vols, ", "), "Kept", "la-boiste volume ls"))
	}
	e.rep.Steps(steps...)
	return nil
}

// forgetLoginKey removes the public key of the environment from the file of msb.
func (e *environment) forgetLoginKey() {
	pub, err := os.ReadFile(e.dir.F(state.LoginKey) + ".pub")
	f := strings.Fields(string(pub))
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, ".microsandbox", "ssh", "authorized_keys")
	b, rerr := os.ReadFile(path)
	if err != nil || len(f) < 2 || rerr != nil {
		return
	}
	var keep []string
	for _, l := range strings.Split(string(b), "\n") {
		if !strings.Contains(l, f[1]) {
			keep = append(keep, l)
		}
	}
	os.WriteFile(path, []byte(strings.Join(keep, "\n")), 0o600) //nolint:errcheck // best effort
}

// discover finds the configuration of the current folder: Boistefile, then
// Boistefile.cue. --config chooses any other file.
func discover() (string, error) {
	for _, n := range []string{"Boistefile", "Boistefile.cue"} {
		if _, err := os.Stat(n); err == nil {
			return n, nil
		}
	}
	return "", &ui.Error{Msg: "no Boistefile or Boistefile.cue in this folder", Tip: "go to the folder of the environment, use '--config <FILE>', or run 'la-boiste list' to see the environments already started on this Host", Code: 1}
}

// isAgent reports an AI agent: LB_AGENT=1, or the variable of a known agent.
func isAgent() bool {
	for _, v := range []string{"LB_AGENT", "CLAUDECODE", "AI_AGENT", "GEMINI_CLI", "CURSOR_AGENT", "CODEX_SANDBOX"} {
		if os.Getenv(v) != "" {
			return true
		}
	}
	return false
}
