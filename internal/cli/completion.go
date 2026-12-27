package cli

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"la-boiste/internal/environment"
)

// completeEnvironments completes the NAME of an environment: the first
// argument only.
func completeEnvironments(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string

	for _, n := range environment.Names() {
		if strings.HasPrefix(n, toComplete) {
			names = append(names, n)
		}
	}

	// A file is also valid for a command that takes "-c": keep the files.
	return names, cobra.ShellCompDirectiveDefault
}

// completeVolumes completes the names that "volume rm" takes: "<env>@<volume>".
func completeVolumes(cmd *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	volumes, err := environment.Volumes(cmd.Context())
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string

	for _, v := range volumes {
		if n := v.Environment + "@" + v.ConfigName; strings.HasPrefix(n, toComplete) {
			names = append(names, n)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}

// completeImages completes the names that "image rm" takes: "<env>@<image>".
func completeImages(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	images, _ := environment.HostImages() // no list: nothing to complete

	var names []string

	for _, i := range images {
		if strings.HasPrefix(i.Name(), toComplete) {
			names = append(names, i.Name())
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}

// completeChoices completes the values of each choice flag (--format, --color,
// --agent...) of cmd and of its subcommands.
func completeChoices(cmd *cobra.Command) {
	register := func(f *pflag.Flag) {
		if c, ok := f.Value.(*choice); ok {
			// It fails only for an unknown flag or a second call.
			_ = cmd.RegisterFlagCompletionFunc(f.Name, cobra.FixedCompletions(c.allowed, cobra.ShellCompDirectiveNoFileComp))
		}
	}
	cmd.Flags().VisitAll(register)
	cmd.PersistentFlags().VisitAll(register)

	for _, sub := range cmd.Commands() {
		completeChoices(sub)
	}
}

// addCompletion sets the completion of the names on the commands of the root,
// and of the values of the flags.
func addCompletion(root *cobra.Command) {
	completeChoices(root)

	for _, c := range root.Commands() {
		switch c.Name() {
		case "start", "stop", "rebuild", "build", "remove", "status", "plan", "logs", "ssh":
			c.ValidArgsFunction = completeEnvironments
		case "volume":
			for _, s := range c.Commands() {
				if s.Name() == "rm" {
					s.ValidArgsFunction = completeVolumes
				}
			}
		case "image":
			for _, s := range c.Commands() {
				if s.Name() == "rm" {
					s.ValidArgsFunction = completeImages
				}
			}
		}
	}
}
