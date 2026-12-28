package onboarding

import (
	"context"
	"fmt"
	"regexp"
)

var authorStep = step{
	key: "author", ask: "Which name and email do the commits made in the sandbox get?",
	suggest: gitAuthor,
	options: []string{"none: decide later"},
	hint:    "'Name <email>', from the user. Never invent one",
	set:     setGit,
}

// gitAuthor is the git identity of the Host, if the sandbox can use it.
func gitAuthor(ctx context.Context, o *setup) []string {
	v := o.host.GitConfig(ctx, "user.name") + " <" + o.host.GitConfig(ctx, "user.email") + ">"
	if setGit(&setup{}, v) != nil {
		return nil
	}

	return []string{"'" + v + "': from the git configuration of this computer"}
}

var author = regexp.MustCompile(`^([^<>]*[^<> ]) *<([^<>@ ]+@[^<>@ ]+)>$`)

func setGit(o *setup, v string) error {
	o.GitName, o.GitEmail = "", ""

	if v == noAnswer {
		return nil
	}

	if m := author.FindStringSubmatch(v); m != nil {
		o.GitName, o.GitEmail = m[1], m[2]
	}

	if !o.HasGit() {
		return fmt.Errorf("use 'Name <email>' with no quote and no backslash, or none")
	}

	return nil
}
