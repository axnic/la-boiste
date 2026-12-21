package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"la-boiste/internal/approve"
	"la-boiste/internal/image"
	"la-boiste/internal/lock"
	"la-boiste/internal/plan"
	"la-boiste/internal/ui"
)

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
