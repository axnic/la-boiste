package cli

import (
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"la-boiste/internal/approval"
	"la-boiste/internal/environment"
	"la-boiste/internal/plan"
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
	o := &planOptions{format: formatChoice("human", "mermaid", "html")}
	cmd := &cobra.Command{
		Use:     "plan [NAME] [OPTIONS]",
		GroupID: "inspect",
		Short:   "Show what start would change",
		Long:    "Show what start would change: the changes since the last start, or all of it\nwith --all. --format mermaid or html draws them as a diagram.",
		Example: "  la-boiste plan --all\n  la-boiste plan --format html > plan.html",
		Args:    maxArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			env, _, err := a.environment(args, fromFile)
			if err != nil {
				return err
			}

			return o.run(env, a.ui())
		},
	}
	cmd.Flags().Var(&o.format, "format", "Output format: human, mermaid or html")
	cmd.Flags().BoolVar(&o.dark, "dark", false, "Draw the diagram for a dark background")
	cmd.Flags().BoolVar(&o.light, "light", false, "Draw the diagram for a light background")
	cmd.Flags().BoolVar(&o.all, "all", false, "Show all of the plan, not only the changes")

	return cmd
}

// run shows what start would change: the text of the plan, or the diagram in
// Mermaid or HTML.
func (o *planOptions) run(env *environment.Environment, u *render.Terminal) error {
	if o.dark && o.light {
		return badUsage("plan: --dark and --light exclude each other")
	}

	if o.format.v != "human" { // a drawing, with the changes since the last start
		return o.diagram(env, u)
	}

	if o.dark || o.light {
		return usageErr("la-boiste plan [NAME] [OPTIONS]", "'--dark' and '--light' draw a diagram", "", "use them with '--format mermaid' or '--format html'")
	}

	lock, err := env.LockFile()
	if err != nil {
		return err
	}

	approved, err := approval.Load(env.Dir)
	if err != nil {
		return err
	}

	changes := env.Plan(lock)
	render.PlanText(u.Out, changes, u.Pen, render.PlanOptions{All: o.all, Approved: approved})

	if isAgent() && slices.ContainsFunc(changes.Entries, func(e plan.Entry) bool { return e.Mark != plan.Unchanged }) {
		render.AgentSteps(u.Err, u.ErrPen, "In the same message, ask the user one question as text: keep, change, or start? Do not use a question tool: it hides the changes. Name each choice that the user did not make. Then end your turn.")
	}

	return nil
}

// diagram writes the plan graph on the standard output: Mermaid text, or a
// web page that draws it (Pele is in the page). --dark: for a dark background.
func (o *planOptions) diagram(env *environment.Environment, u *render.Terminal) error {
	var buf strings.Builder
	render.Mermaid(&buf, env.Diagram(), o.dark)

	out := buf.String()
	if o.format.v == "html" {
		out = render.HTML(out, o.dark)
	}

	_, err := io.WriteString(u.Out, out)

	return err
}
