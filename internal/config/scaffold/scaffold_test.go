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
					check(t, scaffold.Options{Name: "x", Agent: agent, Forge: forge, GitName: gitName, GitEmail: "z@example.com"})
				})
			}
		}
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
}

// A product added to the library must be offered by init, or refused here.
func TestCoversTheLibrary(t *testing.T) {
	for _, c := range []struct {
		folder        string
		offered, skip []string
	}{
		{"agentic", scaffold.Agents, []string{"harness", "goose", "auggie"}},
		{"scm", scaffold.Forges, nil},
	} {
		files, err := filepath.Glob("../boiste/mise/" + c.folder + "/*.cue")
		if err != nil || len(files) == 0 {
			t.Fatalf("no file in %s: %v", c.folder, err)
		}

		for _, f := range files {
			product := strings.TrimSuffix(filepath.Base(f), ".cue")
			if !slices.Contains(c.offered, product) && !slices.Contains(c.skip, product) {
				t.Errorf("%s/%s is in the library, but init does not offer it", c.folder, product)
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
