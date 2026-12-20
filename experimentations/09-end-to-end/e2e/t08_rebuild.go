package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"la-boiste/experimentations/endtoend/internal/spec"
	"la-boiste/experimentations/endtoend/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// Rebuild is T8: step 6 of the PRD plan. A file in a declared volume stays,
// a file elsewhere disappears; the session goes on after the rebuild.
type Rebuild struct{ base }

var _ = experiment.Register(&Rebuild{base{Info: experiment.Info{
	ID: "T8", Name: "rebuild", Domain: "rebuild",
	Description: "Marks: a file in /home/agent/work (volume), files in /home/agent and /opt (not volumes). Template b (one more package, jq) is built; lbhost down (engines stopped, sync), VM removed, lbhost up with image b. Then: the volume file stays, the other files are gone, jq is there; the Orca server is deployed again (its deploy dir is gone) and finds its repo and worktree; the worktree keeps the signed commit, and a new commit is signed, pushed and verified on the host; the MCP answers through the new VM; docker has alpine without a new pull and the compose volume keeps its file.",
	DependsOn:   []string{"T2"},
}}})

func (x *Rebuild) Run(e *experiment.E) {
	v, err := need(e)
	if e.Step("sandbox", func() error { return err }) != nil {
		return
	}
	keep, drop := "keep-"+randHex(6), "drop-"+randHex(6)
	if e.Step("write-marks", func() error {
		if _, err := W.ssh(e, fmt.Sprintf("echo %s > /home/agent/work/mark && echo %s > /home/agent/mark", keep, drop), time.Minute); err != nil {
			return err
		}
		_, err := rootOK(e, v, "echo "+drop+" > /opt/mark")
		return err
	}) != nil {
		return
	}
	v.Close()
	if e.Step("build-image-b", func() error {
		b, err := readCUE("template_b.cue")
		if err != nil {
			return err
		}
		sb, err := spec.ParseSandbox(append(W.srcs, b)...)
		if err != nil {
			return err
		}
		return buildImage(e, sb, imageRef("b"))
	}) != nil {
		return
	}
	if e.Step("down-and-remove-vm", func() error {
		if W.orca != nil {
			W.orca.close()
			W.orca = nil
		}
		start := time.Now()
		out, err := W.lbhost("down")
		e.Log("lbhost down in %d ms: %s", time.Since(start).Milliseconds(), mask(out))
		// Agent processes that ignored TERM and got KILL (lbhost down, stderr).
		for _, l := range strings.Split(out, "\n") {
			if i := strings.Index(l, "killed after "); i >= 0 {
				e.Log("down: agent processes killed: %s", mask(l[i:]))
				break // lbhost prints it on stderr and in its summary line
			}
		}
		if err != nil {
			return fmt.Errorf("down: %v: %s", err, mask(out))
		}
		e.Measure("down-ms", float64(time.Since(start).Milliseconds()), "ms")
		return vm.Remove(bg, agentVM)
	}) != nil {
		return
	}
	if e.Step("up-with-image-b", func() error {
		W.cfg.Image = imageRef("b")
		nv, d, err := W.up(e)
		if err != nil {
			return err
		}
		e.Measure("rebuild-up-ms", float64(d.Milliseconds()), "ms")
		v = nv
		return nil
	}) != nil {
		return
	}
	e.Step("volume-file-stays", func() error {
		out, err := W.ssh(e, "cat /home/agent/work/mark", time.Minute)
		if err == nil && out != keep {
			err = fmt.Errorf("mark %q, want %q", out, keep)
		}
		return err
	})
	e.Step("other-files-gone", func() error {
		out, err := rootOK(e, v, "for f in /home/agent/mark /opt/mark; do test -e $f && echo $f; done; true")
		if err == nil && out != "" {
			err = fmt.Errorf("still there: %s", out)
		}
		return err
	})
	e.Step("new-image-in-use", func() error { _, err := W.ssh(e, "jq --version", time.Minute); return err })
	e.Step("docker-cache-kept", func() error {
		_, err := rootOK(e, v, "docker image inspect alpine:3.21 --format '{{.Id}}'")
		return err
	})
	e.Step("compose-volume-kept", func() error {
		if composeData == "" {
			return errors.New("T5 wrote no data")
		}
		out, err := W.ssh(e, "docker run --rm -v e2e_data:/data alpine:3.21 cat /data/f", 2*time.Minute)
		if err == nil && out != composeData {
			err = fmt.Errorf("compose volume %q, want %q", out, composeData)
		}
		return err
	})
	if e.Step("orca-deployed-again", func() error {
		if out, err := W.ssh(e, "test -e "+orcaRemote+" && echo present || echo absent", time.Minute); err != nil || out != "absent" {
			return fmt.Errorf("deploy dir after rebuild: %q %v (want absent: not a volume)", out, err)
		}
		d, err := W.deployOrca(e)
		if err == nil {
			e.Measure("orca-redeploy-ms", float64(d.Milliseconds()), "ms")
		}
		return err
	}) != nil {
		return
	}
	e.Step("orca-finds-worktree", func() error {
		if worktree == "" {
			return errors.New("T3 made no worktree")
		}
		r, err := W.orca.cli(e, "worktree", "list")
		if err != nil {
			return err
		}
		if !strings.Contains(fmt.Sprint(r), worktree) {
			return fmt.Errorf("worktree %s not listed after the rebuild", worktree)
		}
		return nil
	})
	e.Step("worktree-keeps-signed-commit", func() error {
		term, err := W.orca.terminal(e, worktree)
		if err != nil {
			return err
		}
		out, code, err := W.orca.run(e, &W, term, "git log -1 --format=%s", 2*time.Minute)
		if err == nil && (code != 0 || !strings.Contains(out, "e2e: signed by the host agent")) {
			err = fmt.Errorf("exit %d: %q", code, out)
		}
		if err == nil {
			rebuildTerm = term
		}
		return err
	})
	e.Step("new-signed-commit-after-rebuild", func() error {
		// The filtered agent and /etc/gitconfig of the new VM sign again; the
		// host verifies the pushed commit with K1 (control: K2 fails).
		if rebuildTerm == "" {
			return errors.New("no Orca terminal after the rebuild")
		}
		out, code, err := W.orca.run(e, &W, rebuildTerm, "git commit -q --allow-empty -m 'e2e: signed after the rebuild' && git push -q origin HEAD:e2e", 3*time.Minute)
		if err != nil {
			return err
		}
		if code != 0 {
			return fmt.Errorf("exit %d: %s", code, out)
		}
		return verifyOnHost(e, "e2e")
	})
	e.Step("mcp-after-rebuild", func() error {
		m := W.mcps["tools"]
		if m == nil {
			return errors.New("no MCP VM")
		}
		out, err := W.ssh(e, fmt.Sprintf("curl -sS -m 30 -H 'content-type: application/json' -d %s http://127.0.0.1:%d%s", rpcBody("initialize", map[string]any{}), m.vsock, m.path), time.Minute)
		if err == nil && !strings.Contains(out, `"mcptest"`) {
			err = fmt.Errorf("initialize after the rebuild: %q", out)
		}
		return err
	})
}

// rebuildTerm is the Orca terminal of the worktree after the rebuild.
var rebuildTerm string
