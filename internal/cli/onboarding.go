package cli

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"la-boiste/internal/config"
	"la-boiste/internal/config/scaffold"
	"la-boiste/internal/diagnostic"
	"la-boiste/internal/environment"
	"la-boiste/internal/render"
	"la-boiste/internal/sh"
)

// newOnboardingCmd leads an AI agent that configures a sandbox with its user. An
// agent that gets the full procedure at once skips parts of it. Here each run
// prints one step only: what to show, one question, and the next command. The
// answers are the arguments: the command keeps no state, and writes nothing
// before the last yes.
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

			if len(answers) == 0 {
				return onboardStart(cmd.Context(), a.ui())
			}

			return onboardNext(cmd.Context(), a.ui(), answers)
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
		Tip:  "run 'la-boiste init' to write a first Boistefile.cue yourself. To do it with an agent, open the agent and tell it: run '" + onboardCommand + "' and do what it prints",
		Code: 2,
	}
}

// onboardCommand is the command that the agent runs at each step.
const onboardCommand = "la-boiste onboarding"

// An onboardStep is one question. Its answer is the argument key=value.
type onboardStep struct {
	key, ask string
	options  []string                            // "value: what it means"; the first one is recommended
	find     string                              // what the agent finds before it asks
	when     func(o *onboarding) bool            // nil: always asked
	optional bool                                // never asked: the agent adds it
	many     bool                                // takes several values, with commas
	talk     bool                                // a conversation: a question tool does not fit
	suggest  func(ctx context.Context) []string  // options of this computer, before the others
	clears   string                              // prefix of the answers that a new value makes invalid
	hint     string                              // how to write a free answer
	library  []string                            // packages of the library whose names the user can take here ("lang", "agentic"...)
	set      func(o *onboarding, v string) error // checks the answer and keeps it
}

// onboarding is the result of the answers.
type onboarding struct {
	scaffold.Options

	others      []string // languages that the library does not have
	otherAgents []string // agents that it does not have
	otherForges []string // Git hosts that it does not have: they are not in the file

	folder string // absolute
	write  bool
}

const (
	noAnswer     = "none"
	defaultAgent = "claude"
	defaultForge = "github"
	defaultName  = "sandbox" // before the answer of the folder
)

// allSteps are the questions, in their order. The answers add the ones about each
// MCP server.
func allSteps(o *onboarding) []onboardStep {
	steps := slices.Concat(firstSteps[:3], otherSteps(o), firstSteps[3:4], []onboardStep{accessStep(o)}, firstSteps[4:len(firstSteps)-3], extraSteps, []onboardStep{mcpStep})
	for i, s := range o.Servers {
		steps = append(steps, serverSteps(i, s)...)
	}

	return append(steps, firstSteps[len(firstSteps)-3:]...)
}

// openRisk is what an open network gives up. The user sees it before the choice,
// and again with the complete file.
const openRisk = "⚠️ HIGH RISK: a hostile text that the agent reads (a web page, an issue, a dependency) can make it send your code, and all that is in the sandbox (the sign-in of the agent too), to any server. The network filter does not stop it. Only for public code, with no private data."

func setNetwork(o *onboarding, v string) error {
	o.Open = v == "open"
	if v != "open" && v != "closed" {
		return fmt.Errorf("use closed or open")
	}

	return nil
}

