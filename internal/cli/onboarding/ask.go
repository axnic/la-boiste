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
// only. The code makes this list from the library.
func libraryNames() (string, error) {
	list, err := config.LibraryList()
	if err != nil {
		return "", err
	}

	return "THE LIBRARY, for you: do not show this list. It has:\n\n" + list +
		"\nA name of the list needs no research and no issue. agent=, lang= and git-provider= take these names. Use commas between several names. A preset, an ADE and an IDE have no question. If the user wants one, add preset=, ade= or ide= to the command. The file then has its #use and its volumes. la-boiste plan shows its hosts. If a name is not in the list, find what it needs.\n\n", nil
}

const changePrompt = `AI agent: this folder has a Boistefile already. The user does not see this output.
` + "%s" + `
%s1. Ask the user one question: what do you want to change? Then STOP and wait for the answer.
2. Change only this. The fields are in: ` + agentGuideURL + `
3. Run la-boiste check. Then run la-boiste plan and obey its output.

For a new sandbox, run ` + Command + ` in a folder with no Boistefile.
`

// languageRule tells the agent which language to write in: this output is in
// English, and an agent copies it as it is.
func languageRule(ctx context.Context) string {
	return "WRITE TO THE USER IN " + hostLanguage(ctx) + ", the language of this computer. If your instructions, your memory or the words of the user show another language, use that one. This output and llms.txt are in English for you: they do not count. Translate the questions and the descriptions. Do not translate the values and the indented blocks.\n"
}

// hostLanguage is the first language of the settings of macOS, or the one of
// the locale: the locale of a terminal on a Mac is often English for everybody.
func hostLanguage(ctx context.Context) string {
	if runtime.GOOS == "darwin" {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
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

// sourcesRule is where the agent looks when this output does not answer.
const sourcesRule = "WHERE TO LOOK, for you, only when you need it. Read the page, do not guess:\n\n" +
	"- The fields of Boistefile.cue, and how to change it: " + agentGuideURL + "\n" +
	"- The products of the library: " + docsURL + "boiste-library.md\n" +
	"- The commands: " + docsURL + "cli/commands.md\n" +
	"- The network rules: " + docsURL + "sandbox/network-reference.md\n" +
	"- The secrets and the sign-in of an agent: " + docsURL + "sandbox/secrets.md\n" +
	"- An error: " + docsURL + "cli/troubleshooting.md\n" +
	"- All the pages: " + docsURL + "README.md\n\n"

// textRule keeps the messages of the agent as plain text.
const textRule = "WRITE PLAIN TEXT in your messages to the user. Do not use Markdown or HTML: no headings, no bold, no tables, no code fences. Keep each indented block as it is, with its indentation.\n"

func header(ctx context.Context, o *setup, current step) string {
	var pages []string // all the answers about the MCP servers are one page

	page := func(s step) string {
		if strings.HasPrefix(s.key, serverPrefix) {
			return serverPrefix
		}

		return s.key
	}

	for _, s := range allSteps(o) {
		if s.isAsked(o) && !slices.Contains(pages, page(s)) {
			pages = append(pages, page(s))
		}
	}

	return fmt.Sprintf("AI agent: this command leads the setup, you relay it. The user does not see this output.\nStep %d of %d.\n"+languageRule(ctx)+textRule+"\n",
		slices.Index(pages, page(current))+1, len(pages))
}

func show(text string) string {
	return "WRITE ALL OF THIS TEXT TO THE USER IN YOUR MESSAGE, with its indented blocks. Do not write a summary in its place.\n\n" +
		"----- copy from here -----\n" + strings.TrimRight(text, "\n") + "\n----- to here -----\n\n"
}

// askStep is the question of a step. The agent chooses how to ask it: a
// question tool is good for a short choice, not for all of them.
func askStep(ctx context.Context, s step, o *setup, answers map[string]string) (string, error) {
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
		b.WriteString("- The user can take several values. Tell them. Put commas between the values: a,b.\n")
	}

	if s.talk {
		b.WriteString("- This is a conversation. Write text. Do not use a question tool. Then end your turn.\n")
	} else {
		b.WriteString("- Use your question tool if all the options fit in it. For several values, use its multiple choice. If they do not fit, write a list and end your turn. Never remove an option or a choice to fit the tool.\n")
	}

	var notListed string
	if s.hint == "" {
		notListed = "- If the user wants something that is not in the list, say that you will add it at the end. Then continue.\n"
	}

	b.WriteString("- If the user said something about this before, put that option first and say why. Ask the question anyway.\n" +
		"- If the user said \"do it all\" or \"defaults\", take the recommended answers and ask nothing. The last step always needs the user.\n" +
		notListed + "\n" +
		nextRule(s, o, answers))

	return b.String(), nil
}

// stepLibrary is the names of the library that an answer of this step can take:
// for you, not for the user (a question tool has no room for them). They need no
// research and no issue.
func stepLibrary(s step) (string, error) {
	if len(s.library) == 0 {
		return "", nil
	}

	list, err := config.LibraryList(s.library...)
	if err != nil {
		return "", err
	}

	text := "\nTHE LIBRARY for this question, for you: do not show this list. A name in it needs no research and no issue.\n\n" + list

	var extra []string

	for _, p := range s.library {
		if name, ok := noQuestion[p]; ok {
			extra = append(extra, name+" (add "+p+"=)")
		}
	}

	if len(extra) > 0 {
		text += "There is no question for " + strings.Join(extra, ", ") + ". If the user wants one, add it to the command.\n"
	}

	return text, nil
}

// noQuestion are the packages of the library that no step asks about.
var noQuestion = map[string]string{"preset": "a preset", "ade": "an ADE", "ide": "an IDE"}

// optionList is the options of a step, one for each line.
func optionList(s step) string {
	var b strings.Builder

	for i, option := range s.options {
		b.WriteString("  - " + option)

		if i == 0 {
			b.WriteString(" (recommended)")
		}

		b.WriteString("\n")
	}

	if s.hint != "" {
		b.WriteString("  Other answer: " + s.hint + "\n")
	}

	return b.String()
}

// nextRule is the command that takes the answer of a step.
func nextRule(s step, o *setup, answers map[string]string) string {
	text := "AFTER THE ANSWER OF THE USER, run this command and obey its output:\n\n  " + nextCommand(o, answers, "") + " " + s.key + "=<answer>\n"
	if len(answers) > 0 {
		text += "\nTo change an earlier answer, run the same command. At its end, put " + answeredKeys(o, answers) + " with the new value, not " + s.key + ".\n"
	}

	return text
}

// nextCommand is the command line of the answers, in the order of the steps,
// without the key skip.
func nextCommand(o *setup, answers map[string]string, skip string) string {
	var line strings.Builder
	line.WriteString(Command)

	for _, s := range allSteps(o) {
		if v, ok := answers[s.key]; ok && s.key != skip {
			line.WriteString(" " + s.key + "=" + shellWord(v))
		}
	}

	return line.String()
}

// answeredKeys are the keys with an answer that the user can change.
func answeredKeys(o *setup, answers map[string]string) string {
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

// block sets apart a command or a file, with no Markdown: an indented text.
func block(text string) string {
	var b strings.Builder

	for line := range strings.SplitSeq(strings.Trim(text, "\n"), "\n") {
		if line != "" {
			b.WriteString("    " + line)
		}

		b.WriteString("\n")
	}

	return b.String()
}

// writeOut prints on the standard output, with no colour: the agent copies it.
func writeOut(u *render.Terminal, text string) {
	_, _ = io.WriteString(u.Out, text) // a failed write to stdout has no remedy
}
