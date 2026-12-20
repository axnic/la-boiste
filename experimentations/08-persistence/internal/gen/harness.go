package gen

import (
	"fmt"
	"sort"
	"strings"
)

// Each harness goes where its own install method puts it: npm global prefix
// (/usr/local on Wolfi: /usr/local/lib/node_modules, commands in
// /usr/local/bin, root owned);
// goose in ~/.local/bin of the agent, the default of its installer.

// Harness is one agent CLI and how the image installs it.
type Harness struct {
	Bin     string   // command name
	Npm     string   // npm package, when the method is npm
	Domains []string // build network the install needs
}

var npmDomains = []string{"registry.npmjs.org"}

// Harnesses is the catalog: the most used agents that Orca runs.
var Harnesses = map[string]Harness{
	"claude":   {Bin: "claude", Npm: "@anthropic-ai/claude-code", Domains: append(npmDomains, "storage.googleapis.com")},
	"codex":    {Bin: "codex", Npm: "@openai/codex", Domains: npmDomains},
	"gemini":   {Bin: "gemini", Npm: "@google/gemini-cli", Domains: npmDomains},
	"opencode": {Bin: "opencode", Npm: "opencode-ai", Domains: npmDomains},
	"copilot":  {Bin: "copilot", Npm: "@github/copilot", Domains: npmDomains},
	"qwen":     {Bin: "qwen", Npm: "@qwen-code/qwen-code", Domains: npmDomains},
	"auggie":   {Bin: "auggie", Npm: "@augmentcode/auggie", Domains: npmDomains},
	// Release binary of GitHub (glibc, arm64).
	"goose": {Bin: "goose", Domains: []string{"github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com"}},
}

// HarnessDomains is the build network that the harnesses of s need.
func HarnessDomains(names map[string]string) []string {
	set := map[string]bool{}
	for n := range names {
		for _, d := range Harnesses[n].Domains {
			set[d] = true
		}
	}
	return keys(set)
}

// harnessSteps writes the Dockerfile step of the harnesses: one RUN as root.
func harnessSteps(w func(string, ...any), names map[string]string) error {
	if len(names) == 0 {
		return nil
	}
	var npm []string
	for _, n := range keys(names) {
		h, ok := Harnesses[n]
		if !ok {
			return fmt.Errorf("harness %s: not in the catalog", n)
		}
		if h.Npm != "" {
			npm = append(npm, n)
		}
	}
	// One RUN as root for apk, npm and goose: each layer is a full copy of
	// its parent in the native snapshotter of BuildKit.
	run := []string{"apk add --no-cache curl bzip2"}
	if len(npm) > 0 {
		run[0] += " nodejs-24 npm"
		// npm 12 blocks install scripts by default; allow only the harness
		// packages (claude and opencode fetch their native binary there).
		var pkgs, allow []string
		for _, n := range npm {
			pkgs = append(pkgs, Harnesses[n].Npm+"@"+names[n])
			allow = append(allow, Harnesses[n].Npm)
		}
		run = append(run, fmt.Sprintf("npm install -g --no-fund --no-audit --cache /tmp/lb-npm --allow-scripts=%s %s",
			strings.Join(allow, ","), strings.Join(pkgs, " ")), "rm -rf /tmp/lb-npm")
	}
	if v, ok := names["goose"]; ok {
		run = append(run, fmt.Sprintf("mkdir -p %[1]s/.local/bin && curl -fsSL %[2]s | tar -xj -C %[1]s/.local/bin && chown -R agent:agent %[1]s/.local", home, gooseURL(v)))
	}
	w("RUN %s", strings.Join(run, " && "))
	w("ENV PATH=%s/.local/bin:$PATH NPM_CONFIG_UPDATE_NOTIFIER=false DISABLE_AUTOUPDATER=1", home)
	return nil
}

func gooseURL(v string) string {
	const asset = "goose-aarch64-unknown-linux-gnu.tar.bz2"
	if v == "latest" {
		return "https://github.com/block/goose/releases/latest/download/" + asset
	}
	return "https://github.com/block/goose/releases/download/v" + strings.TrimPrefix(v, "v") + "/" + asset
}

// HarnessNames is the sorted list of harness ids.
func HarnessNames() []string {
	n := make([]string, 0, len(Harnesses))
	for k := range Harnesses {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}
