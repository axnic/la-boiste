package onboarding

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"la-boiste/internal/config/scaffold"
	"la-boiste/internal/sh"
)

var (
	languageName = regexp.MustCompile(`^[a-z][a-z0-9+#-]*$`)
	apkPackage   = regexp.MustCompile(`^[a-z0-9][a-z0-9._+-]*$`)
	miseTool     = regexp.MustCompile(`^([a-z0-9][a-zA-Z0-9:/@._-]*)@([a-zA-Z0-9][a-zA-Z0-9._+-]*)$`)
	caVariable   = regexp.MustCompile(`^[A-Z][A-Z0-9_]*(CA|CERT|SSL)[A-Z0-9_]*$`)
	homeFolder   = regexp.MustCompile(`^\.?[a-zA-Z0-9][a-zA-Z0-9._-]*(/\.?[a-zA-Z0-9][a-zA-Z0-9._-]*)*$`)
	hostName     = regexp.MustCompile(`^(\*\.)?[a-z0-9-]+(\.[a-z0-9-]+)+$`)
)

// checkOther refuses a name that must not go in an issue: the address of a
// server, which can be private.
func checkOther(v string) error {
	if !languageName.MatchString(v) {
		return fmt.Errorf("use a name of the library, or the name of another product in lower case, never an address")
	}

	return nil
}

// toInstall are the languages and the agents that the user must describe.
func toInstall(o *onboarding) []string { return slices.Concat(o.others, o.otherAgents) }

func hasOthers(o *onboarding) bool { return len(toInstall(o)) > 0 }

// An issue tells the maintainers what the library does not have.
type issue struct{ search, title, body string }

func issues(o *onboarding) []issue {
	var (
		all   []issue
		found string
	)

	if hasOthers(o) {
		found = " `la-boiste onboarding` wrote this by hand, for " + strings.Join(toInstall(o), ", ") + ":\n\n- Install: " + installList(o) +
			"\n- Hosts of the build: " + listOrNone(o.BuildHosts) + "\n- Hosts of the sandbox: " + listOrNone(o.Hosts) + "\n\nIt was not tested when this issue was written."
	}

	if len(o.others) > 0 {
		all = append(all, newIssue(strings.Join(o.others, " OR "), strings.Join(o.others, ", "), "languages", "lang.go", "`la-boiste onboarding`", found))
	}

	for _, a := range o.otherAgents {
		all = append(all, newIssue(a, a, "agents", "agentic.codex", "`la-boiste init` and `la-boiste onboarding`", found))
	}

	for _, f := range o.otherForges {
		all = append(all, newIssue(f, f, "Git providers", "scm.gitlab", "`la-boiste init` and `la-boiste onboarding`", ""))
	}

	return all
}

func newIssue(search, names, kind, like, commands, found string) issue {
	pkg, _, _ := strings.Cut(like, ".")

	return issue{
		search: search,
		title:  "Add " + names + " to the " + kind + " of the library",
		body: "## Problem\n\nThe library has no helper for " + names + "." + found +
			"\n\n## Proposed behavior\n\nA helper in `la-boiste.dev/boiste/mise/" + pkg + "`, like `" + like + "`, and a choice in " + commands + ".\n\n" +
			"## Security check\n\nIt opens the hosts of " + names + ", only for a sandbox that uses it.\n",
	}
}

// onboardIssues is what the agent does to tell the maintainers. An issue is
// public: the user reads it first, and it holds nothing about the user.
func onboardIssues(o *onboarding) string {
	all := issues(o)
	if len(all) == 0 {
		return ""
	}

	var b strings.Builder

	b.WriteString("THEN, after the build or its no, propose to tell the maintainers what la-boiste does not have. If the build changed packages or hosts, correct them in the text. If it passed, say so in place of \"It was not tested\". For each issue below:\n\n" +
		"1. Look for one that exists, open or closed, with its search command. With no gh: https://github.com/" + scaffold.Repository + "/issues\n" +
		"2. There is one: give its link to the user, and open nothing.\n" +
		"3. There is none: show its title and its text to the user, say that an issue is public, and ask if you open it. Only for a yes, run its create command. With no gh, or if the user prefers to send it, give its link: it fills the form, and the user sends it.\n\n" +
		"Ask one time for all of them: the user can accept some of them only. Add nothing about the user, the project or the computer.\n\n")

	for _, i := range all {
		b.WriteString("- " + i.title + "\n\n" +
			"   gh issue list --repo " + scaffold.Repository + " --state all --search " + sh.Quote(i.search) + "\n\n" +
			"   gh issue create --repo " + scaffold.Repository + " --title " + sh.Quote(i.title) + " --body " + sh.Quote(i.body) + "\n\n" +
			"   https://github.com/" + scaffold.Repository + "/issues/new?" + url.Values{"title": {i.title}, "body": {i.body}}.Encode() + "\n\n")
	}

	return b.String()
}

func installList(o *onboarding) string {
	var items []string

	for _, p := range o.Packages {
		items = append(items, "`"+p+"` (apk)")
	}

	for _, t := range o.Tools {
		items = append(items, "`"+t.Name+"@"+t.Version+"` (mise)")
	}

	for _, v := range o.CAVars {
		items = append(items, "`"+v+"` (file of CA certificates)")
	}

	for _, f := range o.States {
		items = append(items, "`~/"+f+"` (volume)")
	}

	return listOrNone(items)
}

func listOrNone(items []string) string {
	if len(items) == 0 {
		return noAnswer
	}

	return strings.Join(items, ", ")
}
