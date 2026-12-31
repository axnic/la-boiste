package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// shareTree writes the files of a CUE module of the user, by path.
func shareTree(t *testing.T, files map[string]string) string {
	t.Helper()

	root := t.TempDir()
	for name, text := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

const corpModule = "module: \"corp.example@v0\"\nlanguage: version: \"v0.18.0\"\n"

// A Boistefile imports a package of its own module, together with the library;
// the package can import the library too. The module can be in a folder above.
func TestSharedFiles(t *testing.T) {
	root := shareTree(t, map[string]string{
		"cue.mod/module.cue": corpModule,
		"shared/net.cue": `package shared

net: allowOutbound: "git.corp.example:443": true
`,
		"shared/box.cue": `package shared

import "la-boiste.dev/boiste/mise"

box: mise.#Sandbox & net & {#mise: shell: "bash"}
`,
		"projects/api/Boistefile.cue": `package lb

import (
	"corp.example/shared"
	"la-boiste.dev/boiste/mise/lang"
)

name:    "api"
sandbox: shared.box & lang.go.#use
`,
	})
	file := filepath.Join(root, "projects/api/Boistefile.cue")

	v, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := Decode(v, filepath.Dir(file))
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Contains(s.Allow(), "git.corp.example:443") || !slices.Contains(s.Allow(), "proxy.golang.org:443") || !strings.Contains(s.Sandbox.Image.Dockerfile.Inline, "bash") {
		t.Errorf("rules %v", s.Allow())
	}
}

// The plan names the file of each value that the Boistefile does not write, also
// for a value that both write and for a reference. The library is not listed.
func TestSharedFilesFields(t *testing.T) {
	root := shareTree(t, map[string]string{
		"cue.mod/module.cue": corpModule,
		"shared/net.cue": `package shared

net: {
	allowOutbound: "git.corp.example:443": true
	env: BOTH: "x"
}
zone: "Europe/Paris"
`,
		"api/Boistefile.cue": `package lb

import (
	"corp.example/shared"
	"la-boiste.dev/boiste/mise"
)

name: "api"
sandbox: mise.#Sandbox & shared.net & {
	env: {OWN: "y", BOTH: "x", TZ: shared.zone}
}
`,
	})
	file := filepath.Join(root, "api/Boistefile.cue")

	v, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}

	want := []SharedFile{{File: "../shared/net.cue", Fields: []string{`sandbox.allowOutbound."git.corp.example:443"`, "sandbox.env.BOTH", "sandbox.env.TZ"}}}
	if got := SharedFiles(v, file); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

// The examples and a file with the library alone share nothing.
func TestSharedFilesNone(t *testing.T) {
	for _, file := range []string{"../../examples/quickstart/Boistefile.cue", "../../examples/full-reference/Boistefile.cue"} {
		v, err := Load(file)
		if err != nil {
			t.Fatal(err)
		}

		if got := SharedFiles(v, file); len(got) != 0 {
			t.Errorf("%s: %v", file, got)
		}
	}
}
