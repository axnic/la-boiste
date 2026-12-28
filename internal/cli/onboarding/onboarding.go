// Package onboarding leads an AI agent that configures a sandbox with its user.
// An agent that gets the full procedure at once skips parts of it. Here each run
// prints one step only: what to show, one question, and the next command. The
// answers are the arguments: the package keeps no state, and writes nothing
// before the last yes.
package onboarding

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"la-boiste/internal/config/scaffold"
	"la-boiste/internal/diagnostic"
	"la-boiste/internal/render"
)

// Command is what the agent runs.
const Command = "la-boiste onboarding"

// ErrNotReady ends the run: the computer cannot make a sandbox.
var ErrNotReady = errors.New("the computer is not ready")

// Host is what the onboarding does on this computer, as the CLI does it.
type Host struct {
	Free      func(dir string) error                       // an error when dir has a Boistefile
	Write     func(dir string, content []byte) error       // writes the Boistefile of dir
	GitConfig func(ctx context.Context, key string) string // "" when the key is missing
}

// Run prints the step that follows the answers, which are "key=value".
func Run(ctx context.Context, u *render.Terminal, host Host, answers []string) error {
	if len(answers) == 0 {
		return start(ctx, u, host)
	}

	return resume(ctx, u, host, answers)
}

// An step is one question. Its answer is the argument key=value.
type step struct {
	key, ask string
	options  []string                                     // "value: what it means"; the first one is recommended
	find     string                                       // what the agent finds before it asks
	when     func(o *setup) bool                          // nil: always asked
	optional bool                                         // never asked: the agent adds it
	many     bool                                         // takes several values, with commas
	talk     bool                                         // a conversation: a question tool does not fit
	suggest  func(ctx context.Context, o *setup) []string // options of this computer, before the others
	clears   string                                       // prefix of the answers that a new value makes invalid
	hint     string                                       // how to write a free answer
	library  []string                                     // packages of the library whose names the user can take here ("lang", "agentic"...)
	set      func(o *setup, v string) error               // checks the answer and keeps it
}

// isAsked reports a step that the user must answer.
func (s step) isAsked(o *setup) bool { return !s.optional && (s.when == nil || s.when(o)) }

// setup is the result of the answers.
type setup struct {
	scaffold.Options

	others      []string // languages that the library does not have
	otherAgents []string // agents that it does not have
	otherForges []string // Git hosts that it does not have: they are not in the file

	host   Host
	folder string // absolute
	write  bool
}

const (
	noAnswer    = "none"
	defaultName = "sandbox" // before the answer of the folder
)

// parseAnswers reads the answers. The last value of a key wins: to change an
// answer, the agent adds it at the end. It returns the answers by key.
func parseAnswers(host Host, args []string) (*setup, map[string]string, error) {
	claude, _, err := scaffold.FindProduct("agentic", scaffold.DefaultAgent)
	if err != nil {
		return nil, nil, err
	}

	o := &setup{host: host, Name: defaultName, Agents: []scaffold.Product{claude}}
	answers := map[string]string{}

	for _, arg := range args {
		key, v, ok := strings.Cut(arg, "=")

		steps := allSteps(o)

		i := slices.IndexFunc(steps, func(s step) bool { return s.key == key })
		if !ok || i < 0 {
			return nil, nil, badUsage(fmt.Sprintf("'%s' is not an answer of the onboarding. Run '"+Command+"' with no answer, and do what it prints", arg))
		}

		if err := steps[i].set(o, v); err != nil {
			return nil, nil, badUsage(fmt.Sprintf("the answer %s='%s' is not possible: %v", key, v, err))
		}

		// The setter forgets the values of these answers too.
		valid, clears := allSteps(o), steps[i].clears

		maps.DeleteFunc(answers, func(k, _ string) bool {
			return clears != "" && strings.HasPrefix(k, clears) ||
				!slices.ContainsFunc(valid, func(s step) bool { return s.key == k })
		})

		answers[key] = v
	}

	// A changed answer can leave answers that no longer count.
	if !hasOthers(o) {
		o.Packages, o.Tools, o.CAVars, o.States, o.Hosts = nil, nil, nil, nil, nil
	}

	if o.Open {
		o.Hosts = nil
	}

	if len(o.Tools) == 0 {
		o.BuildHosts = nil
	}

	return o, answers, nil
}

// path is the Boistefile of the folder of the answer.
func (o *setup) path() string { return filepath.Join(o.folder, "Boistefile.cue") }

// agentNames are all the agents: of the library, then the others.
func (o *setup) agentNames() []string {
	return slices.Concat(scaffold.ProductNames(o.Agents), o.otherAgents)
}

// pendingStep is the first question with no answer.
func pendingStep(o *setup, answers map[string]string) (step, bool) {
	for _, s := range allSteps(o) {
		if _, done := answers[s.key]; !done && s.isAsked(o) {
			return s, true
		}
	}

	return step{}, false
}

// start is the first step: the Host, then the first question. In a folder
// that has a Boistefile, it leads a change of this file.
func start(ctx context.Context, u *render.Terminal, host Host) error {
	library, err := libraryNames()
	if err != nil {
		return err
	}

	if host.Free(".") != nil {
		writeOut(u, fmt.Sprintf(changePrompt, languageRule(ctx)+formRule+"\n"+sourcesRule, library))

		return nil
	}

	var doctor bytes.Buffer

	empty := &setup{host: host, Name: defaultName}
	report := diagnostic.Doctor(ctx, diagnostic.Local{}, runtime.GOOS, runtime.GOARCH)
	render.Doctor(render.New(&doctor, &doctor, "never"), report)

	if report.Failed() {
		writeOut(u, header(ctx, empty, agentStep)+show("The computer is not ready for a sandbox:\n\n"+fence("text", doctor.String()))+
			"STOP HERE. Do not install or change anything. Explain each line with the mark ✗ and its fix. Then end your turn.\nWhen the user tells you that the problem is fixed, run: "+Command+"\n")

		return ErrNotReady
	}

	intro := "This computer is ready for a sandbox: a small virtual machine for an AI agent. It does not see your files. It reaches only the hosts that you accept. I write nothing before your last yes."
	if report.Counts().Warnings > 0 {
		intro += " Warnings (say each line marked !):\n\n" + doctor.String()
	}

	ask, err := askStep(ctx, agentStep, empty, nil)
	if err != nil {
		return err
	}

	writeOut(u, header(ctx, empty, agentStep)+sourcesRule+"Start the question with this:\n\n  "+intro+"\n\n"+ask)

	return nil
}

// resume asks the next question. After the last one, it writes the file.
func resume(ctx context.Context, u *render.Terminal, host Host, args []string) error {
	o, answers, err := parseAnswers(host, args)
	if err != nil {
		return err
	}

	content, err := scaffold.File(o.Options)
	if err != nil {
		return err
	}

	pending, ok := pendingStep(o, answers)
	if !ok {
		return finish(u, o, answers, content)
	}

	var text string

	switch {
	case pending.key == "write":
		text, err = review(pending, o, answers, content)
	case strings.HasPrefix(pending.key, serverPrefix):
		text = talkAboutServers(o, answers)
	default:
		text, err = askStep(ctx, pending, o, answers)
	}

	if err != nil {
		return err
	}

	writeOut(u, header(ctx, o, pending)+text)

	return nil
}

// badUsage is an answer that the command does not take: exit code 2.
func badUsage(msg string) error { return &render.Error{Msg: msg, Code: 2} }
