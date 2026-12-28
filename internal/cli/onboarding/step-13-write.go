package onboarding

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"la-boiste/internal/config/scaffold"
	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

var writeStep = onboardStep{
	key: "write", ask: "This is the complete file, and what the first start will make. Do I write the file?",
	options: []string{"yes: write the file. Nothing starts", "no: change an answer first"},
	set:     func(o *onboarding, v string) error { return yesNo(&o.write, v) },
}

func yesNo(to *bool, v string) error {
	*to = v == "yes"
	if v != "yes" && v != "no" {
		return fmt.Errorf("use yes or no")
	}

	return nil
}

// onboardReview is the last question: the complete file, its plan and the
// sandbox. It is text: a question tool has no room for it, and some agents hide
// the text that comes before a call of a tool.
func onboardReview(s onboardStep, o *onboarding, answers map[string]string) (string, error) {
	content, err := scaffold.File(o.Options)
	if err != nil {
		return "", err
	}

	env, err := environment.Preview(content)
	if err != nil {
		return "", err
	}

	lock, err := env.LockFile()
	if err != nil {
		return "", err
	}

	var changes, tree strings.Builder
	render.PlanText(&changes, env.Plan(lock), render.PenFor(io.Discard, "never"), render.PlanOptions{})
	render.Tree(&tree, env.Spec)

	var absent string
	if len(o.otherForges) > 0 {
		absent = "NOT IN THIS FILE, because la-boiste does not have it yet: " + strings.Join(o.otherForges, ", ") + ".\n\n"
	}

	var risk string
	if o.Open {
		risk = "OPEN NETWORK. " + openRisk + " To close it: network=closed.\n\n"
	}

	return onboardShow(risk+absent+"The complete file, "+filepath.Join(o.folder, "Boistefile.cue")+":\n\n"+fence("cue", string(content))+
		"\nWhat the first start will make:\n\n"+fence("diff", changes.String())+
		"\nThe sandbox:\n\n"+fence("text", tree.String())) +
		"IN THE SAME MESSAGE, after this text, name each answer that you gave in the place of the user, then ask this question as text:\n\n  " + s.ask + "\n" +
		optionList(s) +
		"\nThen END YOUR TURN. No question tool here: the user would not see the text. Wait, even if the user said \"do it all\" or \"ok\" before: they did not see this file yet.\n\n" +
		onboardThen(s, o, answers), nil
}
