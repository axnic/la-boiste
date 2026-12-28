package onboarding

import (
	"fmt"
	"slices"
	"strings"

	"la-boiste/internal/config/scaffold"
)

var gitProviderStep = onboardStep{
	key: "git-provider", many: true, ask: "Where is your code? Several Git hosts: all of them.",
	options: []string{"github: GitHub", "gitlab: GitLab", "codeberg: Codeberg", "bitbucket: Bitbucket", "sourcehut: SourceHut", "azuredevops: Azure DevOps", "none: no Git host (alone)"},
	hint:    "another public service: its name, for example gitea. You come back to it at the end. A server of the user or of a company: none, and never its address",
	clears:  "git-access",
	library: []string{"scm"},
	set:     setForge,
}

// setForge keeps the Git hosts. With another one, the file opens no Git host
// for it.
func setForge(o *onboarding, v string) error {
	o.Forges, o.otherForges = nil, nil
	o.Token, o.SSH = false, false // the answer git-access is for other Git hosts

	names := strings.Split(v, ",")
	if slices.Contains(names, scaffold.NoForge) {
		if len(names) > 1 {
			return fmt.Errorf("use %s alone", scaffold.NoForge)
		}

		return nil
	}

	for _, n := range names {
		n = strings.TrimSpace(n)

		p, found, err := scaffold.FindProduct("scm", n)
		if err != nil {
			return err
		}

		if found {
			if !slices.Contains(o.Forges, p.Name) {
				o.Forges = append(o.Forges, p.Name)
			}

			continue
		}

		if err := checkOther(n); err != nil {
			return err
		}

		o.otherForges = append(o.otherForges, n)
	}

	return nil
}
