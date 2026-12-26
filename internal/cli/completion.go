package cli

import (
	"strings"

	"github.com/spf13/cobra"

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

// completeVolumes completes the names that "volume rm" takes: "<env>/<volume>".
func completeVolumes(cmd *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	volumes, err := environment.Volumes(cmd.Context())
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string

	for _, v := range volumes {
		if n := v.Environment + "/" + v.ConfigName; strings.HasPrefix(n, toComplete) {
			names = append(names, n)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}

// addCompletion sets the completion of the names on the commands of the root.
func addCompletion(root *cobra.Command) {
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
		}
	}
}
