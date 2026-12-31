package environment

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/grammar"
	"la-boiste/internal/image"
	"la-boiste/internal/runtime/daemon"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/sandbox"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/toolset/mcp"
)

// readyWait is how long start waits for the daemon to be ready. The first start
// can pull images and provision the sandbox.
const readyWait = 180 * time.Second

// stopWait is how long Stop waits for the daemon to end its stop sequence.
const stopWait = 3 * time.Minute

// sandboxStatus is sandbox.Status. It asks msb, so a test replaces it.
var sandboxStatus = sandbox.Status

// sandboxUptime is sandbox.Uptime. It asks msb, so a test replaces it.
var sandboxUptime = sandbox.Uptime

// uptime is how long the sandbox named name has run, or UptimeUnknown.
func uptime(ctx context.Context, name string) time.Duration {
	if d, ok := sandboxUptime(ctx, name); ok {
		return d
	}

	return UptimeUnknown
}

// sandbox statuses of sandbox.Status that this package tests.
const (
	sandboxAbsent  = "absent"
	sandboxRunning = "running"
)

// Start makes the environment run with the current configuration. The caller
// checks the owner and validates first (see the package documentation).
//
// An image whose inputs changed is rebuilt. A sandbox created with another
// configuration is created again: msb applies the network, the resources, the
// mounts and the environment variables only at creation. A daemon that runs an
// older configuration is restarted. A volume of the Host with another kind or
// size stops Start before it changes anything (see CheckVolumes).
func (e *Environment) Start(ctx context.Context, rep Reporter) error {
	if err := e.CheckVolumes(ctx); err != nil {
		return err
	}

	o := &operation{Environment: e, rep: rep, verb: "Starting"}

	stale, oldSandbox := e.staleImages(), e.sandboxStale(sandboxStatus(ctx, e.Spec.Name))
	if e.skipBuild {
		if err := e.MissingImage(); err != nil {
			return err
		}

		for _, name := range slices.Sorted(maps.Keys(stale)) {
			rep.Warn("the image " + name + " is older than the file: la-boiste start builds it")
		}

		clear(stale)

		var err error
		if oldSandbox, err = e.keepImages(oldSandbox); err != nil {
			return err
		}

		if oldSandbox {
			o.verb = "Updating"

			return o.rebuild(ctx, stale, true, "its configuration changed")
		}
	}

	switch {
	case stale[image.Sandbox]: // a new image of the sandbox needs a new sandbox
		o.verb = "Updating"

		return o.rebuild(ctx, stale, true, "its image changed")
	case len(stale) > 0 || oldSandbox: // a new image of an MCP server alone: the sandbox stays
		o.verb = "Updating"

		return o.rebuild(ctx, stale, oldSandbox, "its configuration changed")
	}

	if alive, _ := e.Dir.Alive(); alive && e.configChanged(false) {
		o.verb = "Updating"

		if err := o.buildFirst(ctx, stale); err != nil {
			return err
		}

		if err := o.stopSteps(ctx); err != nil {
			return err
		}
	}

	return o.start(ctx)
}

// keepImages prepares a start with the images that exist. It reports whether the
// sandbox must be created again: oldSandbox, unless only its image changed. The
// records then take the new configuration, so that the next start sees nothing
// else to apply. The image itself stays stale.
func (e *Environment) keepImages(oldSandbox bool) (bool, error) {
	last := e.frozen()
	if last == nil {
		return oldSandbox, nil
	}

	hash, err := e.Dir.Read(state.SandboxHash)
	if err != nil || oldSandbox && hash != last.SandboxHash() { // created with another configuration, or another image
		return oldSandbox, nil
	}

	if last.Sandbox.Image.Ref == "" && e.Spec.Sandbox.Image.Ref == "" {
		last.Sandbox.Image = e.Spec.Sandbox.Image
	}

	if last.SandboxHash() != e.Spec.SandboxHash() {
		return oldSandbox, nil
	}

	if err := e.Dir.WriteFile(state.SandboxHash, []byte(e.Spec.SandboxHash())); err != nil {
		return false, err
	}

	for name, server := range last.Toolset.MCP.Servers {
		if now, ok := e.Spec.Toolset.MCP.Servers[name]; ok && server.Image.Ref == "" && now.Image.Ref == "" {
			server.Image = now.Image
			last.Toolset.MCP.Servers[name] = server
		}
	}

	was, _ := json.Marshal(last)   // a Spec always encodes
	now, _ := json.Marshal(e.Spec) // the same

	if alive, _ := e.Dir.Alive(); alive && bytes.Equal(was, now) {
		return false, e.Dir.WriteFile(state.Frozen, e.json) // nothing to apply: the daemon goes on
	}

	return false, nil
}

