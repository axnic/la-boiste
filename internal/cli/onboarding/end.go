package onboarding

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"time"

	"la-boiste/internal/config/scaffold"
	"la-boiste/internal/render"
	"la-boiste/internal/sh"
)

// finish writes the file after the last yes, and gives the steps of the user.
func finish(u *render.Terminal, o *setup, answers map[string]string, content []byte) error {
	if !o.write {
		writeOut(u, "AI agent: nothing is written. Ask the user which answer to change. Then run this command, with the new answer at its end:\n\n  "+
			nextCommand(o, answers, "write")+" <key>=<new answer>\n\nThe keys: "+answeredKeys(o, answers)+"\n")

		return nil
	}

	if err := o.host.Write(o.folder, content); err != nil {
		return err
	}

	writeOut(u, "AI agent: the file is written. This is the last step of the onboarding.\n"+formRule+"\n"+
		finalCheck(o)+
		researchServers(o)+
		show("The file is written: "+o.path()+"\n\nDo these steps in a terminal:\n\n"+userSteps(o))+
		installReminder(o)+
		offerBuild(o)+
		issueRule(o)+
		checkAgain(o)+
		"THEN STOP. Do not run start, and do not offer it. The user must read the changes of start and answer it.\n"+
		editRule(o)+
		"\n"+networkFacts)

	return nil
}

// editRule tells the agent that the file is not limited to the answers.
func editRule(o *setup) string {
	var absent string
	if len(o.otherForges) > 0 {
		absent = "Not in the file yet: the Git host " + strings.Join(o.otherForges, ", ") + ".\n"
	}

	return "THE QUESTIONS ARE NOT THE LIMIT. You can edit Boistefile.cue yourself. Add what the onboarding does not take, for example:\n" +
		"- a version, a package, a variable or a volume\n" +
		"- one more host, or an MCP server on the Internet\n" +
		"- a Git host that la-boiste does not have.\n" +
		absent +
		"Did the user ask for something that the file does not have? Propose this change now, as one question.\n" +
		"For a yes:\n" +
		"1. Read " + agentGuideURL + ".\n" +
		"2. Edit the file and show the diff.\n" +
		"3. In its folder, run la-boiste check and la-boiste plan. Obey the output of plan.\n" +
		"Ask first, with the reason, for a new host, a command on this computer, another base image or a secret.\n"
}

// finalCheck makes the agent always check the file on the disk. The files of
// the secrets are not there yet: the user makes them in the steps.
func finalCheck(o *setup) string {
	text := "ALWAYS RUN THE CHECK, before you show the steps. Run this now:\n\n  " + checkCommand(o) + "\n\n" +
		"- Exit code 0: tell the user in one line that the check passes. The user already accepted the plan. Do not show it again, even if check asks for it.\n"
	if hasSecrets(o) {
		text += "- The only errors can be \"the file does not exist\", for a secret or for the SSH key. This is normal now: the steps below make these files. Tell the user which files are missing. Do not make them yourself.\n"
	}

	return text + "- Another error: correct the file, show the change to the user, and run the check again. Show the steps only after that.\n" +
		"Run it again after each change of the file.\n\n"
}

// offerBuild makes the agent propose the build, and repair the file when it
// fails. The yes of the user covers the builds and no new access: a build ID
// changes with each correction, so the question says what the yes accepts.
func offerBuild(o *setup) string {
	build := "la-boiste build -c " + sh.Quote(o.path())

	return "PROPOSE THE BUILD, at the end of the same message, as one question:\n\n" +
		"  Do you want me to build the images now? It takes some minutes and starts nothing. If a build fails, I correct the file and build again. Before a new host, a command on this computer or another base image, I ask you.\n\n" +
		"Then END YOUR TURN and wait. The secrets are not necessary for this. For a no, continue: the first start builds the images.\n" +
		"For a yes:\n\n" +
		"1. Run: " + build + "\n" +
		"   It exits with code 3 and gives an ID for each thing.\n" +
		"   The yes covers each box \"build\", also after a correction: run the command again with their --allow-<id>. Do not ask again.\n" +
		"   The yes does not cover a box \"command\": show it and ask.\n" +
		"   A build is long. Run it in the background, or with the longest time limit of your tool. Do not stop it because it is slow.\n" +
		"2. If it fails, read the error. Find the cause in the documentation of the package or of the tool. Correct only Boistefile.cue.\n" +
		"   You can correct a wrong name or version of a package, or add a missing package.\n" +
		"   Ask first, with the reason, for a new host in any list, a command on this computer, another base image or a secret.\n" +
		"   Ask also before you remove something that the user asked for. Never open the network to make a build pass.\n" +
		"   Then run the check again, and the build again. A new build has a new ID.\n" +
		"3. STOP after 3 corrections. STOP also if the cause is not in the file (disk, network of this computer, msb). Then show the error and what you tried.\n" +
		"4. If it passes, say it in one line. Show each change of the file as a diff. If you changed nothing, say so. The step \"Start the sandbox\" is then fast.\n\n"
}

// checkAgain is the check with the files of the secrets.
func checkAgain(o *setup) string {
	if !hasSecrets(o) {
		return ""
	}

	return "Before the start step, ask the user to tell you when they saved the secrets and the SSH key. Then run the check again: " + checkCommand(o) + "\nIt must exit with code 0. Do not say that the sandbox is ready before that.\n\n"
}

func checkCommand(o *setup) string {
	return "la-boiste check -c " + sh.Quote(o.path())
}

func hasSecrets(o *setup) bool {
	return o.HasToken() || o.HasSSH() || slices.ContainsFunc(o.Servers, func(s scaffold.Server) bool { return len(s.Secrets) > 0 })
}

// userSteps are the commands that the user runs after the onboarding.
func userSteps(o *setup) string {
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
		"Enter the sandbox, run the agent ("+strings.Join(o.agentNames(), ", then ")+") and sign in:\n\n"+fence("sh", "la-boiste ssh\n"))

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
func sshKeyStep(o *setup) string {
	key, add := o.SSHKeyFile(), "ssh-add "
	if runtime.GOOS == "darwin" {
		add = "/usr/bin/ssh-add --apple-use-keychain "
	}

	return "Make an SSH key for this sandbox only, and give it to the SSH agent of your computer. Give it a passphrase:\n\n" +
		fence("sh", "ssh-keygen -t "+o.SSHKeyType()+" -C la-boiste-"+o.Name+" -f "+key+"\n"+add+key+"\ncat "+key+".pub\n") +
		"\nRegister the line that it shows: " + sshPages(o) + ". After a restart of your computer, run the ssh-add line again before la-boiste start.\n\n"
}

// sshPages tells where to register the key, for each Git host that uses SSH.
func sshPages(o *setup) string {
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
		return "Make a token for " + t.Name + " for 30 days, for your repository only. Open this page:\n\n" + byHand
	}

	return "Make a token for " + t.Name + " with the smallest rights, for 30 days. Replace the words in capital letters. The command writes the token in its file and does not show it:\n\n" +
		saveSecret(t.File, command) + "\nIt needs " + needs + ".\n\nIf you do not have this, or if it fails, make the token on this page: " + byHand
}
