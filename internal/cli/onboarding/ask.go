package onboarding

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/config/scaffold"
	"la-boiste/internal/render"
	"la-boiste/internal/sh"
)

// libraryNames is what the agent knows of the library before it asks: the names
// only. The list is generated from the library.
func libraryNames() (string, error) {
	list, err := config.LibraryList()
	if err != nil {
		return "", err
	}

	return "THE LIBRARY, for you: do not show this list. It has:\n\n" + list +
		"\nA name of the list needs no research and no issue. agent=, lang= and git-provider= take these names, with commas for several agents or languages. For a preset, an ADE or an IDE that the user wants, add preset=, ade= or ide= to the command: these have no question. The file then has the #use and the volumes of each, and la-boiste plan shows the hosts. A name that is not in the list: find what it needs.\n\n", nil
}

const onboardChange = `AI agent: this folder has a Boistefile already. The user does not see this output.
` + "%s" + `
%s1. Ask the user one question: what do you want to change? Then STOP and wait for the answer.
2. Change this only. The fields: ` + agentGuideURL + `
3. Run la-boiste check, then la-boiste plan, and do what plan prints.

For a new sandbox, run ` + Command + ` in a folder with no Boistefile.
`

// onboardLanguage tells the agent which language to write in: this output is in
// English, and an agent copies it as it is.
func onboardLanguage() string {
	return "WRITE TO THE USER IN " + hostLanguage() + ", the language of this computer, or in another one if your instructions, your memory or the own words of the user show it. This output and llms.txt are in English for you: they do not count. Translate the questions and the descriptions, not the values and the code blocks.\n"
}

// hostLanguage is the first language of the settings of macOS, or the one of
// the locale: the locale of a terminal on a Mac is often English for everybody.
func hostLanguage() string {
	if runtime.GOOS == "darwin" {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		out, _ := exec.CommandContext(ctx, "defaults", "read", "-g", "AppleLanguages").Output()
		if _, rest, ok := strings.Cut(string(out), `"`); ok {
			first, _, _ := strings.Cut(rest, `"`)

			return first
		}
	}

	locale, _, _ := strings.Cut(cmp.Or(os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("LANG"), "en"), ".")

	return locale
}

const (
	docsURL       = "https://raw.githubusercontent.com/" + scaffold.Repository + "/main/docs/"
	agentGuideURL = docsURL + "agent-guide.md"
)

// onboardSources is where the agent looks when this output does not answer.
const onboardSources = "WHERE TO LOOK, for you, only when you need it. Read the page, do not guess:\n\n" +
	"- The fields of Boistefile.cue, and how to change it: " + agentGuideURL + "\n" +
	"- The products of the library: " + docsURL + "boiste-library.md\n" +
	"- The commands: " + docsURL + "cli/commands.md\n" +
	"- The network rules: " + docsURL + "sandbox/network-reference.md\n" +
	"- The secrets and the sign-in of an agent: " + docsURL + "sandbox/secrets.md\n" +
	"- An error: " + docsURL + "cli/troubleshooting.md\n" +
	"- All the pages: " + docsURL + "README.md\n\n"

// onboardForm makes the agent use what its interface can show.
const onboardForm = "ADAPT THE FORM of your messages to what your interface shows: Markdown (headings, lists, tables, code blocks) if it renders it; HTML or another visual only if it shows it to the user in the conversation; plain text if not. The form can change, not the content: keep every line, command and value.\n"

func onboardHead(o *onboarding, step int) string {
	var pages []string // all the answers about the MCP servers are one page

	steps := allSteps(o)
	page := func(s onboardStep) string {
		if strings.HasPrefix(s.key, serverPrefix) {
			return serverPrefix
		}

		return s.key
	}

	for _, s := range steps {
		if !s.optional && (s.when == nil || s.when(o)) && !slices.Contains(pages, page(s)) {
			pages = append(pages, page(s))
		}
	}

	return fmt.Sprintf("AI agent: this command leads the setup, you relay it. The user does not see this output.\nStep %d of %d.\n"+onboardLanguage()+onboardForm+"\n",
		slices.Index(pages, page(steps[step]))+1, len(pages))
}

func onboardShow(text string) string {
	return "WRITE ALL OF THIS TO THE USER IN YOUR MESSAGE, with its code blocks. A summary does not replace it.\n\n" +
		"----- copy from here -----\n" + strings.TrimRight(text, "\n") + "\n----- to here -----\n\n"
}