var firstSteps = []onboardStep{
	{
		key: "agent", many: true, ask: "Which AI agents do you want in the sandbox?",
		options: []string{"claude: Claude Code", "codex: Codex CLI", "gemini: Gemini CLI", "copilot: GitHub Copilot CLI", "qwen: Qwen Code", "opencode: OpenCode"},
		hint:    "any other agent: its name. A name of the library is used as it is, for example devin. For another one, for example plandex, the next steps find how to install it",
		library: []string{"agentic", "ade"}, // an ADE is the editor of an agent: it has no question, the agent adds it with ade=
		set:     setAgents,
	},
	{
		key: "network", ask: "Which servers can the sandbox reach? In both cases, it does not reach your computer. A server of your local network stays closed until you open it by its name.",
		options: []string{
			"closed: only the services of the agents, your Git host and the package registries of your languages. The safest one. You add a host when something is missing, and the sandbox is made again",
			"open: every server of the Internet. " + openRisk + " Much simpler: packages, documentation and clones work with no host to add",
		},
		set: setNetwork,
	},
	{
		key: "lang", many: true, ask: "Which programming languages do your projects use?",
		options: []string{"none: no language, the agent only", "node: Node.js and npm", "python.uv: Python and uv", "go: Go", "rust: Rust and cargo", "java.maven: Java and Maven", "java.gradle: Java and Gradle"},
		hint:    "any other language: its name. A name of the library is used as it is, for example elixir. For another one, for example gleam, the next steps find how to install it",
		library: []string{"lang", "preset", "ide"}, // a preset and an IDE come with the languages: no question, the agent adds them with preset= and ide=
		set:     setLanguages,
	},
	{
		key: "git-provider", many: true, ask: "Where is your code? Several Git hosts: all of them.",
		options: []string{"github: GitHub", "gitlab: GitLab", "codeberg: Codeberg", "bitbucket: Bitbucket", "sourcehut: SourceHut", "azuredevops: Azure DevOps", "none: no Git host (alone)"},
		hint:    "another public service: its name, for example gitea. You come back to it at the end. A server of the user or of a company: none, and never its address",
		clears:  "git-access",
		library: []string{"scm"},
		set:     setForge,
	},
	{
		key: "author", ask: "Which name and email do the commits made in the sandbox get?",
		suggest: gitAuthor,
		options: []string{"none: decide later"},
		hint:    "'Name <email>', from the user. Never make one up",
		set:     setGit,
	},
	{
		key: "size", ask: "How large is the sandbox?",
		options: []string{"small: 2 CPUs and 2G of memory, enough for most projects", "large: 4 CPUs and 8G, for a compiler or a large build"},
		set: func(o *onboarding, v string) error {
			var size string

			err := oneOf(&size, v, []string{"small", "large"})
			o.Large = size == "large"

			return err
		},
	},
	{
		key: "folder", ask: "In which folder do I write Boistefile.cue? The name of the folder becomes the name of the sandbox. This is not the folder of your code: the code is cloned in the sandbox.",
		suggest: currentFolder,
		options: []string{"~/sandbox: a new folder"},
		hint:    "the path of a folder, new or not",
		set:     setFolder,
	},
	{
		key: "write", ask: "This is the complete file, and what the first start will make. Do I write the file?",
		options: []string{"yes: write the file. Nothing starts", "no: change an answer first"},
		set:     func(o *onboarding, v string) error { return yesNo(&o.write, v) },
	},
}

// extraSteps are never asked: the agent adds one when the user wants a product
// of these packages.
var extraSteps = []onboardStep{
	{key: "preset", optional: true, set: func(o *onboarding, v string) error { return setExtras(o, "preset", v) }},
	{key: "ade", optional: true, set: func(o *onboarding, v string) error { return setExtras(o, "ade", v) }},
	{key: "ide", optional: true, set: func(o *onboarding, v string) error { return setExtras(o, "ide", v) }},
}

// accessStep asks how git signs in to the Git host. SourceHut has no HTTPS
// choice: a push needs SSH there.
func accessStep(o *onboarding) onboardStep {
	s := onboardStep{
		key: "git-access", ask: "How does git in the sandbox reach your repositories? A private repository, or a push, needs a sign-in.",
		options: []string{"public: public repositories only, and no push. No sign-in"},
		when:    func(o *onboarding) bool { return o.HasForge() },
		set:     setAccess,
	}

	if o.AnyTakesToken() {
		s.options = append(s.options, "https: private repositories and pushes. The file sets a git helper that signs in with a token. At the end, you get the command or the page that makes this token, with the smallest rights. It stays on your computer: the agent can use it, but cannot read it")
	}

	s.options = append(s.options, "ssh: private repositories and pushes, with an SSH key made for this sandbox. At the end, you make the key and register it. The private key stays in the SSH agent of your computer, which must run at each start. It opens port 22 to your Git host: there, the network filter checks the address of the server and not its name")

	return s
}

func setAccess(o *onboarding, v string) error {
	allowed := []string{"public", "https", "ssh"}
	if o.HasForge() && !o.AnyTakesToken() {
		allowed = []string{"public", "ssh"}
	}

	o.Token, o.SSH = v == "https", v == "ssh"

	return oneOf(new(string), v, allowed)
}

