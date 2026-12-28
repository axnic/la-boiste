package cli

import (
	"fmt"
	"net/url"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/config/scaffold"
	"la-boiste/internal/sh"
)

// What the library does not have. For a language or an agent CLI, the agent finds
// how to install it and which hosts it needs, and the user accepts each one. A
// Git host is not in the file. For all of them, the agent can tell the
// maintainers with an issue.

const repository = "axnic/la-boiste"

// otherNames are usual names of products of the library, by package.
var otherNames = map[string]map[string]string{
	"lang": {"javascript": "node", "nodejs": "node", "golang": "go"},
	"agentic": {
		"claude-code": "claude", "codex-cli": "codex", "gemini-cli": "gemini",
		"github-copilot": "copilot", "copilot-cli": "copilot", "qwen-code": "qwen",
	},
}

// category is the products of a package of the library.
func category(pkg string) (config.Category, error) {
	all, err := config.Library()
	if err != nil {
		return config.Category{}, err
	}

	i := slices.IndexFunc(all, func(c config.Category) bool { return c.Package == pkg })
	if i < 0 {
		return config.Category{}, fmt.Errorf("the library has no package %s", pkg)
	}

	return all[i], nil
}

// findProduct is the product of the package that v names, never by a part of a
// word: its name, a usual name (otherNames), the last part of a variant ("deno"
// for "node.deno"), or its name with hyphens that the library does not have
// ("mistral-vibe"). found is false for a name that the library does not have.
func findProduct(pkg, v string) (p scaffold.Product, found bool, err error) {
	c, err := category(pkg)
	if err != nil {
		return p, false, err
	}

	if name, ok := otherNames[pkg][v]; ok {
		v = name
	}

	i := slices.IndexFunc(c.Products, func(p config.Product) bool { return p.Name == v })

	if i < 0 {
		var like, group []string

		for j, p := range c.Products {
			if strings.HasSuffix(p.Name, "."+v) || p.Name == strings.ReplaceAll(v, "-", "") {
				like, i = append(like, p.Name), j
			}

			if strings.HasPrefix(p.Name, v+".") {
				group = append(group, p.Name)
			}
		}

		switch {
		case len(like) > 1:
			return p, false, fmt.Errorf("for %s, use %s", v, strings.Join(like, " or "))
		case i < 0 && len(group) > 0:
			return p, false, fmt.Errorf("for %s, use %s", v, strings.Join(group, " or "))
		case i < 0:
			return p, false, nil
		}
	}

	found = true
	lib := c.Products[i]

	if len(lib.Missing) > 0 {
		return p, false, fmt.Errorf("%s.%s needs %s, which has no default: write its #use in the file (%s)", pkg, lib.Name, strings.Join(lib.Missing, ", "), libraryURL)
	}

	p = scaffold.Product{Package: pkg, Name: lib.Name, NoHost: lib.NoHost}
	for _, v := range lib.Volumes {
		p.Volumes = append(p.Volumes, scaffold.Volume{Param: v.Name, Kind: v.Kind, Mount: v.Mount})
	}

	return p, found, nil
}

// add appends p to the list, one time.
func add(list []scaffold.Product, p scaffold.Product) []scaffold.Product {
	if slices.ContainsFunc(list, func(q scaffold.Product) bool { return q.Package == p.Package && q.Name == p.Name }) {
		return list
	}

	return append(list, p)
}

// productNames are the names of the products of the list.
func productNames(list []scaffold.Product) []string {
	names := make([]string, len(list))
	for i, p := range list {
		names[i] = p.Name
	}

	return names
}

// forgeNames are the forges of the library, then NoForge.
func forgeNames() ([]string, error) {
	c, err := category("scm")

	return append(c.Names(), scaffold.NoForge), err
}

var (
	languageName = regexp.MustCompile(`^[a-z][a-z0-9+#-]*$`)
	apkPackage   = regexp.MustCompile(`^[a-z0-9][a-z0-9._+-]*$`)
	miseTool     = regexp.MustCompile(`^([a-z0-9][a-zA-Z0-9:/@._-]*)@([a-zA-Z0-9][a-zA-Z0-9._+-]*)$`)
	caVariable   = regexp.MustCompile(`^[A-Z][A-Z0-9_]*(CA|CERT|SSL)[A-Z0-9_]*$`)
	homeFolder   = regexp.MustCompile(`^\.?[a-zA-Z0-9][a-zA-Z0-9._-]*(/\.?[a-zA-Z0-9][a-zA-Z0-9._-]*)*$`)
	hostName     = regexp.MustCompile(`^(\*\.)?[a-z0-9-]+(\.[a-z0-9-]+)+$`)
)

