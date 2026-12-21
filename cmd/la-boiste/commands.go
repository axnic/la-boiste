package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"
	"golang.org/x/term"

	"la-boiste/internal/approve"
	"la-boiste/internal/config"
	"la-boiste/internal/daemon"
	"la-boiste/internal/image"
	"la-boiste/internal/lock"
	"la-boiste/internal/plan"
	"la-boiste/internal/state"
	"la-boiste/internal/ui"
)

// usageError is a wrong command line: exit code 2.
type usageError struct{ msg string }

func (u usageError) Error() string { return u.msg }

// parseFlags parses the flags of a subcommand and rejects extra arguments.
func parseFlags(name string, args []string, maxArgs int, def func(*flag.FlagSet)) ([]string, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if def != nil {
		def(fs)
	}
	if err := fs.Parse(args); err != nil {
		bad, ok := strings.CutPrefix(err.Error(), "flag provided but not defined: ")
		if !ok {
			return nil, &ui.Error{Msg: err.Error(), Usage: usageOf(name), Code: 2}
		}
		var names []string
		fs.VisitAll(func(f *flag.Flag) { names = append(names, "--"+f.Name) })
		bad = "--" + strings.TrimLeft(bad, "-")
		return nil, &ui.Error{Msg: fmt.Sprintf("unexpected argument '%s' found", bad), Word: bad, Tip: similarTip("argument", bad, names), Usage: usageOf(name), Code: 2}
	}
	if fs.NArg() > maxArgs {
		return nil, &ui.Error{Msg: fmt.Sprintf("unexpected argument '%s' found", fs.Arg(maxArgs)), Word: fs.Arg(maxArgs), Usage: usageOf(name), Code: 2}
	}
	return fs.Args(), nil
}

// oneOf checks the value of --format.
func oneOf(name, flagName, v string, allowed ...string) error {
	for _, a := range allowed {
		if v == a {
			return nil
		}
	}
	return &ui.Error{Msg: fmt.Sprintf("invalid value '%s' for '--%s <%s>'", v, flagName, strings.ToUpper(flagName)), Word: v,
		Extra: "[possible values: " + strings.Join(allowed, ", ") + "]", Tip: similarTip("value", v, allowed), Usage: usageOf(name), Code: 2}
}

func isTerminal() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// opensHTTPS reports whether a rule lets the host be reached on port 443/tcp.
func opensHTTPS(rules []string, host string) bool {
	for _, r := range rules {
		if strings.HasSuffix(r, "/udp") {
			continue
		}
		t, port, hasPort := strings.Cut(r, ":")
		if hasPort && port != "443" {
			continue
		}
		if t == host || strings.HasPrefix(t, "*.") && strings.HasSuffix(host, t[1:]) {
			return true
		}
	}
	return false
}

// --- plan ---------------------------------------------------------------------

func (e *environment) plan(args []string) error {
	var dark, light, all bool
	var format string
	if _, err := parseFlags("plan", args, 0, func(fs *flag.FlagSet) {
		fs.StringVar(&format, "format", "human", "")
		fs.BoolVar(&dark, "dark", false, "")
		fs.BoolVar(&light, "light", false, "")
		fs.BoolVar(&all, "all", false, "")
	}); err != nil {
		return err
	}
	if err := oneOf("plan", "format", format, "human", "mermaid", "svg"); err != nil {
		return err
	}
	if dark && light {
		return usageError{"plan: --dark and --light exclude each other"}
	}
	if format != "human" { // a drawing, with the changes since the last start
		return e.visual(format, dark)
	}
	if dark || light {
		return &ui.Error{Msg: "'--dark' and '--light' draw a diagram", Tip: "use them with '--format mermaid' or '--format svg'", Usage: usageOf("plan"), Code: 2}
	}
	return e.printPlan(all)
}

// printPlan writes the plan on the standard output: the changes since the last
// start, or all of it.
func (e *environment) printPlan(all bool) error {
	lk, err := lock.Load(lock.Path(e.file))
	if err != nil {
		return err
	}
	approved, err := approve.Load(e.dir)
	if err != nil {
		return err
	}
	plan.Render(e.ui.Out, e.spec, e.frozen(), lk, approved, e.planOptions(e.ui.Pen, all))
	return nil
}

// --- approval and lock (start, rebuild) ---------------------------------------