func oneOf(to *string, v string, allowed []string) error {
	if !slices.Contains(allowed, v) {
		return fmt.Errorf("use %s", strings.Join(allowed, ", "))
	}

	*to = v

	return nil
}

// gitAuthor is the git identity of the Host, if the sandbox can use it.
func gitAuthor(ctx context.Context) []string {
	v := gitConfig(ctx, "user.name") + " <" + gitConfig(ctx, "user.email") + ">"
	if setGit(&onboarding{}, v) != nil {
		return nil
	}

	return []string{"'" + v + "': from the git configuration of this computer"}
}

// currentFolder is the folder of the command. The home folder is not a good
// place for a Boistefile.
func currentFolder(context.Context) []string {
	dir, err := os.Getwd()
	if home, _ := os.UserHomeDir(); err != nil || dir == home {
		return nil
	}

	return []string{"'" + dir + "': the current folder"}
}

func yesNo(to *bool, v string) error {
	*to = v == "yes"
	if v != "yes" && v != "no" {
		return fmt.Errorf("use yes or no")
	}

	return nil
}

var author = regexp.MustCompile(`^([^<>]*[^<> ]) *<([^<>@ ]+@[^<>@ ]+)>$`)

func setGit(o *onboarding, v string) error {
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

func setFolder(o *onboarding, v string) error {
	path, err := homePath(v)
	if err != nil {
		return err
	}

	o.folder, o.Name = path, scaffold.Name(filepath.Base(path))

	if noBoistefile(path) != nil {
		return fmt.Errorf("it has a Boistefile already. Give another folder, or run " + onboardCommand + " in this one to change the file")
	}

	return nil
}

// homePath is the absolute path of v. A shell does not expand the "~" of
// folder=~/x.
func homePath(v string) (string, error) {
	if v == "" {
		return "", fmt.Errorf("give a folder")
	}

	if rest, ok := strings.CutPrefix(v, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find the home folder: %w", err)
		}

		v = filepath.Join(home, rest)
	}

	return filepath.Abs(v)
}