// Rebuild builds every image again, then stops the environment, removes the
// sandbox and starts with a new one. The volumes stay, so a volume of the
// Host with another kind or size stops Rebuild first (see CheckVolumes). The
// caller checks the owner and validates first (see RebuildTargets).
func (e *Environment) Rebuild(ctx context.Context, rep Reporter) error {
	if err := e.CheckVolumes(ctx); err != nil {
		return err
	}

	o := &operation{Environment: e, rep: rep, verb: "Rebuilding"}

	return o.rebuild(ctx, nil, true, "")
}

// rebuild builds again the images named in only (nil: all of them), then stops,
// removes the sandbox when newSandbox is true, and starts. The environment runs
// during the build, and a failed build leaves it as it was. The new image needs
// no temporary name: its tag is the hash of its inputs. A MicroVM of an MCP
// server is made again at each start, so a new image of a server needs no new
// sandbox. why is the detail of the removal of the sandbox.
func (o *operation) rebuild(ctx context.Context, only map[string]bool, newSandbox bool, why string) error {
	if err := o.buildFirst(ctx, only); err != nil {
		return err
	}

	// A connection between the stop and the start would start the old sandbox
	// again, and start would keep it.
	unlock, err := o.Dir.LockRebuild(ctx)
	if err != nil {
		return err
	}
	defer unlock()

	if alive, _ := o.Dir.Alive(); alive || sandboxStatus(ctx, o.Spec.Name) == sandboxRunning {
		if err := o.stopSteps(ctx); err != nil {
			return err
		}
	}

	if newSandbox {
		if sandboxStatus(ctx, o.Spec.Name) != sandboxAbsent {
			if err := sandbox.Remove(ctx, o.Spec.Name, o.runningUser()); err != nil {
				return err
			}

			o.say(OutcomeDone, "Sandbox", o.Spec.Name, "Removed", why)
		}

		os.Remove(o.Dir.Path("known_hosts")) //nolint:errcheck // a new sandbox has a new host key; an absent file is fine
	}

	return o.start(ctx)
}

// buildFirst does what can fail or last before a stop: the host keys, the
// images named in only (nil: all of them) and the images never built.
func (o *operation) buildFirst(ctx context.Context, only map[string]bool) error {
	o.head()

	if err := o.resolveHostKeys(ctx, false); err != nil {
		return err
	}

	if err := o.rebuildImages(ctx, only); err != nil {
		return err
	}

	return o.buildMissing(ctx)
}

// start builds the missing images, freezes the configuration, makes the login
// key, spawns the daemon and waits until it is ready.
func (o *operation) start(ctx context.Context) error {
	if o.sandboxStale(sandboxStatus(ctx, o.Spec.Name)) {
		o.rep.Warn(staleSandbox)
	}

	if alive, pid := o.Dir.Alive(); alive {
		o.send(Step{Outcome: OutcomeSkipped, Kind: "Sandbox", Name: o.Spec.Name, Action: "Running", Uptime: uptime(ctx, o.Spec.Name)})
		o.restartDeadServers(ctx, pid)

		return nil
	}

	began := time.Now()

	if err := o.prepare(ctx); err != nil {
		return err
	}

	before := o.volumes(ctx)
	hadSandbox := sandboxStatus(ctx, o.Spec.Name) != sandboxAbsent
	spawned := time.Now()

	if err := o.spawn(); err != nil {
		return err
	}

	if err := o.Dir.WaitReady(ctx, readyWait); err != nil {
		if errors.Is(err, state.ErrNotReady) {
			o.endDaemon()
		}

		return err
	}

	o.reportStart(ctx, before, hadSandbox, spawned)

	o.rep.Started(o.Spec.Name, time.Since(began), o.Dir.Path(state.SSHConfig), o.startedServers(ctx))

	return nil
}

