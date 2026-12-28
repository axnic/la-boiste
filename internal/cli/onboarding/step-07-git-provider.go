package onboarding

import (
	"fmt"
	"slices"

	"la-boiste/internal/config/scaffold"
)

var gitProviderStep = step{
	key: "git-provider", many: true, ask: "Where is your code? If you use several Git hosts, give all of them.",
	options: []string{"github: GitHub", "gitlab: GitLab", "codeberg: Codeberg", "bitbucket: Bitbucket", "sourcehut: SourceHut", "azuredevops: Azure DevOps", "none: no Git host (alone)"},
	hint:    "another public service: its name, for example gitea. We come back to it at the end. For a server of the user or of a company, answer none. Never give its address",
	clears:  "git-access",
	library: []string{"scm"},
	set:     setForge,
}

// setForge keeps the Git hosts. With another one, the file opens no Git host
// for it.
func setForge(o *setup, v string) error {
	o.Forges, o.otherForges = nil, nil
	o.Token, o.SSH = false, false // the answer git-access is for other Git hosts

	names := values(v)
	if slices.Contains(names, scaffold.NoForge) {
		if len(names) > 1 {
			return fmt.Errorf("use %s alone", scaffold.NoForge)
		}

		return nil
	}

	for _, n := range names {
		p, found, err := scaffold.FindProduct("scm", n)
		if err != nil {
			return err
		}

		if found {
			o.Forges = appendOnce(o.Forges, p.Name)

			continue
		}

		if err := checkOther(n); err != nil {
			return err
		}

		o.otherForges = appendOnce(o.otherForges, n)
	}

	return nil
}
