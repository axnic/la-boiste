package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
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
	for _, v := range slices.Sorted(maps.Keys(e.volumeSet(ctx))) {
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

// uptime is how long the daemon has run, in words: "12 minutes".
func (e *environment) uptime() string { return uptime(e.dir) }

func uptime(d state.Dir) string {
	st, err := os.Stat(d.F(state.Ready))
	if err != nil {
		return "a moment"
	}
	return words(time.Since(st.ModTime()))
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

func (e *environment) remove() error {
	ctx := context.Background()
	if alive, _ := e.dir.Alive(); alive {
		return &ui.Error{Msg: fmt.Sprintf("%s is running", e.spec.Name), Word: e.spec.Name, Tip: fmt.Sprintf("run 'la-boiste stop %s' first", e.spec.Name), Code: 1}
	}
	vols := slices.Sorted(maps.Keys(e.volumeSet(ctx)))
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