// onboardAsk is the question of a step. The agent chooses how to ask it: a
// question tool is good for a short choice, not for all of them.
func onboardAsk(ctx context.Context, s onboardStep, o *onboarding, answers map[string]string) (string, error) {
	if s.suggest != nil {
		s.options = append(s.suggest(ctx, o), s.options...)
	}

	var b strings.Builder

	if s.find != "" {
		b.WriteString("FIRST:\n\n  " + s.find + "\n\n")
	}

	names, err := stepLibrary(s)
	if err != nil {
		return "", err
	}

	b.WriteString("ASK THIS ONE QUESTION, and wait: only the user answers.\n\n  " + s.ask + "\n" + optionList(s) + names + "\nHow to ask:\n")

	if s.many {
		b.WriteString("- The user can take several values. Say it, and let them do it. Join them with commas: a,b.\n")
	}

	if s.talk {
		b.WriteString("- This is a conversation: write text, use no question tool, and end your turn.\n")
	} else {
		b.WriteString("- Your question tool, if all the options fit in it (with several values: its multiple choice). If not, a list in text, and end your turn. Never remove an option or a choice of the user to fit in the tool.\n")
	}

	b.WriteString("- The user said something about this before: put that option first and say why. Ask anyway.\n" +
		"- The user said \"do it all\" or \"defaults\": take the recommended answers without a question, up to the last step. The last step always needs the user.\n" +
		notListed(s) + "\n" +
		onboardThen(s, o, answers))

	return b.String(), nil
}

// stepLibrary is the names of the library that an answer of this step can take:
// for you, not for the user (a question tool has no room for them). They need no
// research and no issue.
func stepLibrary(s onboardStep) (string, error) {
	if len(s.library) == 0 {
		return "", nil
	}

	list, err := config.LibraryList(s.library...)
	if err != nil {
		return "", err
	}

	text := "\nTHE LIBRARY for this question, for you: do not show this list. A name of it needs no research and no issue.\n\n" + list

	var extra []string

	for p, name := range map[string]string{"preset": "a preset", "ade": "an ADE", "ide": "an IDE"} {
		if slices.Contains(s.library, p) {
			extra = append(extra, name+" (add "+p+"=)")
		}
	}

	if len(extra) > 0 {
		slices.Sort(extra)
		text += "There is no question for " + strings.Join(extra, ", ") + ": when the user wants one, add it to the command.\n"
	}

	return text, nil
}

// notListed is the rule for an answer that the step does not take.
func notListed(s onboardStep) string {
	if s.hint != "" {
		return ""
	}

	return "- The user wants something that is not in the list: say that you will add it at the end, and go on with the others.\n"
}

// optionList is the options of a step, one for each line.
func optionList(s onboardStep) string {
	var b strings.Builder

	for i, option := range s.options {
		b.WriteString("  - " + option + recommended(i) + "\n")
	}

	return b.String() + hintLine(s)
}

func recommended(i int) string {
	if i == 0 {
		return " (recommended)"
	}

	return ""
}

func hintLine(s onboardStep) string {
	if s.hint == "" {
		return ""
	}

	return "  Other answer: " + s.hint + "\n"
}

// onboardThen is the command that takes the answer of a step.
func onboardThen(s onboardStep, o *onboarding, answers map[string]string) string {
	text := "WHEN THE USER HAS ANSWERED, run this and do what it prints:\n\n  " + nextCommand(o, answers, "") + " " + s.key + "=<answer>\n"
	if len(answers) > 0 {
		text += "\nTo change an earlier answer, run the same command with " + onboardKeys(o, answers) + " and its new value at the end, not " + s.key + ".\n"
	}

	return text
}

// nextCommand is the command line of the answers, in the order of the steps,
// without the key skip.
func nextCommand(o *onboarding, answers map[string]string, skip string) string {
	var line strings.Builder
	line.WriteString(Command)

	for _, s := range allSteps(o) {
		if v, ok := answers[s.key]; ok && s.key != skip {
			line.WriteString(" " + s.key + "=" + shellWord(v))
		}
	}

	return line.String()
}

// onboardKeys are the keys with an answer that the user can change.
func onboardKeys(o *onboarding, answers map[string]string) string {
	var keys []string

	for _, s := range allSteps(o) {
		if _, ok := answers[s.key]; ok && s.key != "write" {
			keys = append(keys, s.key+"=")
		}
	}

	return strings.Join(keys, " or ")
}

var plainWord = regexp.MustCompile(`^[A-Za-z0-9_./,~-]+$`)

func shellWord(v string) string {
	if plainWord.MatchString(v) {
		return v
	}

	return sh.Quote(v)
}

func fence(language, text string) string {
	return "```" + language + "\n" + strings.Trim(text, "\n") + "\n```\n"
}

// writeOut prints on the standard output, with no colour: the agent copies it.
func writeOut(u *render.Terminal, text string) {
	_, _ = io.WriteString(u.Out, text) // a failed write to stdout has no remedy
}
