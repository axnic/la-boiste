package main

import (
	"context"
	"errors"
	"io"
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

	svg, err := render.SVG(ctx, buf.String(), dark)

	switch {
	case errors.Is(err, render.ErrNoNode):
		return cliError("svg needs Node (it draws with Pele)", "", "install Node, or use '--format mermaid'")
	case errors.Is(err, render.ErrNoPele):
		return cliError("svg needs the npm package pele", "", "run 'npm install -g pele', or use '--format mermaid'")
	case err != nil:
		return err
	}

	_, err = io.WriteString(u.Out, svg)

	return err
}
