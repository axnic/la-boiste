package cli

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"la-boiste/internal/approval"
	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// planOptions holds the flags of plan.
type planOptions struct {
	format choice // --format
	dark   bool   // --dark
	light  bool   // --light
	all    bool   // --all
}

func newPlanCmd(a *app) *cobra.Command {
	o := &planOptions{format: formatChoice("human", "mermaid", "svg")}
	cmd := &cobra.Command{
		Use:     "plan [NAME] [OPTIONS]",
		GroupID: "inspect",
		Short:   "Show what start would change",
		Long:    "Show what start would change: the changes since the last start, or all of it\nwith --all. --format mermaid or svg draws them as a diagram.",
		Example: "  la-boiste plan --all\n  la-boiste plan --format svg --dark > plan.svg",
		Args:    maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			env, _, err := a.environment(args, fromFile)
			if err != nil {
				return err
			}

			return o.run(cmd.Context(), env, a.ui())
		},
	}
	cmd.Flags().Var(&o.format, "format", "Output format: human, mermaid or svg")
	cmd.Flags().BoolVar(&o.dark, "dark", false, "Draw the diagram for a dark background")
	cmd.Flags().BoolVar(&o.light, "light", false, "Draw the diagram for a light background")
	cmd.Flags().BoolVar(&o.all, "all", false, "Show all of the plan, not only the changes")

	return cmd
}

// run shows what start would change: the text of the plan, or the diagram in
// Mermaid or SVG.
func (o *planOptions) run(ctx context.Context, env *environment.Environment, u *render.Terminal) error {
	if o.dark && o.light {
		return badUsage("plan: --dark and --light exclude each other")
	}

	if o.format.v != "human" { // a drawing, with the changes since the last start
		return o.diagram(ctx, env, u)
	}

	if o.dark || o.light {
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

	render.PlanText(u.Out, env.Plan(lock), u.Pen, render.PlanOptions{All: o.all, Approved: approved})

	return nil
}

// diagram writes the plan graph on the standard output: Mermaid text, or the
// SVG that Pele draws from it (Pele needs Node). --dark: for a dark
// background.
func (o *planOptions) diagram(ctx context.Context, env *environment.Environment, u *render.Terminal) error {
	var buf strings.Builder
	render.Mermaid(&buf, env.Diagram(), o.dark)

	if o.format.v == "mermaid" {
		_, err := io.WriteString(u.Out, buf.String())

		return err
	}

	svg, err := render.SVG(ctx, buf.String(), o.dark)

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
