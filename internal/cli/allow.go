package cli

import (
	"regexp"
	"slices"

	"github.com/spf13/cobra"

	"la-boiste/internal/approval"
)

// The --allow-<id> flags validate one change each (see validate.go). The ID
// comes from the plan, so cobra cannot declare these flags: it refuses a
// flag that it does not know. Main takes them out of the command line before
// cobra parses it, only for the commands that validate. The other commands
// refuse them as any unknown flag.

// validating are the commands that take --allow-<id>.
var validating = []string{"start", "build", "rebuild"}

var allowFlagRe = regexp.MustCompile(`^--?allow-([0-9a-f]{16})$`)

// stripAllows removes the --allow-<id> flags from args when the command of
// args validates, and records their IDs in a.allowed. It returns the other
// arguments.
func (a *app) stripAllows(root *cobra.Command, args []string) []string {
	cmd, _, err := root.Find(args)
	if err != nil || !slices.Contains(validating, cmd.Name()) {
		return args
	}

	return takeAllows(args, a.allowed)
}

// takeAllows removes the --allow-<id> flags from args and records their IDs in
// allowed.
func takeAllows(args []string, allowed approval.Allowed) []string {
	var rest []string

	for _, arg := range args {
		if m := allowFlagRe.FindStringSubmatch(arg); m != nil {
			allowed[m[1]] = true

			continue
		}

		rest = append(rest, arg)
	}

	return rest
}

// withAllowHelp adds the help of --allow-<id> to cmd, a command that validates.
func withAllowHelp(cmd *cobra.Command) *cobra.Command {
	cmd.Long = cmd.Short + ".\n\nWithout a terminal, the changes to validate are listed with an ID each: give\nthem back with --allow-<id>."
	cmd.Example = "  la-boiste " + cmd.Name() + " quickstart --allow-0123456789abcdef"

	return cmd
}