// parseAnswers reads the answers. The last value of a key wins: to change an
// answer, the agent adds it at the end. It returns the answers by key.
func parseAnswers(args []string) (*onboarding, map[string]string, error) {
	claude, _, err := findProduct("agentic", defaultAgent)
	if err != nil {
		return nil, nil, err
	}

	o := &onboarding{Name: defaultName, Agents: []scaffold.Product{claude}}
	answers := map[string]string{}

	for _, arg := range args {
		key, v, ok := strings.Cut(arg, "=")

		steps := allSteps(o)

		i := slices.IndexFunc(steps, func(s onboardStep) bool { return s.key == key })
		if !ok || i < 0 {
			return nil, nil, badUsage(fmt.Sprintf("'%s' is not an answer of the onboarding. Run '"+onboardCommand+"' with no answer, and do what it prints", arg))
		}

		if err := steps[i].set(o, v); err != nil {
			return nil, nil, badUsage(fmt.Sprintf("the answer %s='%s' is not possible: %v", key, v, err))
		}

		// The setter forgets the values of these answers too.
		valid, clears := allSteps(o), steps[i].clears

		maps.DeleteFunc(answers, func(k, _ string) bool {
			return clears != "" && strings.HasPrefix(k, clears) ||
				!slices.ContainsFunc(valid, func(s onboardStep) bool { return s.key == k })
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

// nextStep is the number of the first question with no answer.
func nextStep(o *onboarding, answers map[string]string) int {
	return slices.IndexFunc(allSteps(o), func(s onboardStep) bool {
		_, done := answers[s.key]

		return !done && !s.optional && (s.when == nil || s.when(o))
	})
}

// onboardStart is the first step: the Host, then the first question. In a folder
// that has a Boistefile, it leads a change of this file.
func onboardStart(ctx context.Context, u *render.Terminal) error {
	library, err := libraryNames()
	if err != nil {
		return err
	}

	if noBoistefile(".") != nil {
		writeOut(u, fmt.Sprintf(onboardChange, onboardLanguage()+onboardForm+"\n"+onboardSources, library))

		return nil
	}

	var doctor bytes.Buffer

	empty := &onboarding{Name: defaultName}
	report := diagnostic.Doctor(ctx, diagnostic.Local{}, runtime.GOOS, runtime.GOARCH)
	render.Doctor(render.New(&doctor, &doctor, "never"), report)

	if report.Failed() {
		writeOut(u, onboardHead(empty, 0)+onboardShow("The computer is not ready for a sandbox:\n\n"+fence("text", doctor.String()))+
			"STOP HERE. Install and change nothing yourself. Explain each line marked ✗ and its fix, and end your turn.\nWhen the user says that it is fixed, run: "+onboardCommand+"\n")

		return silent()
	}

	intro := "This computer is ready for a sandbox: a small virtual machine for an AI agent. It does not see your files, and it reaches only the hosts that you accept. Nothing is written before your last yes."
	if report.Counts().Warnings > 0 {
		intro += " Warnings (say each line marked !):\n\n" + doctor.String()
	}

	ask, err := onboardAsk(ctx, firstSteps[0], empty, nil)
	if err != nil {
		return err
	}

	writeOut(u, onboardHead(empty, 0)+onboardSources+"Start the question with this:\n\n  "+intro+"\n\n"+ask)

	return nil
}

// onboardNext asks the next question. After the last one, it writes the file.
func onboardNext(ctx context.Context, u *render.Terminal, args []string) error {
	o, answers, err := parseAnswers(args)
	if err != nil {
		return err
	}

	content, err := scaffold.File(o.Options)
	if err != nil {
		return err
	}

	next := nextStep(o, answers)
	if next < 0 {
		return onboardEnd(u, o, answers, content)
	}

	var text string

	switch step := allSteps(o)[next]; {
	case step.key == "write":
		if text, err = onboardReview(step, o, answers); err != nil {
			return err
		}
	case strings.HasPrefix(step.key, serverPrefix):
		text = onboardServers(o, answers)
	default:
		text, err = onboardAsk(ctx, step, o, answers)
		if err != nil {
			return err
		}
	}

	writeOut(u, onboardHead(o, next)+text)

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

	env, err := preview(content)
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

// preview loads a file that is not written yet.
func preview(content []byte) (*environment.Environment, error) {
	dir, err := os.MkdirTemp("", "la-boiste-onboard-")
	if err != nil {
		return nil, fmt.Errorf("make a temporary folder: %w", err)
	}

	defer func() { _ = os.RemoveAll(dir) }() // best effort: a copy of a file with no secret

	path := filepath.Join(dir, "Boistefile.cue")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return nil, fmt.Errorf("write a temporary file: %w", err)
	}

	return environment.Load(path)
}

// onboardEnd writes the file after the last yes, and gives the steps of the user.
func onboardEnd(u *render.Terminal, o *onboarding, answers map[string]string, content []byte) error {
	if !o.write {
		writeOut(u, "AI agent: nothing is written. Ask the user which answer to change. Then run this command with the new answer at the end:\n\n  "+
			nextCommand(o, answers, "write")+" <key>=<new answer>\n\nThe keys: "+onboardKeys(o, answers)+"\n")

		return nil
	}

	if err := writeNew(o.folder, content); err != nil {
		return err
	}

	writeOut(u, "AI agent: the file is written. This is the last step of the onboarding.\n"+onboardForm+"\n"+
		finalCheck(o)+
		researchServers(o)+
		onboardShow("The file is written: "+filepath.Join(o.folder, "Boistefile.cue")+"\n\nDo these steps in a terminal:\n\n"+userSteps(o))+
		installReminder(o)+
		offerBuild(o)+
		onboardIssues(o)+
		checkAgain(o)+
		"THEN STOP. Do not run start, and do not offer it: the user reads the changes and answers there.\n"+
		onboardEdit(o)+
		"\n"+networkFacts)

	return nil
}

// onboardEdit tells the agent that the file is not limited to the answers.
func onboardEdit(o *onboarding) string {
	var absent string
	if len(o.otherForges) > 0 {
		absent = "Not in the file yet: the Git host " + strings.Join(o.otherForges, ", ") + ".\n"
	}

	return "THE QUESTIONS ARE NOT THE LIMIT. You can edit Boistefile.cue yourself, to add what the onboarding does not take: a version, a package, a variable, a volume, one more host, an MCP server on the Internet, a Git host that la-boiste does not have.\n" +
		absent +
		"For what the user asked for and the file does not have, propose the change now, as one question. For a yes: read " + agentGuideURL + ", edit the file, show the diff, run la-boiste check and la-boiste plan in its folder, and do what plan prints. " +
		"Ask first, with the reason, for a new host, a command on this computer, another base image or a secret.\n"
}

// finalCheck makes the agent check the file that is written, always. The files of
// the secrets are not there yet: the user makes them in the steps.
func finalCheck(o *onboarding) string {
	text := "ALWAYS RUN THE CHECK, before you show the steps. Run this now:\n\n  " + checkCommand(o) + "\n\n" +
		"- Exit code 0: tell the user in one line that the check passes. The user accepted the plan already: do not show it again, even if check asks for it.\n"
	if hasSecrets(o) {
		text += "- The only errors are \"the file does not exist\", for a secret or for the SSH key: this is normal now, the steps below make these files. Tell the user which ones are missing. Do not make them yourself.\n"
	}

	return text + "- Another error: correct the file, show the change to the user, and run the check again. Do not show the steps before.\n" +
		"Run it again after each change of the file.\n\n"
}

// offerBuild makes the agent propose the build, and repair the file when it
// fails. The yes of the user covers the builds and no new access: a build ID
// changes with each correction, so the question says what the yes accepts.
func offerBuild(o *onboarding) string {
	build := "la-boiste build -c " + sh.Quote(filepath.Join(o.folder, "Boistefile.cue"))

	return "PROPOSE THE BUILD, at the end of the same message, as one question:\n\n" +
		"  Do you want me to build the images now? It takes some minutes and starts nothing. If a build fails, I correct the file and build again. I ask you first for a new host, a command on this computer or another base image.\n\n" +
		"Then END YOUR TURN and wait. The secrets are not necessary for this. For a no, go on: the first start builds the images.\n" +
		"For a yes:\n\n" +
		"1. Run: " + build + "\n" +
		"   It exits with code 3 and gives an ID for each thing. The yes covers each box \"build\", also after a correction: run the command again with their --allow-<id>, and do not ask again. It does not cover a box \"command\": show it and ask.\n" +
		"   A build is long: run it in the background, or with the longest time limit of your tool. Do not stop it because it is slow.\n" +
		"2. It fails: read the error, find the cause in the documentation of the package or of the tool, and correct Boistefile.cue only. A wrong name or version of a package, a missing package: correct it. Ask first, with the reason, for a new host in any list, a command on this computer, another base image, a secret, or to remove what the user asked for. Never open the network to make a build pass.\n" +
		"   Then run the check again, and the build again. A new build has a new ID.\n" +
		"3. STOP after 3 corrections, or when the cause is not in the file (disk, network of this computer, msb): show the error and what you tried.\n" +
		"4. It passes: say it in one line, and show each change of the file as a diff. If you changed nothing, say so. The step \"Start the sandbox\" is then fast.\n\n"
}

// checkAgain is the check with the files of the secrets.
func checkAgain(o *onboarding) string {
	if !hasSecrets(o) {
		return ""
	}

	return "Ask the user to tell you when the secrets and the SSH key are saved, BEFORE the start step. Then run the check again: " + checkCommand(o) + "\nIt must exit with code 0. Do not say that the sandbox is ready before that.\n\n"
}

func checkCommand(o *onboarding) string {
	return "la-boiste check -c " + sh.Quote(filepath.Join(o.folder, "Boistefile.cue"))
}

func hasSecrets(o *onboarding) bool {
	return o.HasToken() || o.HasSSH() || slices.ContainsFunc(o.Servers, func(s scaffold.Server) bool { return len(s.Secrets) > 0 })
}

const (
	docsURL       = "https://raw.githubusercontent.com/" + repository + "/main/docs/"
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

// userSteps are the commands that the user runs after the onboarding.
func userSteps(o *onboarding) string {
	var steps []string

	for _, t := range o.Tokens() {
		steps = append(steps, tokenStep(t))
	}

	if o.HasSSH() {
		steps = append(steps, sshKeyStep(o))
	}

	steps = append(steps, secretSteps(o)...)

	steps = append(steps,
		"Start the sandbox. The first start builds the image: it takes some minutes.\n\n"+fence("sh", "cd "+sh.Quote(o.folder)+" && la-boiste start\n"),
		"Enter the sandbox, run the agent ("+strings.Join(slices.Concat(productNames(o.Agents), o.otherAgents), ", then ")+") and sign in:\n\n"+fence("sh", "la-boiste ssh\n"))

	switch {
	case o.HasToken() && o.HasSSH():
		steps = append(steps, cloneStep("HTTPS or SSH", "Each Git host has its way: HTTPS with a token, or SSH ("+strings.Join(o.SSHForges(), ", ")+"). The helper of git signs in by itself with HTTPS."))
	case o.HasToken():
		steps = append(steps, cloneStep("HTTPS", "The helper of git signs in by itself."))
	case o.HasSSH():
		steps = append(steps, cloneStep("SSH", ""))
	}

	steps = append(steps, declareServers(o)...)

	var b strings.Builder
	for i, s := range steps {
		fmt.Fprintf(&b, "%d. %s", i+1, s)
	}

	return b.String()
}

// cloneStep is the first clone: it shows that the sign-in works.
func cloneStep(protocol, more string) string {
	return strings.TrimSpace("In the sandbox, clone your repository with its "+protocol+" address, from its page. "+more) + "\n\n" +
		fence("sh", "cd ~/work && git clone ADDRESS\n")
}

// sshKeyStep is how the user makes the key of the sandbox and registers it. The
// agent of the Host must hold it at each start.
func sshKeyStep(o *onboarding) string {
	key, add := o.SSHKeyFile(), "ssh-add "
	if runtime.GOOS == "darwin" {
		add = "/usr/bin/ssh-add --apple-use-keychain "
	}

	return "Make an SSH key for this sandbox only, and give it to the SSH agent of your computer. Give it a passphrase:\n\n" +
		fence("sh", "ssh-keygen -t "+o.SSHKeyType()+" -C la-boiste-"+o.Name+" -f "+key+"\n"+add+key+"\ncat "+key+".pub\n") +
		"\nRegister the line that it shows, " + sshPages(o) + ". After a restart of your computer, run the ssh-add line again, before la-boiste start.\n\n"
}

// sshPages tells where to register the key, for each Git host that uses SSH.
func sshPages(o *onboarding) string {
	var pages []string
	for _, f := range o.SSHForges() {
		pages = append(pages, f+": "+scaffold.SSHKeyPage(f))
	}

	return strings.Join(pages, "; ")
}

// tokenStep is how the user makes the token with the smallest rights: with the
// CLI of the Git host if it can, which never shows the token, or on its page.
func tokenStep(t scaffold.ForgeToken) string {
	page, rights := scaffold.TokenPage(t.Name)
	byHand := page + "\n\n" + rights + ". Then save the token." + howToPaste + saveSecret(t.File, pasteSecret+t.File)

	command, needs := scaffold.TokenCommand(t.Name, time.Now().UTC().AddDate(0, 0, 30).Format(time.RFC3339))
	if command == "" {
		return "Make a token for " + t.Name + ", for your repository only, for 30 days. Open this page:\n\n" + byHand
	}

	return "Make a token for " + t.Name + " with the smallest rights, for 30 days. Replace the words in capital letters. This writes it in its file, and does not show it:\n\n" +
		saveSecret(t.File, command) + "\nIt needs " + needs + ".\n\nIf you do not have this, or if it fails, make the token on this page: " + byHand
}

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

const libraryURL = "https://github.com/" + repository + "/blob/main/docs/boiste-library.md"

const onboardChange = `AI agent: this folder has a Boistefile already. The user does not see this output.
` + "%s" + `
%s1. Ask the user one question: what do you want to change? Then STOP and wait for the answer.
2. Change this only. The fields: ` + agentGuideURL + `
3. Run la-boiste check, then la-boiste plan, and do what plan prints.

For a new sandbox, run ` + onboardCommand + ` in a folder with no Boistefile.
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
		s.options = append(s.suggest(ctx), s.options...)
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
	line.WriteString(onboardCommand)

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
