package onboarding

import (
	"io"
	"strings"

	"la-boiste/internal/environment"
	"la-boiste/internal/render"
)

var writeStep = step{
	key: "write", ask: "Here are the complete file and the changes of the first start. Do I write the file?",
	options: []string{"yes: write the file. Nothing starts", "no: change an answer first"},
	set: func(o *setup, v string) error {
		o.write = v == "yes"

		return oneOf(v, "yes", "no")
	},
}

// review is the last question: the complete file, its plan and the
// sandbox. It is text: a question tool has no room for it, and some agents hide
// the text that comes before a call of a tool.
func review(s step, o *setup, answers map[string]string, content []byte) (string, error) {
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

	return show(risk+absent+"The complete file, "+o.path()+":\n\n"+fence("cue", string(content))+
		"\nWhat the first start will make:\n\n"+fence("diff", changes.String())+
		"\nThe sandbox:\n\n"+fence("text", tree.String())) +
		"IN THE SAME MESSAGE, after this text, name each answer that you gave for the user. Then ask this question as text:\n\n  " + s.ask + "\n" +
		optionList(s) +
		"\nThen END YOUR TURN. Do not use a question tool here: the user would not see the text. Wait, even if the user said \"do it all\" or \"ok\" before. They did not see this file yet.\n\n" +
		nextRule(s, o, answers), nil
}
