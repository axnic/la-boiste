package cli

import (
	"context"

	"github.com/spf13/cobra"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

// listOptions holds the flags of list.
type listOptions struct {
	format choice // --format
	quiet  bool   // -q
}

func newListCmd(a *app) *cobra.Command {
	o := &listOptions{format: formatChoice("human", "json")}
	cmd := &cobra.Command{
		Use:     "list [OPTIONS]",
		Aliases: []string{"ls"},
		GroupID: "inspect",
		Short:   "List the environments of the Host",
		Args:    maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.run(cmd.Context(), a.ui())
		},
	}
	cmd.Flags().Var(&o.format, "format", "Output format: human or json")
	cmd.Flags().BoolVarP(&o.quiet, "quiet", "q", false, "Print the names only")

	return cmd
}

func (o *listOptions) run(ctx context.Context, u *render.Terminal) error {
	summaries := environment.List(ctx)

	switch {
	case o.quiet:
		for _, s := range summaries {
			u.Info(s.Name)
		}

		return nil
	case o.format.v == "json":
		return u.JSON(summaries)
	}

	render.List(u, summaries)

	return nil
}