// endDaemon ends a daemon that cannot make the sandbox ready, so that the next
// start makes a new one, with the environment of its own terminal. It does not
// stop the MicroVM: one that an older daemon left can hold sessions.
func (o *operation) endDaemon() {
	alive, pid := o.Dir.Alive()
	if !alive || syscall.Kill(pid, syscall.SIGTERM) != nil {
		return
	}

	// A try that runs ends before the daemon reads the signal.
	for began := time.Now(); time.Since(began) < 10*time.Second; time.Sleep(200 * time.Millisecond) {
		if alive, _ := o.Dir.Alive(); !alive {
			return
		}
	}
}

// startedServers is the state of the MCP servers that the daemon reports just
// after the start. With no answer, each server has no state.
func (o *operation) startedServers(ctx context.Context) []MCPServer {
	servers := map[string]state.ServerHealth{}

	if answer, err := askDaemon(ctx, o.Dir); err == nil {
		for _, h := range answer.Services {
			for _, srv := range h.Servers {
				servers[srv.Name] = srv
			}
		}
	}

	return o.mcpServers(ctx, servers)
}

// prepare does what the daemon needs before it spawns: the host keys, the
// images, the frozen configuration and the login key.
func (o *operation) prepare(ctx context.Context) error {
	if err := o.resolveHostKeys(ctx, false); err != nil {
		return err
	}

	if err := o.buildMissing(ctx); err != nil {
		return err
	}

	if err := o.writeKnownHosts(); err != nil {
		return err
	}

	if err := o.Dir.WriteFile(state.Frozen, o.json); err != nil {
		return err
	}

	if err := o.Dir.WriteFile(fileRecord, []byte(o.File)); err != nil {
		return err
	}

	if err := o.loginKey(ctx); err != nil {
		return err
	}

	return nil
}

// writeKnownHosts resolves the known hosts of the sandbox with the lock file and
// writes the result for the daemon, which puts it in the MicroVM.
func (o *operation) writeKnownHosts() error {
	lock, err := o.LockFile()
	if err != nil {
		return err
	}

	content, err := knownHostsFile(o.Spec.KnownHosts(), lock)
	if err != nil {
		return err
	}

	return o.Dir.WriteFile(state.KnownHosts, []byte(content))
}

// reportStart tells what the start made: the new volumes, the sandbox, the
// daemon, and the images that the new one replaced. before is the set of
// volumes that existed before the spawn.
func (o *operation) reportStart(ctx context.Context, before map[string]bool, hadSandbox bool, spawned time.Time) {
	for _, volume := range slices.Sorted(maps.Keys(o.volumes(ctx))) {
		if !before[volume] {
			o.say(OutcomeDone, "Volume", volume, "Created", "")
		}
	}

	action := "Created"
	if hadSandbox {
		action = "Started"
	}

	o.say(OutcomeDone, "Sandbox", o.Spec.Name, action, "")
	o.send(Step{Outcome: OutcomeDone, Kind: "Daemon", Name: o.Spec.Name, Action: "Ready", Took: time.Since(spawned)})

	for _, old := range images.prune(o.Dir) { // the sandbox runs the new image: the one it replaced can go
		o.say(OutcomeDone, "Image", image.Name(o.Dir, old), "Removed", "replaced")
	}
}

// Stop stops the daemon and the sandbox. The sandbox and the volumes stay.
func (e *Environment) Stop(ctx context.Context, rep Reporter) error {
	o := &operation{Environment: e, rep: rep}
	if alive, _ := e.Dir.Alive(); !alive && sandboxStatus(ctx, e.Spec.Name) != sandboxRunning {
		o.say(OutcomeSkipped, "Sandbox", e.Spec.Name, "Stopped", "it was not running")

		return nil
	}

	return o.stopSteps(ctx)
}

// stopSteps stops the daemon and the sandbox, and tells it.
func (o *operation) stopSteps(ctx context.Context) error {
	began := time.Now()

	if err := o.stop(ctx); err != nil {
		return err
	}

	o.send(Step{Outcome: OutcomeDone, Kind: "Sandbox", Name: o.Spec.Name, Action: "Stopped", Took: time.Since(began)})
	o.say(OutcomeDone, "Daemon", o.Spec.Name, "Stopped", "")

	return nil
}

// runningUser is the user of the last start: the file can name another one now,
// and a stop ends the processes that run.
func (e *Environment) runningUser() config.User {
	if old := e.frozen(); old != nil {
		return old.Sandbox.Account()
	}

	return e.Spec.Sandbox.Account()
}

// killedWarning comes before the names of the processes that the stop killed.
const killedWarning = "killed, because they did not exit 30 s after TERM: "

