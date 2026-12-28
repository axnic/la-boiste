package onboarding

import (
	"fmt"
	"runtime"
	"strings"

	"la-boiste/internal/config/scaffold"
)

// installStep asks how to install what the library does not have.
func installStep(o *setup) step {
	names := strings.Join(toInstall(o), ", ")

	return step{
		key: "install", when: hasOthers,
		ask: "la-boiste does not know " + names + " yet. How do I install it in the sandbox?",
		find: "Find how to install each of these: " + names + ". Check the names. Do not guess.\n" +
			"  1. Use a package of the image if there is one. It is the best way, because the build needs no new host:\n" +
			"     curl -fsSL https://apk.cgr.dev/chainguard/" + apkArch() + "/APKINDEX.tar.gz | tar xzO APKINDEX | grep '^P:<name>'\n" +
			"  2. If there is none, use a tool of mise (https://mise.jdx.dev/registry.html) or a package:\n" +
			"     - mise:pipx:<package>@<version>. Add apk:uv and apk:python-3.13.\n" +
			"     - mise:npm:<package>@<version>. Add apk:nodejs-24 and apk:npm.\n" +
			"  3. The network of the sandbox has its own CA. A program with its own list of CAs refuses it. Find the variable that gives this program a file of certificates, for example ca:HEX_CACERTS_PATH for Elixir. If there is no such variable, add no ca:.\n" +
			"  4. For an agent, find each folder of the home with its sign-in, its settings or its MCP servers. Add state:<folder> for each one, for example state:.vibe or state:.config/muse. A volume keeps it after a rebuild.\n" +
			"  Add what a language needs at run time, and its package manager. For example, Elixir needs Erlang.",
		options: []string{"apk:<package>,mise:<tool>@<version>,ca:<VARIABLE>,state:<folder>: what you found. In the description, say what each item is"},
		hint:    "what the user prefers, in the same form",
		set:     setInstall,
	}
}

// setInstall reads apk:<package>, mise:<tool>@<version>, ca:<variable> and
// state:<folder>.
func setInstall(o *setup, v string) error {
	o.Packages, o.Tools, o.CAVars, o.States = nil, nil, nil, nil

	for _, item := range values(v) {
		source, name, _ := strings.Cut(item, ":")
		tool := miseTool.FindStringSubmatch(name)

		switch {
		case source == "apk" && apkPackage.MatchString(name):
			o.Packages = appendOnce(o.Packages, name)
		case source == "mise" && tool != nil:
			o.Tools = append(o.Tools, scaffold.Tool{Name: tool[1], Version: tool[2]})
		case source == "ca" && caVariable.MatchString(name):
			o.CAVars = append(o.CAVars, name)
		case source == "state" && homeFolder.MatchString(name):
			o.States = appendOnce(o.States, name)
		default:
			return fmt.Errorf("use apk:<package>, mise:<tool>@<version>, ca:<VARIABLE> or state:<folder of the home>, with commas between them")
		}
	}

	if !o.HasExtra() {
		return fmt.Errorf("give one apk:<package> or mise:<tool>@<version> at least")
	}

	return nil
}

// apkArch is the name of the architecture in the index of the packages.
func apkArch() string {
	if runtime.GOARCH == "arm64" {
		return "aarch64"
	}

	return "x86_64"
}