// setAgents keeps the agents of the library, and the names of the others.
func setAgents(o *onboarding, v string) error {
	o.Agents, o.otherAgents = nil, nil

	for a := range strings.SplitSeq(v, ",") {
		a = strings.TrimSpace(a)

		p, found, err := findProduct("agentic", a)

		switch {
		case err != nil:
			return err
		case found:
			o.Agents = add(o.Agents, p)
		default:
			if err := checkOther(a); err != nil {
				return err
			}

			if !slices.Contains(o.otherAgents, a) {
				o.otherAgents = append(o.otherAgents, a)
			}
		}
	}

	return nil
}

// setForge keeps the Git hosts. With another one, the file opens no Git host
// for it.
func setForge(o *onboarding, v string) error {
	o.Forges, o.otherForges = nil, nil
	o.Token, o.SSH = false, false // the answer git-access is for other Git hosts

	names := strings.Split(v, ",")
	if slices.Contains(names, scaffold.NoForge) {
		if len(names) > 1 {
			return fmt.Errorf("use %s alone", scaffold.NoForge)
		}

		return nil
	}

	for _, n := range names {
		n = strings.TrimSpace(n)

		p, found, err := findProduct("scm", n)
		if err != nil {
			return err
		}

		if found {
			if !slices.Contains(o.Forges, p.Name) {
				o.Forges = append(o.Forges, p.Name)
			}

			continue
		}

		if err := checkOther(n); err != nil {
			return err
		}

		o.otherForges = append(o.otherForges, n)
	}

	return nil
}

// checkOther refuses a name that must not go in an issue: the address of a
// server, which can be private.
func checkOther(v string) error {
	if !languageName.MatchString(v) {
		return fmt.Errorf("use a name of the library, or the name of another product in lower case, never an address")
	}

	return nil
}

// setLanguages keeps the languages of the library, and the names of the others.
func setLanguages(o *onboarding, v string) error {
	o.Languages, o.others = nil, nil

	if v == noAnswer {
		return nil
	}

	for l := range strings.SplitSeq(v, ",") {
		l = strings.TrimSpace(l)

		p, found, err := findProduct("lang", l)

		switch {
		case err != nil:
			return err
		case found:
			o.Languages = add(o.Languages, p)
		case !languageName.MatchString(l):
			return fmt.Errorf("use a name of the library, none, or the name of another language in lower case")
		case !slices.Contains(o.others, l):
			o.others = append(o.others, l)
		}
	}

	return nil
}

// setExtras keeps the presets, the ADEs or the IDEs: only of the library.
func setExtras(o *onboarding, pkg, v string) error {
	o.Extras = slices.DeleteFunc(o.Extras, func(p scaffold.Product) bool { return p.Package == pkg })

	if v == noAnswer {
		return nil
	}

	for name := range strings.SplitSeq(v, ",") {
		p, found, err := findProduct(pkg, strings.TrimSpace(name))

		switch {
		case err != nil:
			return err
		case !found:
			c, err := category(pkg)
			if err != nil {
				return err
			}

			return fmt.Errorf("use %s, or none", strings.Join(c.Names(), ", "))
		}

		o.Extras = add(o.Extras, p)
	}

	return nil
}

// toInstall are the languages and the agents that the user must describe.
func toInstall(o *onboarding) []string { return slices.Concat(o.others, o.otherAgents) }

func hasOthers(o *onboarding) bool { return len(toInstall(o)) > 0 }

// setInstall reads apk:<package>, mise:<tool>@<version>, ca:<variable> and
// state:<folder>.
func setInstall(o *onboarding, v string) error {
	o.Packages, o.Tools, o.CAVars, o.States = nil, nil, nil, nil

	for item := range strings.SplitSeq(v, ",") {
		source, name, _ := strings.Cut(strings.TrimSpace(item), ":")
		tool := miseTool.FindStringSubmatch(name)

		switch {
		case source == "apk" && apkPackage.MatchString(name):
			o.Packages = append(o.Packages, name)
		case source == "mise" && tool != nil:
			o.Tools = append(o.Tools, scaffold.Tool{Name: tool[1], Version: tool[2]})
		case source == "ca" && caVariable.MatchString(name):
			o.CAVars = append(o.CAVars, name)
		case source == "state" && homeFolder.MatchString(name) && !slices.Contains(o.States, name):
			o.States = append(o.States, name)
		default:
			return fmt.Errorf("use apk:<package>, mise:<tool>@<version>, ca:<VARIABLE> or state:<folder of the home>, with commas between them")
		}
	}

	if !o.HasExtra() {
		return fmt.Errorf("give one apk:<package> or mise:<tool>@<version> at least")
	}

	return nil
}