// stop asks the daemon to run its stop sequence (SIGUSR1) and waits for its
// end. With no daemon, it stops the sandbox itself.
func (o *operation) stop(ctx context.Context) error {
	alive, pid := o.Dir.Alive()
	if !alive {
		killed, err := sandbox.Stop(ctx, o.Spec.Name, o.runningUser())
		if killed != "" {
			o.rep.Warn(killedWarning + killed)
		}

		return err
	}

	os.Remove(o.Dir.Path(daemon.StopReportFile)) //nolint:errcheck // a report of an older stop must not show

	if err := syscall.Kill(pid, syscall.SIGUSR1); err != nil {
		return err
	}

	for began := time.Now(); time.Since(began) < stopWait; time.Sleep(200 * time.Millisecond) {
		if alive, _ := o.Dir.Alive(); alive {
			continue
		}

		if killed, err := o.Dir.Read(daemon.StopReportFile); err == nil {
			o.rep.Warn(killedWarning + killed)
			os.Remove(o.Dir.Path(daemon.StopReportFile)) //nolint:errcheck // shown once; a left file shows again at the next stop
		}

		if message, err := o.Dir.Read(daemon.StopErrorFile); err == nil {
			return errors.New(message)
		}

		return nil
	}

	return fmt.Errorf("the daemon does not stop (see %s)", o.Dir.Path(state.DaemonLog))
}

// Remove removes the sandbox, the MCP servers, the images and the state of a
// stopped environment. The volumes stay: they hold the data of the user. It
// returns the steps done, or ErrRunning when the daemon runs.
//
// When the removal of the images fails, the steps done before come with the
// error. Other errors come alone.
func (e *Environment) Remove(ctx context.Context) ([]Step, error) {
	if alive, _ := e.Dir.Alive(); alive {
		return nil, fmt.Errorf("remove %s: %w", e.Spec.Name, ErrRunning)
	}

	volumes := slices.Sorted(maps.Keys(e.volumes(ctx)))

	var steps []Step

	done := func(kind, name, action, detail string, size int64) {
		steps = append(steps, Step{Outcome: OutcomeDone, Kind: kind, Name: name, Action: action, Detail: detail, Bytes: size})
	}

	if sandboxStatus(ctx, e.Spec.Name) != sandboxAbsent {
		if err := sandbox.Remove(ctx, e.Spec.Name, e.runningUser()); err != nil {
			return nil, err
		}

		done("Sandbox", e.Spec.Name, "Removed", "", 0)
	}

	mcp.RemoveServers(ctx, e.Spec)

	size := imageBytes() // before the removal: a removed image has no size

	refs, err := images.remove(e.Dir)
	for _, ref := range refs {
		done("Image", image.Name(e.Dir, ref), "Removed", "", size[ref])
	}

	if err != nil {
		return steps, err
	}

	e.forgetLoginKey()

	if err := os.RemoveAll(string(e.Dir)); err != nil {
		return nil, err
	}

	for _, ref := range images.prune(e.Dir) {
		done("Image", image.Name(e.Dir, ref), "Removed", "left by a rebuild", size[ref])
	}

	done("State", e.Spec.Name, "Removed", "", 0)

	if len(volumes) > 0 {
		steps = append(steps, Step{Outcome: OutcomeWarned, Kind: "Volume", Name: strings.Join(volumes, ", "), Action: "Kept", Detail: "la-boiste volume ls"})
	}

	return steps, nil
}

// Revive makes sure that the daemon runs, for the SSH ProxyCommand. It restarts
// a dead daemon as the last start left it: the daemon reads the frozen copy, so
// a changed file applies nothing and builds nothing. isOlder reports such a
// file. It waits until the daemon is ready.
func (e *Environment) Revive() (isOlder bool, err error) {
	// A state directory that does not exist has no rebuild: the next steps
	// report what is missing.
	if e.Dir.Exists("") {
		unlock, err := e.Dir.LockRevive()
		if err != nil {
			return false, err
		}
		defer unlock()
	}

	if alive, _ := e.Dir.Alive(); !alive {
		if !e.Dir.Exists(state.Frozen) {
			return false, fmt.Errorf("%s never started: run la-boiste start", e.Spec.Name)
		}

		isOlder = e.configChanged(false)

		if err := e.spawn(); err != nil {
			return false, err
		}
	}

	return isOlder, e.Dir.WaitReady(context.Background(), readyWait)
}

