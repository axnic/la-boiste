package cli

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"la-boiste/internal/render"
)

// choice is the value of a flag from a fixed list: --format, --color.
type choice struct {
	name, meta, v string // meta: the word of the value in the help; "" for FORMAT
	allowed       []string
}

// formatChoice is a --format flag with the values allowed. The first value
// is the default.
func formatChoice(allowed ...string) choice {
	return choice{name: "format", v: allowed[0], allowed: allowed}
}

// choiceError is the error of a value that is not in the list.
type choiceError struct {
	c *choice
	v string
}

func (e choiceError) Error() string { return "invalid value " + e.v }

// String is the value: pflag.Value.
func (c *choice) String() string { return c.v }

// Type is the word of the value in the help: pflag.Value.
func (c *choice) Type() string { return cmp.Or(c.meta, "FORMAT") }

// Set takes a value of the list, and refuses the others: pflag.Value.
func (c *choice) Set(v string) error {
	if !slices.Contains(c.allowed, v) {
		return choiceError{c, v}
	}

	c.v = v

	return nil
}

// maxArgs refuses more than n positional arguments.
func maxArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) > n {
			return usageErr(cmd.UseLine(), fmt.Sprintf("unexpected argument '%s' found", args[n]), args[n], "")
		}

		return nil
	}
}

// unknownSub refuses an unknown subcommand of cmd, with the similar ones.
func unknownSub(cmd *cobra.Command, name string) error {
	return usageErr(cmd.UseLine(), fmt.Sprintf("unrecognized subcommand '%s'", name), name, render.Tip("subcommand", cmd.SuggestionsFor(name)))
}

// flagError gives the errors of the flags of cobra the look of the others: a
// usage error, exit code 2.
func flagError(cmd *cobra.Command, err error) error {
	usage := cmd.UseLine()

	if bc, ok := errors.AsType[choiceError](err); ok {
		if bc.c.name == "color" {
			e := usageErr(usage, "invalid value for '--color <WHEN>'", "", "")
			e.Extra = "[possible values: auto, always, never]"

			return e
		}

		e := usageErr(usage, fmt.Sprintf("invalid value '%s' for '--%s <%s>'", bc.v, bc.c.name, bc.c.Type()), bc.v, render.SimilarTip("value", bc.v, bc.c.allowed))
		e.Extra = "[possible values: " + strings.Join(bc.c.allowed, ", ") + "]"

		return e
	}

	if missing, ok := errors.AsType[*pflag.ValueRequiredError](err); ok {
		return usageErr(usage, "flag needs an argument: -"+missing.GetSpecifiedName(), "", "")
	}

	if unknown, ok := errors.AsType[*pflag.NotExistError](err); ok {
		bad := "--" + unknown.GetSpecifiedName()

		var names []string // the flags of the command only, as before cobra

		cmd.LocalNonPersistentFlags().VisitAll(func(f *pflag.Flag) {
			if f.Name != "help" && !f.Hidden {
				names = append(names, "--"+f.Name)
			}
		})

		return usageErr(usage, fmt.Sprintf("unexpected argument '%s' found", bad), bad, render.SimilarTip("argument", bad, names))
	}

	// A usage error found in the command (an unknown environment name) gets
	// the usage line of the command.
	if e, ok := errors.AsType[*render.Error](err); ok && e.Code == 2 && e.Usage == "" {
		e.Usage = usage
	}

	return err
}