// resolveHostKeys resolves the "auto" host keys that the lock file lacks (all
// of them with all) and shows their fingerprints.
func (e *environment) resolveHostKeys(ctx context.Context, all bool) error {
	path := lock.Path(e.file)
	lk, err := lock.Load(path)
	if err != nil {
		return err
	}
	var todo []string
	for d, v := range plan.KnownHosts(e.spec) {
		if v == "auto" && (all || len(lk.KnownHosts[d]) == 0) {
			todo = append(todo, d)
		}
	}
	sort.Strings(todo)
	for _, d := range todo {
		if err := lk.Resolve(ctx, d); err != nil {
			return err
		}
		for _, k := range lk.KnownHosts[d] {
			e.ui.Info(fmt.Sprintf("%s: %s %s", d, k.Type, k.Fingerprint))
		}
	}
	if len(todo) == 0 {
		return nil
	}
	e.ui.Info(fmt.Sprintf("recorded in %s - check the fingerprints", path))
	return lk.Save(path)
}

// --- status -------------------------------------------------------------------

type staleItem struct {
	Item   string `json:"item"`
	Reason string `json:"reason"`
}

type statusDoc struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	Daemon struct {
		Running bool `json:"running"`
		PID     int  `json:"pid"`
	} `json:"daemon"`
	Ready   bool              `json:"ready"`
	Images  map[string]string `json:"images"` // reference, missing, stale or current
	Sandbox string            `json:"sandbox"`
	Stale   []staleItem       `json:"stale"`
}

func (e *environment) statusDoc() statusDoc {
	var s statusDoc
	s.Name, s.File = e.spec.Name, e.file
	s.Daemon.Running, s.Daemon.PID = e.dir.Alive()
	s.Ready = e.dir.Exists(state.Ready)
	s.Sandbox = daemon.Status(context.Background(), e.spec.Name)
	s.Stale = []staleItem{}
	if frozen, _ := os.ReadFile(e.dir.F(state.Frozen)); len(frozen) > 0 && string(frozen) != string(e.json) {
		s.Stale = append(s.Stale, staleItem{"configuration", "the file changed since start: run la-boiste start"})
	}
	if e.sandboxStale(s.Sandbox) {
		s.Stale = append(s.Stale, staleItem{"sandbox", staleMsg})
	}
	s.Images = map[string]string{}
	o := e.imageOptions()
	s.Images[image.Sandbox], _ = image.State(e.dir, image.Sandbox, e.spec.Sandbox.Image, o)
	for n, srv := range e.spec.Toolset.MCP.Servers {
		s.Images["mcp-"+n], _ = image.State(e.dir, "mcp-"+n, srv.Image, o)
	}
	imgs := e.staleImages()
	for _, n := range keys(imgs) {
		s.Stale = append(s.Stale, staleItem{"image " + n, "its inputs changed: la-boiste start rebuilds it"})
	}
	return s
}

const staleMsg = "sandbox is stale: la-boiste start recreates it"

// sandboxStale reports a sandbox created with another configuration: msb
// applies the network, resources, mounts and env only at creation.
func (e *environment) sandboxStale(status string) bool {
	h, err := os.ReadFile(e.dir.F(state.SandboxHash))
	return err == nil && status != "absent" && strings.TrimSpace(string(h)) != e.spec.SandboxHash()
}

// warnStale tells, on stderr, that start keeps the old sandbox.
func (e *environment) warnStale() {
	if e.sandboxStale(daemon.Status(context.Background(), e.spec.Name)) {
		e.ui.Warn(staleMsg)
	}
}

