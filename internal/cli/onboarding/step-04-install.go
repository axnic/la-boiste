package onboarding

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	"la-boiste/internal/config/scaffold"
)

// installStep asks how to install what the library does not have.
func installStep(o *onboarding) onboardStep {
	names := strings.Join(toInstall(o), ", ")

	return onboardStep{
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
	}
}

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

// apkArch is the name of the architecture in the index of the packages.
func apkArch() string {
	if runtime.GOARCH == "arm64" {
		return "aarch64"
	}

	return "x86_64"
}
