package config

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The agent guide holds the list of the library, between two markers. Write it
// with: mise run docs:library
func TestLibraryListOfTheGuide(t *testing.T) {
	const path, begin, end = "../../docs/agent-guide.md", "<!-- library:begin (generated: mise run docs:library) -->\n\n", "<!-- library:end -->"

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
		if len(c.Products) == 0 || !slices.IsSorted(c.Products) {
			t.Errorf("%s: empty or not sorted: %v", c.Package, c.Products)
		}

		got[c.Package] = c.Products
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