func (e *environment) status(args []string) error {
	var format string
	if _, err := parseFlags("status", args, 0, func(fs *flag.FlagSet) { fs.StringVar(&format, "format", "human", "") }); err != nil {
		return err
	}
	if err := oneOf("status", "format", format, "human", "json"); err != nil {
		return err
	}
	s := e.statusDoc()
	if format == "json" {
		return e.ui.JSON(s)
	}
	up := s.Daemon.Running && s.Ready
	verdict := e.ui.Pen.S("2", "stopped")
	switch {
	case up && len(s.Stale) == 0:
		verdict = e.ui.Pen.S("1;32", "running") + ", up " + e.uptime() + ", " + e.ui.Pen.S("32", "up to date")
	case up:
		verdict = e.ui.Pen.S("1;32", "running") + ", up " + e.uptime() + ", " + e.ui.Pen.S("1;33", fmt.Sprintf("%d change(s) to apply", len(s.Stale)))
	case s.Daemon.Running:
		verdict = e.ui.Pen.S("1;33", "starting")
	}
	fmt.Fprintf(e.ui.Out, "%s  %s\n\n", e.ui.Pen.S("1", s.Name), verdict)
	var steps []ui.Step
	if s.Daemon.Running {
		steps = append(steps, step(ui.Done, "Daemon", "", "running", fmt.Sprintf("pid %d", s.Daemon.PID)))
	} else {
		steps = append(steps, step(ui.Skip, "Daemon", "", "not running", ""))
	}
	sym, ok := map[string]ui.Symbol{"running": ui.Done, "stopped": ui.Skip, "absent": ui.Skip}[s.Sandbox]
	if !ok {
		sym = ui.Warn
	}
	sbx := step(sym, "Sandbox", "", s.Sandbox, "")
	for _, st := range s.Stale {
		if st.Item == "sandbox" {
			sbx.Sym, sbx.Extra = ui.Warn, "its configuration changed: start recreates it"
		}
	}
	steps = append(steps, sbx)
	for _, n := range keys(s.Images) {
		sy, v, d := ui.Done, "up to date", image.Built(e.dir, n)
		if len(d) > 12 {
			d = d[:12]
		}
		switch s.Images[n] {
		case "reference":
			sy, v, d = ui.Skip, "existing", "nothing to build"
		case "missing":
			sy, v, d = ui.Skip, "not built", "start builds it"
		case "stale":
			sy, v, d = ui.Warn, "stale", "its inputs changed"
		}
		steps = append(steps, step(sy, "Image", n, v, d))
	}
	for _, st := range s.Stale {
		if st.Item == "configuration" {
			steps = append(steps, step(ui.Warn, "Config", "", "changed", "the file changed since the start"))
		}
	}
	e.ui.Steps(steps...)
	switch {
	case len(s.Stale) > 0:
		fmt.Fprintf(e.ui.Out, "\n  %s   show the changes\n  %s  apply them\n", e.ui.Pen.S("1;34", "la-boiste plan "+s.Name), e.ui.Pen.S("1;34", "la-boiste start "+s.Name))
	case !up:
		fmt.Fprintf(e.ui.Out, "\n  %s\n", e.ui.Pen.S("1;34", "la-boiste start "+s.Name))
	}
	return nil
}

// --- list ---------------------------------------------------------------------

type listItem struct {
	Name    string `json:"name"`
	File    string `json:"file"`
	Status  string `json:"status"` // running, stopped, starting or never-started
	Running bool   `json:"running"`
	Ready   bool   `json:"ready"`
	Sandbox string `json:"sandbox"`
	Changes int    `json:"changes"` // to apply at the next start (-1: the file is gone)
}

func list(u *ui.UI, args []string) error {
	var format string
	var quiet bool
	if _, err := parseFlags("list", args, 0, func(fs *flag.FlagSet) {
		fs.StringVar(&format, "format", "human", "")
		fs.BoolVar(&quiet, "q", false, "")
	}); err != nil {
		return err
	}
	if err := oneOf("list", "format", format, "human", "json"); err != nil {
		return err
	}
	items := []listItem{}
	for _, name := range environmentNames() {
		d, _ := state.Open(name)
		it := listItem{Name: name}
		b, _ := os.ReadFile(d.F(fileRecord))
		it.File = strings.TrimSpace(string(b))
		it.Running, _ = d.Alive()
		it.Ready = d.Exists(state.Ready)
		it.Sandbox = daemon.Status(context.Background(), name)
		switch {
		case it.Running && it.Ready:
			it.Status = "running"
		case it.Running:
			it.Status = "starting"
		case d.Exists(state.Frozen):
			it.Status = "stopped"
		default:
			it.Status = "never-started"
		}
		it.Changes = -1
		if env, err := byName(name, "status"); err == nil {
			it.Changes = len(env.statusDoc().Stale)
		}
		items = append(items, it)
	}
	switch {
	case quiet:
		for _, it := range items {
			fmt.Fprintln(u.Out, it.Name)
		}
		return nil
	case format == "json":
		return u.JSON(items)
	}
	rows := [][][2]string{{{"NAME", "1"}, {"STATUS", "1"}, {"CHANGES", "1"}, {"FILE", "1"}}}
	for _, it := range items {
		status := map[string]string{"running": "Up", "starting": "Starting", "stopped": "Stopped", "never-started": "Never started"}[it.Status]
		if it.Status == "running" {
			if env, err := byName(it.Name, "stop"); err == nil {
				status = "Up " + env.uptime()
			}
		}
		changes := [2]string{"-", "2"}
		switch {
		case it.Status == "never-started":
		case it.Changes == 0:
			changes = [2]string{"up to date", "32"}
		case it.Changes > 0:
			changes = [2]string{fmt.Sprintf("%d to apply", it.Changes), "1;33"}
		default:
			changes = [2]string{"file gone", "31"}
		}
		rows = append(rows, [][2]string{{it.Name, ""}, {status, ""}, changes, {home(it.File), ""}})
	}
	u.Table(rows)
	return nil
}

