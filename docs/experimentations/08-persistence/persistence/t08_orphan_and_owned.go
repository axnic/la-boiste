package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"la-boiste/experimentations/persistence/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

// OrphanAndOwned is T8: an orphan volume is kept and listed; an owned volume
// is removed with its sandbox.
type OrphanAndOwned struct{ base }

var _ = experiment.Register(&OrphanAndOwned{base{Info: experiment.Info{
	ID: "T8", Name: "orphan-and-owned", Domain: "lifecycle",
	Description: "Sandbox with the named dir volumes t8-keep and t8-orphan and one owned volume; a file in each. t8-orphan removed from the CUE, sandbox recreated: t8-orphan is in msb volume ls, keeps its file (mounted in a test sandbox), and the program lists it as an orphan (not t8-keep). The owned volume is in the sandbox directory of microsandbox and is gone after the sandbox is removed.",
}}})

func (x *OrphanAndOwned) Run(e *experiment.E) {
	x.dropVolumes("t8-keep", "t8-orphan")
	var ref string
	if e.Step("image", func() (err error) { ref, err = x.image(e, "docker", "a"); return }) != nil {
		return
	}
	all := map[string]spec.Volume{
		"/home/agent/keep":   {Named: "t8-keep", Kind: "dir"},
		"/home/agent/orphan": {Named: "t8-orphan", Kind: "dir"},
		"/home/agent/cache":  {Owned: true, Kind: "dir"},
	}
	sb := sbSpec{name: "t8", image: ref, vols: all}
	var env *engineEnv
	data := "lb-t8-" + randHex(4)
	if e.Step("start-with-volumes", func() (err error) {
		if env, err = x.start(e, sb); err != nil {
			return err
		}
		return agentOK(e, env, "for d in keep orphan cache; do echo "+data+" > $d/t8.txt; done")
	}) != nil {
		return
	}
	// The owned volume is under the sandbox directory of microsandbox.
	home, _ := os.UserHomeDir()
	ownedDir := filepath.Join(home, ".microsandbox", "sandboxes", "lb-ps-t8", "owned-volumes")
	if e.Step("owned-on-host", func() error {
		es, err := os.ReadDir(ownedDir)
		if err != nil || len(es) == 0 {
			return fmt.Errorf("no owned volume in ~/.microsandbox/sandboxes/lb-ps-t8/owned-volumes: %s", maskErr(err))
		}
		e.Log("owned volume on the host: ~/.microsandbox/sandboxes/lb-ps-t8/owned-volumes/%s", es[0].Name())
		return nil
	}) != nil {
		return
	}
	kept := map[string]spec.Volume{"/home/agent/keep": all["/home/agent/keep"], "/home/agent/cache": all["/home/agent/cache"]}
	if e.Step("remove-from-cue", func() (err error) {
		sb.vols = kept
		if env, err = x.rebuild(e, env, sb, ref); err != nil {
			return err
		}
		// Record: an owned volume belongs to one sandbox, so a rebuild (a new
		// sandbox) gets a new, empty one.
		r, err := sh(e, env, "test -e /home/agent/cache/t8.txt", 30*time.Second)
		if err != nil {
			return err
		}
		e.Log("after the rebuild, the file of the owned volume exists: %v", r.Code == 0)
		e.Measure("owned-survives-rebuild", b2f(r.Code == 0), "bool")
		return nil
	}) != nil {
		return
	}
	e.Step("orphan-exists", func() error {
		vs, err := volumesOf()
		if err != nil {
			return err
		}
		if !slices.Contains(vs, volName("t8-orphan")) {
			return fmt.Errorf("lb-ps-t8-orphan not in msb volume ls: %v", vs)
		}
		return nil
	})
	e.Step("orphan-keeps-data", func() error {
		t, err := x.start(e, sbSpec{name: "t8-check", image: ref, vols: map[string]spec.Volume{"/home/agent/orphan": all["/home/agent/orphan"]}})
		if err != nil {
			return err
		}
		defer t.close()
		return fileIs(e, t, "/home/agent/orphan/t8.txt", data, "agent")
	})
	e.Step("program-lists-orphan", func() error {
		vs, err := volumesOf()
		if err != nil {
			return err
		}
		o := orphans(kept, vs)
		e.Log("orphans for the CUE of T8: %v", o)
		if !slices.Contains(o, volName("t8-orphan")) || slices.Contains(o, volName("t8-keep")) {
			return fmt.Errorf("orphan list %v: want lb-ps-t8-orphan and not lb-ps-t8-keep", o)
		}
		return nil
	})
	e.Step("owned-removed", func() error {
		env.close()
		if _, err := os.Stat(ownedDir); !os.IsNotExist(err) {
			return fmt.Errorf("the owned volume is still on the host (stat: %s)", maskErr(err))
		}
		vs, err := volumesOf()
		if err != nil {
			return err
		}
		if !slices.Contains(vs, volName("t8-keep")) {
			return fmt.Errorf("control: the named volume t8-keep is gone with the sandbox")
		}
		return nil
	})
}

// maskErr is the text of err with the host paths masked (nil: "none").
func maskErr(err error) string {
	if err == nil {
		return "none"
	}
	return mask(err.Error())
}
