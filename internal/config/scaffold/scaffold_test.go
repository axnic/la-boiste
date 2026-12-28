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

// products are the products of the library, as the CLI gives them to File.
func products(t *testing.T, pkg string, names ...string) []scaffold.Product {
	t.Helper()

	library, err := config.Library()
	if err != nil {
		t.Fatal(err)
	}

	var all []scaffold.Product

	for _, c := range library {
		for _, p := range c.Products {
			if c.Package != pkg || len(names) > 0 && !slices.Contains(names, p.Name) {
				continue
			}

			product := scaffold.Product{Package: pkg, Name: p.Name, NoHost: p.NoHost}
			for _, v := range p.Volumes {
				product.Volumes = append(product.Volumes, scaffold.Volume{Param: v.Name, Kind: v.Kind, Mount: v.Mount})
			}

			all = append(all, product)
		}
	}

	return all
}

// forges are the forges of the library, then NoForge.
func forges(t *testing.T) []string {
	t.Helper()

	var names []string
	for _, p := range products(t, "scm") {
		names = append(names, p.Name)
	}

	return append(names, scaffold.NoForge)
}

// Each forge gives a file that the library accepts, with any author. The tests
// of the CLI write each product of the library.
func TestFile(t *testing.T) {
	claude := products(t, "agentic", "claude")

	for _, forge := range forges(t) {
		for _, gitName := range []string{"", "Zoé O'Neil", `a "quote"`, "{{x}}"} {
			t.Run(forge+"/"+gitName, func(t *testing.T) {
				check(t, scaffold.Options{Name: "x", Agents: claude, Forge: forge, GitName: gitName, GitEmail: "z@example.com"})
			})
		}
	}
}

// The token of each forge, the SSH key and the large size give a file that the
// library accepts, and so does an agent that the library does not have.
func TestFileOfTheOnboarding(t *testing.T) {
	claude := products(t, "agentic", "claude")

	t.Run("no agent of the library", func(t *testing.T) {
		check(t, scaffold.Options{Name: "x", Forge: scaffold.NoForge, Tools: []scaffold.Tool{{Name: "pipx:mistral-vibe", Version: "3.2.9"}}, States: []string{".vibe", ".config/vibe"}, Hosts: []string{"api.mistral.ai"}})
	})

	for _, forge := range forges(t) {
		t.Run("token/"+forge, func(t *testing.T) {
			check(t, scaffold.Options{Name: "x", Agents: claude, Forge: forge, Token: true, Large: true})
			check(t, scaffold.Options{Name: "x", Agents: claude, Forge: forge, SSH: true})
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

	for _, forge := range forges(t) {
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

func TestName(t *testing.T) {
	for in, want := range map[string]string{"My Site": "my-site", "a.b_c": "a-b-c", "-x-": "x", "été": "t", "/": "sandbox", "": "sandbox"} {
		if got := scaffold.Name(in); got != want {
			t.Errorf("Name(%q) = %q, want %q", in, got, want)
		}
	}
}