// --- rebuild ------------------------------------------------------------------

// fileRecord is the file of the state directory that remembers the path of the
// configuration, for list.
const fileRecord = "config_file"

// rebuild stops the environment, removes the sandbox, builds the images again
// and starts with a new sandbox. The volumes stay.
func (e *environment) rebuild(args []string) error {
	if _, err := parseFlags("rebuild", takeAllows(args), 0, nil); err != nil {
		return err
	}
	if err := e.checkOwner(); err != nil {
		return err
	}
	if err := e.validate("rebuild", func() map[string]string { return e.toBuild(nil) }, true); err != nil {
		return err
	}
	e.verb = "Rebuilding"
	return e.rebuildWith(nil, true, "")
}

// staleImages lists the images whose inputs changed since their build, by
// name: "sandbox" and "mcp-<server>". A Dockerfile or its context can change
// with no change of the configuration file.
func (e *environment) staleImages() map[string]bool {
	o := e.imageOptions()
	out := map[string]bool{}
	if s, err := image.Stale(e.dir, image.Sandbox, e.spec.Sandbox.Image, o); err == nil && s {
		out[image.Sandbox] = true
	}
	for n, srv := range e.spec.Toolset.MCP.Servers {
		if s, err := image.Stale(e.dir, "mcp-"+n, srv.Image, o); err == nil && s {
			out["mcp-"+n] = true
		}
	}
	return out
}

// rebuildWith stops, removes the sandbox (when newSandbox), rebuilds the images
// named in only (nil: all of them) and starts again. A MicroVM of an MCP server
// is made again at each start, so a new image of a server needs no new sandbox.
func (e *environment) rebuildWith(only map[string]bool, newSandbox bool, why string) error {
	ctx := context.Background()
	e.head()
	// The caller validated: a refusal must not leave the environment stopped.
	if alive, _ := e.dir.Alive(); alive || daemon.Status(ctx, e.spec.Name) == "running" {
		if err := e.stopSteps(); err != nil {
			return err
		}
	}
	if newSandbox {
		if daemon.Status(ctx, e.spec.Name) != "absent" {
			if err := daemon.Remove(ctx, e.spec.Name); err != nil {
				return err
			}
			e.say(step(ui.Done, "Sandbox", e.spec.Name, "Removed", why))
		}
		os.Remove(e.dir.F("known_hosts")) //nolint:errcheck // a new sandbox has a new host key
	}
	if err := e.resolveHostKeys(ctx, false); err != nil {
		return err
	}
	approve.Install(e.dir)
	if err := e.rebuildImages(ctx, only); err != nil {
		return err
	}
	return e.startWith()
}

func (e *environment) rebuildImages(ctx context.Context, only map[string]bool) error {
	for _, t := range e.imageTargets() {
		if t.img.Ref != "" || only != nil && !only[t.name] {
			continue
		}
		if err := e.buildOne(ctx, t, "rebuild"); err != nil {
			return err
		}
	}
	return nil
}

// --- volume -------------------------------------------------------------------

// volumes returns the msb volumes of this environment: "<name>_<volume>"
// (names hold no "_", so the prefix is exact), by their name in the file.
func (e *environment) volumes(ctx context.Context) (map[string]*ms.Volume, error) {
	all, err := ms.ListVolumes(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]*ms.Volume{}
	for _, v := range all {
		if n, ok := strings.CutPrefix(v.Name(), e.spec.Name+"_"); ok && !strings.Contains(n, "_") {
			out[n] = v
		}
	}
	return out, nil
}

// --- lock ---------------------------------------------------------------------

