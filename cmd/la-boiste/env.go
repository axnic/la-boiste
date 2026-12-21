package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/state"
	"la-boiste/internal/ui"
)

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
	file, _ := state.ReadTrim(dir.F(fileRecord))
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

// configChanged reports a file that changed since the last start (never: the
// answer for an environment that was never started).
func (e *environment) configChanged(never bool) bool {
	frozen, _ := os.ReadFile(e.dir.F(state.Frozen))
	if len(frozen) == 0 {
		return never
	}
	return !bytes.Equal(frozen, e.json)
}

// frozen is the configuration of the last start (nil: never started).
func (e *environment) frozen() *config.Spec {
	old, _, err := config.ReadFrozen(e.dir.F(state.Frozen))
	if err != nil {
		return nil
	}
	return old
}