// setHosts reads the hosts of a list, on port 443 only.
func setHosts(to *[]string, v string) error {
	*to = nil

	if v == noAnswer {
		return nil
	}

	for h := range strings.SplitSeq(v, ",") {
		h = strings.TrimSuffix(strings.TrimSpace(h), ":443")
		if !hostName.MatchString(h) {
			return fmt.Errorf("use names of hosts with commas between them, or none. The port is 443")
		}

		*to = append(*to, h)
	}

	return nil
}

// otherSteps are the questions about the languages and the agents that the
// library does not have.
func otherSteps(o *onboarding) []onboardStep {
	names := strings.Join(toInstall(o), ", ")

	return []onboardStep{
		{
			key: "install", when: hasOthers,
			ask: "la-boiste does not know " + names + " yet. How do I install it in the sandbox?",
			find: "Find how to install each of these: " + names + ". Check the names, do not guess:\n" +
				"  1. A package of the image (the best way: no new host for the build):\n" +
				"     curl -fsSL https://apk.cgr.dev/chainguard/" + apkArch() + "/APKINDEX.tar.gz | tar xzO APKINDEX | grep '^P:<name>'\n" +
				"  2. If there is none, a tool of mise: https://mise.jdx.dev/registry.html, or a package: mise:pipx:<package>@<version> (add apk:uv and apk:python-3.13), mise:npm:<package>@<version> (add apk:nodejs-24 and apk:npm)\n" +
				"  3. The network of the sandbox has its own CA. A program with its own list of CAs refuses it: find the variable that gives it a file of certificates, for example ca:HEX_CACERTS_PATH for Elixir. No such variable: add no ca:.\n" +
				"  4. For an agent, each folder of the home where it keeps its sign-in, its settings and its list of MCP servers: state:<folder>, for example state:.vibe or state:.config/muse. A volume keeps it after a rebuild.\n" +
				"  Add what a language needs at run time (Elixir needs Erlang), and its package manager.",
			options: []string{"apk:<package>,mise:<tool>@<version>,ca:<VARIABLE>,state:<folder>: what you found. Say in the description what each one is"},
			hint:    "what the user prefers, in the same form",
			set:     setInstall,
		},
		{
			key: "build-hosts", when: func(o *onboarding) bool { return hasOthers(o) && len(o.Tools) > 0 },
			ask:     "To install it, the build of the image must download from these hosts. Do you accept them? The agent in the sandbox cannot reach them.",
			find:    "Find the hosts from which mise downloads these tools: the page of the tool on https://mise.jdx.dev. For pipx:, pypi.org and files.pythonhosted.org. For npm:, registry.npmjs.org. github.com, release-assets.githubusercontent.com and nodejs.org are open already.",
			options: []string{"<host>,<host>: the hosts that you found. Say what each one is for", "none: no other host. The installation can fail"},
			hint:    "other hosts, with commas",
			set:     func(o *onboarding, v string) error { return setHosts(&o.BuildHosts, v) },
		},
		{
			key: "hosts", when: func(o *onboarding) bool { return hasOthers(o) && !o.Open },
			ask:     "To work, " + names + " must reach these hosts from the sandbox. Do you accept them? The agent in the sandbox can also send data to them.",
			find:    "Find in the documentation the hosts of " + names + ": for a language, its package registry; for an agent, its API and its sign-in. Propose the fewest hosts, and no wildcard if you can.",
			options: []string{"<host>,<host>: the hosts that you found. Say what each one is for", "none: no other host. A language cannot download libraries, and an agent does not work"},
			hint:    "other hosts, with commas",
			set:     func(o *onboarding, v string) error { return setHosts(&o.Hosts, v) },
		},
	}
}

// apkArch is the name of the architecture in the index of the packages.
func apkArch() string {
	if runtime.GOARCH == "arm64" {
		return "aarch64"
	}

	return "x86_64"
}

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
		"1. Look for one that exists, open or closed, with its search command. With no gh: https://github.com/" + repository + "/issues\n" +
		"2. There is one: give its link to the user, and open nothing.\n" +
		"3. There is none: show its title and its text to the user, say that an issue is public, and ask if you open it. Only for a yes, run its create command. With no gh, or if the user prefers to send it, give its link: it fills the form, and the user sends it.\n\n" +
		"Ask one time for all of them: the user can accept some of them only. Add nothing about the user, the project or the computer.\n\n")

	for _, i := range all {
		b.WriteString("- " + i.title + "\n\n" +
			"   gh issue list --repo " + repository + " --state all --search " + sh.Quote(i.search) + "\n\n" +
			"   gh issue create --repo " + repository + " --title " + sh.Quote(i.title) + " --body " + sh.Quote(i.body) + "\n\n" +
			"   https://github.com/" + repository + "/issues/new?" + url.Values{"title": {i.title}, "body": {i.body}}.Encode() + "\n\n")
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