func (e *environment) lock(args []string) error {
	var update bool
	if _, err := parseFlags("lock", args, 0, func(fs *flag.FlagSet) { fs.BoolVar(&update, "update", false, "") }); err != nil {
		return err
	}
	if len(plan.KnownHosts(e.spec)) == 0 {
		e.ui.Info("no knownHosts in the file: nothing to resolve")
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := e.resolveHostKeys(ctx, update); err != nil {
		return err
	}
	e.ui.Info("Boistefile.lock is up to date (la-boiste lock --update resolves again)")
	return nil
}

// --- helpers ------------------------------------------------------------------

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// frozen is the configuration of the last start (nil: never started).
func (e *environment) frozen() *config.Spec {
	b, err := os.ReadFile(e.dir.F(state.Frozen))
	if err != nil {
		return nil
	}
	old := new(config.Spec)
	if json.Unmarshal(b, old) != nil {
		return nil
	}
	return old
}

// planOptions: colours on a terminal, unless NO_COLOR is set (--color decides
// otherwise); the hashes of the images.
func (e *environment) planOptions(p ui.Pen, all bool) plan.Options {
	return plan.Options{Color: bool(p), All: all, Images: e.imagesOnly, Dir: filepath.Dir(e.file), Hashes: e.imageHashes()}
}

// imageHashes gives, for each image built from a file, the hash of its inputs
// and the hash it was built with. A plan never runs a command: when a command
// gives an input (the git signing key), the hash is unknown.
func (e *environment) imageHashes() map[string]plan.ImageHash {
	out := map[string]plan.ImageHash{}
	for _, t := range e.imageTargets() {
		if t.img.Ref != "" {
			continue
		}
		h := plan.ImageHash{Built: image.Built(e.dir, t.name)}
		if m := t.img.Mise; m != nil && m.Git != nil && m.Git.Sign != nil && m.Git.Sign.From != nil && m.Git.Sign.From.Command != "" {
			h.Unknown = true
		} else if now, err := image.Hash(t.img, e.imageOptions()); err == nil {
			h.Now = now
		} else {
			h.Unknown = true // an input is missing (a host key to resolve)
		}
		out[t.name] = h
	}
	return out
}

// visual writes the plan graph on the standard output: Mermaid text, or the SVG
// that Pele draws from it (Pele needs Node). dark: for a dark background.
func (e *environment) visual(format string, dark bool) error {
	var buf strings.Builder
	plan.Visual(&buf, e.spec, e.frozen(), e.staleImages(), dark)
	if format == "mermaid" {
		fmt.Fprint(e.ui.Out, buf.String())
		return nil
	}
	svg, err := pele(plan.ForPele(buf.String()), dark)
	if err != nil {
		return err
	}
	fmt.Fprint(e.ui.Out, plan.PeleTheme(svg, dark))
	return nil
}

// peleScript reads a diagram on its input and writes the SVG.
const peleScript = `import {pathToFileURL} from "node:url";
import fs from "node:fs";
const {render} = await import(pathToFileURL(process.env.PELE_JS).href);
process.stdout.write(render(fs.readFileSync(0, "utf8")).svg);`

// pele draws the diagram with Pele, a Mermaid renderer that needs Node and the
// npm package "pele" (npm install -g pele). LB_PELE_ROOT names another
// node_modules folder.
func pele(diagram string, dark bool) (string, error) {
	node, err := exec.LookPath("node")
	if err != nil {
		return "", tipError("svg needs Node (it draws with Pele)", "install Node, or use '--format mermaid'")
	}
	root := os.Getenv("LB_PELE_ROOT")
	if root == "" {
		out, err := exec.Command("npm", "root", "-g").Output()
		if err != nil {
			return "", tipError("svg needs the npm package pele", "run 'npm install -g pele', or use '--format mermaid'")
		}
		root = strings.TrimSpace(string(out))
	}
	js := filepath.Join(root, "pele", "dist", "pele.js")
	if _, err := os.Stat(js); err != nil {
		return "", tipError("svg needs the npm package pele", "run 'npm install -g pele', or use '--format mermaid'")
	}
	cmd := exec.Command(node, "--input-type=module", "-e", peleScript)
	cmd.Env = append(os.Environ(), "PELE_JS="+js)
	cmd.Stdin = strings.NewReader(diagram)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("pele: %v", err)
	}
	return string(out), nil
}
