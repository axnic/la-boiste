package i18n

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// env returns a getenv over the given variables.
func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

// TestLangResolution: BOISTE_LANG, then LC_ALL, then LANG, the first one set decides. fr is French; anything else,
// unset included, is English.
func TestLangResolution(t *testing.T) {
	const state = "State OK."

	cases := []struct {
		name string
		vars map[string]string
		want string
	}{
		{"unset", nil, "State OK."},
		{"C", map[string]string{"LANG": "C"}, "State OK."},
		{"POSIX", map[string]string{"LC_ALL": "POSIX"}, "State OK."},
		{"german", map[string]string{"LANG": "de_DE.UTF-8"}, "State OK."},
		{"BOISTE_LANG=en", map[string]string{"BOISTE_LANG": "en"}, "State OK."},
		{"BOISTE_LANG=fr", map[string]string{"BOISTE_LANG": "fr"}, "État OK."},
		{"fr_FR.UTF-8", map[string]string{"LANG": "fr_FR.UTF-8"}, "État OK."},
		{"LC_ALL wins over LANG", map[string]string{"LC_ALL": "en_GB", "LANG": "fr_FR"}, "State OK."},
		{"BOISTE_LANG wins over LANG", map[string]string{"BOISTE_LANG": "fr", "LANG": "en_US"}, "État OK."},
		{"unsupported BOISTE_LANG is English", map[string]string{"BOISTE_LANG": "de", "LANG": "fr_FR"}, "State OK."},
	}

	for _, c := range cases {
		Init(env(c.vars))
		if got := Sprintf(state); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// TestDefaultIsEnglish: without a language in the environment, the messages are English, and so is a message with no
// French text, which falls back to its English key.
func TestDefaultIsEnglish(t *testing.T) {
	Init(env(nil))
	t.Cleanup(func() { Init(env(nil)) })

	if got := Sprintf("State OK."); got != "State OK." {
		t.Errorf("Sprintf = %q, want English", got)
	}
}

// TestCatalogComplete: every message of the catalog has a non-empty French translation.
func TestCatalogComplete(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("locales", "fr", "messages.gotext.json"))
	if err != nil {
		t.Fatal(err)
	}

	var doc struct {
		Messages []struct {
			ID          string          `json:"id"`
			Translation json.RawMessage `json:"translation"`
		} `json:"messages"`
	}

	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}

	if len(doc.Messages) == 0 {
		t.Fatal("the French catalog is empty")
	}

	for _, m := range doc.Messages {
		var s string
		if err := json.Unmarshal(m.Translation, &s); err != nil || strings.TrimSpace(s) == "" {
			t.Errorf("no French translation for %q", m.ID)
		}
	}
}

// allowed are the literals of the Go code that stay French on purpose: names the checks show, identifiers of the
// protocol. They are not messages.
var allowed = map[string]bool{
	"relais":     true, // check name: the relay
	"inactivité": true, // check name: the idle stop
}

// Accented letters are French. The ASCII-only words are the common short ones: they are padded, so that they match whole
// words only.
var frenchWord = []string{" le ", " la ", " les ", " des ", " pas ", " sans ", " aucun", " est ", " sont ", " dans ", " pour ", " ne "}

// TestNoFrenchLiterals: the Go code of the binaries has no French literal outside the catalog and its translations. A
// French string literal is a message the printer did not get. The tests and the catalog are not checked.
func TestNoFrenchLiterals(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()

	var bad []string

	for _, dir := range []string{"cmd", "internal", "pkg", "tests"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if d.IsDir() {
				if filepath.Base(path) == "i18n" && filepath.Base(filepath.Dir(path)) == "internal" {
					return filepath.SkipDir
				}

				return nil
			}

			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}

			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}

			ast.Inspect(f, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}

				s, err := strconv.Unquote(lit.Value)
				if err != nil || allowed[s] {
					return true
				}

				if isFrench(s) {
					bad = append(bad, fset.Position(lit.Pos()).String()+": "+strconv.Quote(s))
				}

				return true
			})

			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	for _, b := range bad {
		t.Errorf("French literal outside the catalog: %s", b)
	}
}

// isFrench reports whether s is a French message: an accent, or a French word (padded, so that it matches as a word).
func isFrench(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Latin, r) && r > unicode.MaxASCII {
			return true
		}
	}

	padded := " " + strings.ToLower(s) + " "
	for _, w := range frenchWord {
		if strings.Contains(padded, w) {
			return true
		}
	}

	return false
}
