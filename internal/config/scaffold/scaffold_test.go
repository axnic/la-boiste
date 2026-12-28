package scaffold_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/config/scaffold"
)

// Each agent with each forge gives a file that the library accepts.
func TestFile(t *testing.T) {
	for _, agent := range scaffold.Agents {
		for _, forge := range scaffold.Forges {
			for _, gitName := range []string{"", "Zoé O'Neil", `a "quote"`, "{{x}}"} {
				t.Run(agent+"/"+forge+"/"+gitName, func(t *testing.T) {
					check(t, scaffold.Options{Name: "x", Agents: []string{agent}, Forge: forge, GitName: gitName, GitEmail: "z@example.com"})
				})
			}
		}
	}
}

// Each language, all of them, the token of each forge and the large size give
// a file that the library accepts.
func TestFileOfTheOnboarding(t *testing.T) {
	sets := [][]string{nil, scaffold.Languages}
	for _, l := range scaffold.Languages {
		sets = append(sets, []string{l})
	}

	for _, set := range sets {
		for _, agent := range scaffold.Agents {
			t.Run(agent+"/"+strings.Join(set, ","), func(t *testing.T) {
				check(t, scaffold.Options{Name: "x", Agents: []string{agent}, Forge: "github", Languages: set})
			})
		}
	}

	t.Run("all the agents", func(t *testing.T) {
		check(t, scaffold.Options{Name: "x", Agents: scaffold.Agents, Forge: "github", Languages: scaffold.Languages})
	})

	t.Run("no agent of the library", func(t *testing.T) {
		check(t, scaffold.Options{Name: "x", Forge: scaffold.NoForge, Tools: []scaffold.Tool{{Name: "pipx:mistral-vibe", Version: "3.2.9"}}, States: []string{".vibe", ".config/vibe"}, Hosts: []string{"api.mistral.ai"}})
	})

	for _, forge := range scaffold.Forges {
		t.Run("token/"+forge, func(t *testing.T) {
			check(t, scaffold.Options{Name: "x", Agents: []string{"claude"}, Forge: forge, Token: true, Large: true})
			check(t, scaffold.Options{Name: "x", Agents: []string{"claude"}, Forge: forge, SSH: true})
		})
	}
}

func check(t *testing.T, o scaffold.Options) {
	t.Helper()

	src, err := scaffold.File(o)
	if err != nil {
		t.Fatal(err)
	}

	if has := strings.Contains(string(src), "\t#mise: git: {name: \""+o.GitName); has != o.HasGit() {
		t.Errorf("git author in the file: %v, HasGit %v", has, o.HasGit())
	}

	path := filepath.Join(t.TempDir(), "Boistefile.cue")
	if err := os.WriteFile(path, src, 0o600); err != nil {
		t.Fatal(err)
	}

	v, err := config.Load(path)
	if err != nil {
		t.Fatalf("%v\n%s", err, src)
	}

	spec, _, err := config.Decode(v, filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}

	if len(spec.Allow()) == 0 {
		t.Error("the agent can reach no host")
	}

	if got := len(spec.Sandbox.Secrets) == 1; got != o.HasToken() {
		t.Errorf("secret in the file: %v, HasToken %v", got, o.HasToken())
	}
}

// The guide gives the same commands, pages and rights as the onboarding.
func TestTokensOfTheGuide(t *testing.T) {
	guide, err := os.ReadFile("../../../docs/sandbox/how-to-work-on-a-project.md")
	if err != nil {
		t.Fatal(err)
	}

	for _, forge := range scaffold.Forges {
		o := scaffold.Options{Forge: forge}
		command, needs := o.TokenCommand("DATE")
		page, rights := o.TokenPage()

		for _, want := range []string{command, needs, page, rights, o.SSHKeyPage()} {
			if !strings.Contains(string(guide), want) {
				t.Errorf("%s: the guide does not have %q", forge, want)
			}
		}
	}
}

// The products of the library that init does not offer: the library opens no
// host for these agents, or hosts that are not tested, and init does not offer
// the other languages (yet). init offers no preset, ADE or IDE: the list of the
// library is how an agent learns their names.
var manual = map[string][]string{
	"agentic": {
		"aider", "amp", "ante", "antigravity", "auggie", "autohand", "cline", "codebuddy",
		"commandcode", "continue", "crush", "cursor", "devin", "droid", "freebuff",
		"goose", "grok", "hermes", "jcode", "kilo", "kimi", "kiro", "mimocode",
		"minimax", "mistralvibe", "muse", "omp", "openclaude", "openclaw", "opencode2", "pi",
		"primeagent", "qoder", "qodercn", "reasonix", "trae",
	},
	"lang": {
		"bash", "clojure", "clojure.lein", "cpp", "cpp.conan", "crystal", "dart", "dotnet", "elixir", "erlang",
		"groovy", "haskell", "julia", "kotlin", "lua", "nim", "node.aube", "node.bun", "node.deno", "node.pnpm",
		"node.yarn", "ocaml", "perl", "php", "python", "python.poetry", "r", "racket", "ruby", "scala", "swift",
		"typescript", "zig",
	},
}

// A product added to the library must be offered by init, or refused here.
func TestCoversTheLibrary(t *testing.T) {
	library, err := config.Library()
	if err != nil {
		t.Fatal(err)
	}

	offered := map[string][]string{"agentic": scaffold.Agents, "scm": scaffold.Forges, "lang": scaffold.Languages}

	for _, c := range library {
		if _, ok := offered[c.Package]; !ok {
			continue // preset, ade, ide
		}

		for _, product := range c.Products {
			if !slices.Contains(offered[c.Package], product) && !slices.Contains(manual[c.Package], product) {
				t.Errorf("%s.%s is in the library, but init does not offer it", c.Package, product)
			}
		}
	}
}

func TestName(t *testing.T) {
	for in, want := range map[string]string{"My Site": "my-site", "a.b_c": "a-b-c", "-x-": "x", "été": "t", "/": "sandbox", "": "sandbox"} {
		if got := scaffold.Name(in); got != want {
			t.Errorf("Name(%q) = %q, want %q", in, got, want)
		}
	}
}
