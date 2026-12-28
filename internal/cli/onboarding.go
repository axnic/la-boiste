package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"la-boiste/internal/cli/onboarding"
	"la-boiste/internal/render"
)

// newOnboardingCmd is the command of package onboarding.
func newOnboardingCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "onboarding [KEY=VALUE...]",
		GroupID: "begin",
		Short:   "Lead an AI agent that sets up a sandbox with its user",
		Hidden:  true, // an agent gets it from llms.txt
		Args:    cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, answers []string) error {
			if a.file != "" {
				return badUsage("onboarding asks for the folder of the file: do not give --config")
			}

			if err := onlyForAgents(a.isTerminal()); err != nil {
				return err
			}

			err := onboarding.Run(cmd.Context(), a.ui(), onboarding.Host{Free: noBoistefile, Write: writeNew, GitConfig: gitConfig}, answers)
			if errors.Is(err, onboarding.ErrNotReady) {
				return silent()
			}

			return err
		},
	}
}

// onlyForAgents refuses a person: a terminal, and no sign of an agent. Some
// agents run their commands in a terminal.
func onlyForAgents(terminal bool) error {
	if !terminal || isAgent() {
		return nil
	}

	return &render.Error{
		Msg:  "'onboarding' is for an AI agent, not for a person",
		Word: "onboarding",
		Tip:  "run 'la-boiste init' to write a first Boistefile.cue yourself. To do it with an agent, open the agent and tell it: run '" + onboarding.Command + "' and do what it prints",
		Code: 2,
	}
}