// spawn runs the daemon in its own session, with no terminal: the current
// executable with the arguments "daemon <state directory>". The command line
// must route them to RunDaemon. The daemon keeps the environment variables of
// the caller (SSH_AUTH_SOCK, the variables of "from: env" sources).
func (e *Environment) spawn() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}

	log, err := os.OpenFile(e.Dir.Path(state.DaemonLog), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}

	defer func() { _ = log.Close() }() // the daemon has its own copy of the file

	// What an older daemon left must not answer for the new one: a ready file
	// would let ssh in before the sandbox is ready.
	os.Remove(e.Dir.Path(state.Ready))      //nolint:errcheck // absent is fine
	os.Remove(e.Dir.Path(state.StartError)) //nolint:errcheck // absent is fine

	// The daemon outlives this process: no context may stop it.
	cmd := exec.Command(exe, "daemon", string(e.Dir)) //nolint:noctx // see above
	cmd.Stdout, cmd.Stderr = log, log

	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}

	return cmd.Process.Release()
}

// loginKey makes the login key of the environment, authorizes it in msb, and
// writes the SSH configuration. It never edits ~/.ssh.
func (e *Environment) loginKey(ctx context.Context) error {
	key := e.Dir.Path(state.LoginKey)
	if !e.Dir.Exists(state.LoginKey) {
		keygen := exec.CommandContext(ctx, "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "la-boiste:"+e.Spec.Name, "-f", key)
		if out, err := keygen.CombinedOutput(); err != nil {
			return fmt.Errorf("ssh-keygen: %w: %s", err, out)
		}
	}

	if err := msb.AuthorizeKey(ctx, key+".pub"); err != nil {
		return err
	}

	// The host key of the msb SSH server: made once, put in each new sandbox.
	if !e.Dir.Exists(state.HostKey) {
		keygen := exec.CommandContext(ctx, "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "la-boiste-host:"+e.Spec.Name, "-f", e.Dir.Path(state.HostKey))
		if out, err := keygen.CombinedOutput(); err != nil {
			return fmt.Errorf("ssh-keygen: %w: %s", err, out)
		}
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}

	conf := fmt.Sprintf("Host %s\n  User %s\n  ProxyCommand %q -c %q connect\n  UserKnownHostsFile %q\n"+
		"  StrictHostKeyChecking accept-new\n  LogLevel ERROR\n  IdentityFile %q\n  IdentitiesOnly yes\n",
		e.Spec.Name, e.Spec.Sandbox.Login(), exe, e.File, e.Dir.Path("known_hosts"), key)

	return e.Dir.WriteFile(state.SSHConfig, []byte(conf))
}

// forgetLoginKey removes the public key of the environment from the
// authorized keys of msb. It does its best: a missing key or file is no error,
// and the state directory goes anyway.
func (e *Environment) forgetLoginKey() {
	pub, err := os.ReadFile(e.Dir.Path(state.LoginKey) + ".pub")
	if err != nil {
		return
	}

	_ = msb.ForgetKey(pub) // best effort, see above
}

// volumes is the set of the msb volumes of the environment, by their name in
// the configuration (see hostVolumes). When msb cannot list them, the set is
// empty.
func (e *Environment) volumes(ctx context.Context) map[string]bool {
	out := map[string]bool{}

	all, _ := hostVolumes(ctx, e.Spec.Name) // see above
	for name := range all {
		out[name] = true
	}

	return out
}

// restartDeadServers asks the daemon pid to run its dead HTTP servers again.
func (o *operation) restartDeadServers(ctx context.Context, pid int) {
	answer, err := askDaemon(ctx, o.Dir)
	if err != nil {
		return // status tells why the daemon does not answer
	}

	var dead []string

	for _, h := range answer.Services {
		for _, srv := range h.Servers {
			// Only a daemon that knows the signal sets HTTP.
			if srv.HTTP && srv.State == state.ServerDead {
				dead = append(dead, srv.Name)
			}
		}
	}

	if len(dead) == 0 || pid <= 0 {
		return
	}

	if err := syscall.Kill(pid, syscall.SIGUSR2); err != nil {
		o.rep.Warn("could not start the MCP servers again: " + err.Error())

		return
	}

	o.rep.Warn(grammar.Word(len(dead), "MCP server") + " " + strings.Join(dead, ", ") + " did not run: starting again (see la-boiste status)")
}
