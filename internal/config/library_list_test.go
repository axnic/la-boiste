package config

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The page of the library holds the list of the library, between two markers. Write it
// with: mise run docs:library
func TestLibraryListOfTheGuide(t *testing.T) {
	const path, begin, end = "../../docs/configuration/library.md", "<!-- library:begin (generated: mise run docs:library) -->\n\n", "<!-- library:end -->"

	list, err := LibraryList()
	if err != nil {
		t.Fatal(err)
	}

	list += "\n" // a blank line before the end marker

	guide, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	head, rest, found := strings.Cut(string(guide), begin)
	old, tail, closed := strings.Cut(rest, end)

	if !found || !closed {
		t.Fatalf("%s has no markers of the list", path)
	}

	if *update {
		if err := os.WriteFile(path, []byte(head+begin+list+end+tail), 0o600); err != nil {
			t.Fatal(err)
		}
	} else if old != list {
		t.Errorf("the list of the library in %s is old: run mise run docs:library", path)
	}
}

func TestLibrary(t *testing.T) {
	all, err := Library()
	if err != nil {
		t.Fatal(err)
	}

	got := map[string][]string{}

	for _, c := range all {
		if len(c.Products) == 0 || !slices.IsSorted(c.Names()) {
			t.Errorf("%s: empty or not sorted: %v", c.Package, c.Names())
		}

		got[c.Package] = c.Names()
	}

	for pkg, names := range map[string][]string{
		"lang":    {"elixir", "node", "node.pnpm", "node.yarn", "node.bun", "node.aube", "node.deno", "python.uv", "python.poetry", "java.maven", "java.gradle", "clojure.lein", "typescript"},
		"agentic": {"aider", "auggie", "claude", "goose", "openclaude", "opencode2"},
		"scm":     {"github"},
		"preset":  {"dev.web", "devops.terraform"},
		"ade":     {"orca"},
		"ide":     {"zed"},
	} {
		for _, name := range names {
			if !slices.Contains(got[pkg], name) {
				t.Errorf("%s.%s is not in the list", pkg, name)
			}
		}
	}

	// A group and a shared shape are not products.
	if slices.Contains(got["lang"], "java") || slices.Contains(got["agentic"], "harness") || slices.Contains(got["preset"], "devops") {
		t.Errorf("a name that is not a product: %v", got)
	}

	// A new package of the library needs its category.
	folders, err := os.ReadDir("boiste/mise")
	if err != nil {
		t.Fatal(err)
	}

	for _, f := range folders {
		if _, ok := got[f.Name()]; f.IsDir() && !ok && f.Name() != "hosts" {
			t.Errorf("boiste/mise/%s has no category in Library", f.Name())
		}
	}
}

// An alias leads to one product only, and each usual name stays.
func TestAliases(t *testing.T) {
	all, err := Library()
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]string{} // "package.alias": the product

	for _, c := range all {
		taken := c.Names()

		for _, p := range c.Products {
			for _, a := range p.Aliases {
				if slices.Contains(taken, a) {
					t.Errorf("%s.%s: the alias %q is taken", c.Package, p.Name, a)
				}

				taken = append(taken, a)
				got[c.Package+"."+a] = p.Name
			}
		}
	}

	for alias, name := range map[string]string{
		"lang.golang": "go", "lang.javascript": "node", "lang.nodejs": "node",
		"agentic.claude-code": "claude", "agentic.codex-cli": "codex", "agentic.gemini-cli": "gemini",
		"agentic.github-copilot": "copilot", "agentic.copilot-cli": "copilot", "agentic.qwen-code": "qwen",
	} {
		if got[alias] != name {
			t.Errorf("alias %s: product %q, want %q", alias, got[alias], name)
		}
	}
}
