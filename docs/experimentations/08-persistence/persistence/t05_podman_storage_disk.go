package main

import (
	"fmt"
	"strings"
	"time"

	"la-boiste/experimentations/persistence/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

// PodmanStorageDisk is T5: the podman storage on a disk volume, rootless and
// root.
type PodmanStorageDisk struct{ base }

var _ = experiment.Register(&PodmanStorageDisk{base{Info: experiment.Info{
	ID: "T5", Name: "podman-storage-disk", Domain: "engine",
	Description: "Rootless: /home/agent/.local/share/containers on a disk volume (4G, given to agent). Root: /var/lib/containers on a disk volume (4G). For each: podman info shows the storage on the volume; pull alpine through the proxy (manifest request: control); rebuild (image b, same volume, new proxy): podman image inspect works and the new proxy log has no manifest request. Ownership: a file chowned to 123:456 in a podman volume (in the storage, on the disk volume; subordinate uids in rootless mode) keeps 123:456 after the rebuild.",
}}})

func (x *PodmanStorageDisk) Run(e *experiment.E) {
	for _, mode := range []struct{ engine, path, vol string }{
		{"podman", "/home/agent/.local/share/containers", "t5-rootless"},
		{"podman-root", "/var/lib/containers", "t5-root"},
	} {
		x.dropVolumes(mode.vol)
		var refA, refB string
		if e.Step("images-"+mode.engine, func() (err error) {
			if refA, err = x.image(e, mode.engine, "a"); err != nil {
				return err
			}
			refB, err = x.image(e, mode.engine, "b")
			return err
		}) != nil {
			continue
		}
		sb := sbSpec{name: mode.vol, engine: mode.engine, image: refA, vols: map[string]spec.Volume{
			mode.path: {Named: mode.vol, Kind: "disk", Size: "4G"},
		}}
		var env *engineEnv
		info := func() error {
			r, err := asAgent(e, env, "podman info --format 'graphroot={{.Store.GraphRoot}} driver={{.Store.GraphDriverName}} rootless={{.Host.Security.Rootless}}'", 2*time.Minute)
			if err := ok(r, err); err != nil {
				return err
			}
			e.Log("%s: %s", mode.engine, strings.TrimSpace(r.Stdout))
			if !strings.Contains(r.Stdout, "graphroot="+mode.path) {
				return fmt.Errorf("storage not on the volume %s: %s", mode.path, strings.TrimSpace(r.Stdout))
			}
			return nil
		}
		if e.Step("start-"+mode.engine, func() (err error) {
			if env, err = x.start(e, sb); err != nil {
				return err
			}
			return info()
		}) != nil {
			continue
		}
		if e.Step("pull-through-proxy-"+mode.engine, func() error {
			if err := agentOK(e, env, "podman pull docker.io/library/"+hubRef); err != nil {
				return err
			}
			if manifests(env) == 0 {
				return fmt.Errorf("control: no manifest request in the proxy log")
			}
			return nil
		}) != nil {
			continue
		}
		// The ownership of the files in the storage: a runtime that resets
		// the owners (a recursive chown) breaks the subordinate uids.
		owner := func() (string, error) {
			r, err := asAgent(e, env, "podman run --rm -v lbown:/v docker.io/library/"+hubRef+" stat -c %u:%g /v/f", 2*time.Minute)
			if err := ok(r, err); err != nil {
				return "", err
			}
			return strings.TrimSpace(r.Stdout), nil
		}
		if e.Step("chown-in-storage-"+mode.engine, func() error {
			if err := agentOK(e, env, "podman volume create lbown && podman run --rm -v lbown:/v docker.io/library/"+hubRef+" sh -c 'touch /v/f && chown 123:456 /v/f'"); err != nil {
				return err
			}
			if o, err := owner(); err != nil || o != "123:456" {
				return fmt.Errorf("control: owner %q, want 123:456 (%v)", o, err)
			}
			return nil
		}) != nil {
			continue
		}
		if e.Step("rebuild-"+mode.engine, func() (err error) {
			if env, err = x.rebuild(e, env, sb, refB); err != nil {
				return err
			}
			return info()
		}) != nil {
			continue
		}
		e.Step("owner-kept-"+mode.engine, func() error {
			o, err := owner()
			if err != nil {
				return err
			}
			if o != "123:456" {
				return fmt.Errorf("owner %q after the rebuild, want 123:456", o)
			}
			return nil
		})
		e.Step("image-still-there-"+mode.engine, func() error {
			return agentOK(e, env, "podman image inspect docker.io/library/"+hubRef+" --format '{{.Id}}' && podman run --rm docker.io/library/"+hubRef+" echo lb-run-ok")
		})
		e.Step("no-new-pull-"+mode.engine, func() error {
			if n := manifests(env); n != 0 {
				return fmt.Errorf("%d manifest requests after the rebuild", n)
			}
			return nil
		})
	}
}
