package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"la-boiste/cmd/la-boiste/approval"
	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/image"
	"la-boiste/internal/plan"
	"la-boiste/internal/render"
)

func (e *environment) plan(format string, dark, light, all bool) error {
	if dark && light {
		return badUsage("plan: --dark and --light exclude each other")
	}
	if format != "human" { // a drawing, with the changes since the last start
		return e.visual(format, dark)
	}
	if dark || light {
		return usageErr("la-boiste plan [NAME] [OPTIONS]", "'--dark' and '--light' draw a diagram", "", "use them with '--format mermaid' or '--format svg'")
	}
	return e.printPlan(all)
}

// printPlan writes the plan on the standard output: the changes since the last
// start, or all of it.
func (e *environment) printPlan(all bool) error {
	lk, err := lockfile.Load(lockfile.Path(e.file))
	if err != nil {
		return err
	}
	approved, err := approval.Load(e.dir)
	if err != nil {
		return err
	}
	e.renderPlan(e.ui.Out, e.ui.Pen, lk, approved, all)
	return nil
}

// renderPlan writes the plan on w, painted with pen: colours on a terminal,
// unless NO_COLOR is set (--color decides otherwise).
func (e *environment) renderPlan(w io.Writer, pen render.Pen, lk *lockfile.Lock, approved map[string]bool, all bool) {
	p := plan.Diff(e.spec, e.frozen(), lk, e.imageHashes(), filepath.Dir(e.file))
	render.PlanText(w, p, pen, render.PlanOptions{All: all, Images: e.imagesOnly, Approved: approved})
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
	render.Mermaid(&buf, plan.NewDiagram(e.spec, e.frozen(), e.staleImages()), dark)
	if format == "mermaid" {
		fmt.Fprint(e.ui.Out, buf.String())
		return nil
	}
	svg, err := pele(render.ForPele(buf.String()), dark)
	if err != nil {
		return err
	}
	fmt.Fprint(e.ui.Out, render.PeleTheme(svg, dark))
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
		return "", cliError("svg needs Node (it draws with Pele)", "", "install Node, or use '--format mermaid'")
	}
	root := os.Getenv("LB_PELE_ROOT")
	if root == "" {
		out, err := exec.Command("npm", "root", "-g").Output()
		if err != nil {
			return "", cliError("svg needs the npm package pele", "", "run 'npm install -g pele', or use '--format mermaid'")
		}
		root = strings.TrimSpace(string(out))
	}
	js := filepath.Join(root, "pele", "dist", "pele.js")
	if _, err := os.Stat(js); err != nil {
		return "", cliError("svg needs the npm package pele", "", "run 'npm install -g pele', or use '--format mermaid'")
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
