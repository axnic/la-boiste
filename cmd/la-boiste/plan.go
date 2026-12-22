package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"la-boiste/cmd/la-boiste/approval"
	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// planCmd shows what start would change: the text of the plan, or the diagram
// in Mermaid or SVG.
func planCmd(ctx context.Context, env *environment.Environment, u *render.Terminal, format string, dark, light, all bool) error {
	if dark && light {
		return badUsage("plan: --dark and --light exclude each other")
	}

	if format != "human" { // a drawing, with the changes since the last start
		return diagramCmd(ctx, env, u, format, dark)
	}

	if dark || light {
		return usageErr("la-boiste plan [NAME] [OPTIONS]", "'--dark' and '--light' draw a diagram", "", "use them with '--format mermaid' or '--format svg'")
	}

	lock, err := env.LockFile()
	if err != nil {
		return err
	}

	approved, err := approval.Load(env.Dir)
	if err != nil {
		return err
	}

	render.PlanText(u.Out, env.Plan(lock), u.Pen, render.PlanOptions{All: all, Approved: approved})

	return nil
}

// diagramCmd writes the plan graph on the standard output: Mermaid text, or
// the SVG that Pele draws from it (Pele needs Node). dark: for a dark
// background.
func diagramCmd(ctx context.Context, env *environment.Environment, u *render.Terminal, format string, dark bool) error {
	var buf strings.Builder
	render.Mermaid(&buf, env.Diagram(), dark)

	if format == "mermaid" {
		_, err := io.WriteString(u.Out, buf.String())

		return err
	}

	svg, err := pele(ctx, render.ForPele(buf.String()))
	if err != nil {
		return err
	}

	_, err = io.WriteString(u.Out, render.PeleTheme(svg, dark))

	return err
}

// peleScript reads a diagram on its input and writes the SVG.
const peleScript = `import {pathToFileURL} from "node:url";
import fs from "node:fs";
const {render} = await import(pathToFileURL(process.env.PELE_JS).href);
process.stdout.write(render(fs.readFileSync(0, "utf8")).svg);`

// pele draws the diagram with Pele, a Mermaid renderer that needs Node and the
// npm package "pele" (npm install -g pele). LB_PELE_ROOT names another
// node_modules folder.
func pele(ctx context.Context, diagram string) (string, error) {
	node, err := exec.LookPath("node")
	if err != nil {
		return "", cliError("svg needs Node (it draws with Pele)", "", "install Node, or use '--format mermaid'")
	}

	root := os.Getenv("LB_PELE_ROOT")
	if root == "" {
		out, err := exec.CommandContext(ctx, "npm", "root", "-g").Output()
		if err != nil {
			return "", cliError("svg needs the npm package pele", "", "run 'npm install -g pele', or use '--format mermaid'")
		}

		root = strings.TrimSpace(string(out))
	}

	js := filepath.Join(root, "pele", "dist", "pele.js")
	if _, err := os.Stat(js); err != nil {
		return "", cliError("svg needs the npm package pele", "", "run 'npm install -g pele', or use '--format mermaid'")
	}

	cmd := exec.CommandContext(ctx, node, "--input-type=module", "-e", peleScript)

	cmd.Env = append(os.Environ(), "PELE_JS="+js)
	cmd.Stdin = strings.NewReader(diagram)

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("pele: %w", err)
	}

	return string(out), nil
}
