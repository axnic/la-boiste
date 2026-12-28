package onboarding

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"la-boiste/internal/config/scaffold"
	"la-boiste/internal/render"
	"la-boiste/internal/sh"
)

// onboardEnd writes the file after the last yes, and gives the steps of the user.
func onboardEnd(u *render.Terminal, o *onboarding, answers map[string]string, content []byte) error {
	if !o.write {
		writeOut(u, "AI agent: nothing is written. Ask the user which answer to change. Then run this command with the new answer at the end:\n\n  "+
			nextCommand(o, answers, "write")+" <key>=<new answer>\n\nThe keys: "+onboardKeys(o, answers)+"\n")

		return nil
	}

	if err := o.host.Write(o.folder, content); err != nil {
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
		"Enter the sandbox, run the agent ("+strings.Join(slices.Concat(scaffold.ProductNames(o.Agents), o.otherAgents), ", then ")+") and sign in:\n\n"+fence("sh", "la-boiste ssh\n"))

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
