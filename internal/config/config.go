// Package config loads and validates a Boistefile.cue file, and reads the
// values of its sources. It does not start anything and does not run a command
// of the configuration by itself: the caller gives a Runner.
package config

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
)

// boiste holds the helper packages "la-boiste.dev/boiste" and its sub-packages
// ("agentic", "scm"), single-sourced here: every folder is one package.
//
//go:embed boiste
var boiste embed.FS

//go:embed schema.cue
var schema string

// Load reads the configuration file (a Boistefile has no .cue extension: "cue:" says it is CUE) and checks it against the schema.
func Load(path string) (cue.Value, error) {
	ctx := cuecontext.New()

	// The overlay of the embedded helpers needs absolute paths.
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}

	dir := filepath.Dir(path)
	cfg := &load.Config{Dir: dir, TagVars: hostVars(runtime.GOARCH)}

	src, _ := os.ReadFile(path)
	if needsEmbedded(dir, string(src)) {
		// A virtual module in the folder holds the embedded helpers, so
		// `import "la-boiste.dev/boiste"` works whatever cue.mod is above.
		cfg.ModuleRoot = dir
		cfg.Overlay = libraryOverlay(dir)
	}

	args := []string{filepath.Base(path)}
	if filepath.Ext(path) != ".cue" {
		args = []string{"cue:", args[0]} // the qualifier is its own argument
	}

	inst := load.Instances(args, cfg)[0]
	if inst.Err != nil {
		return cue.Value{}, inst.Err
	}

	v := ctx.CompileString(schema, cue.Filename("schema.cue")).Unify(ctx.BuildInstance(inst))
	// Hidden(true): the rules across fields are hidden fields.
	return v, v.Validate(cue.Concrete(true), cue.Hidden(true))
}

// needsEmbedded reports whether the file imports the helpers and the nearest
// cue.mod (in dir or above) does not give them: it is not the la-boiste.dev
// module, or it is but has no boiste folder next to it (examples/ has both; a
// copy of examples/cue.mod alone does not).
// ponytail: a file with its own module AND the helpers import loses its other
// imports; give the module the helpers by hand if you need both.
func needsEmbedded(dir, src string) bool {
	if !strings.Contains(src, `"la-boiste.dev/boiste`) { // also "la-boiste.dev/boiste/agentic" ...
		return !hasModule(dir)
	}

	for {
		if b, err := os.ReadFile(filepath.Join(dir, "cue.mod", "module.cue")); err == nil {
			_, err := os.Stat(filepath.Join(dir, "boiste"))

			return !strings.Contains(string(b), `"la-boiste.dev@`) || err != nil
		}

		up := filepath.Dir(dir)
		if up == dir {
			return true
		}

		dir = up
	}
}

// hasModule reports whether a cue.mod folder exists in dir or above it.
func hasModule(dir string) bool {
	for {
		if _, err := os.Stat(filepath.Join(dir, "cue.mod")); err == nil {
			return true
		}

		up := filepath.Dir(dir)
		if up == dir {
			return false
		}

		dir = up
	}
}

// libraryOverlay is the virtual module "la-boiste.dev" in dir, with the
// embedded helpers: every folder of boiste/ is a package,
// la-boiste.dev/boiste/<folder>.
func libraryOverlay(dir string) map[string]load.Source {
	ov := map[string]load.Source{
		filepath.Join(dir, "cue.mod", "module.cue"): load.FromString("module: \"la-boiste.dev@v0\"\nlanguage: version: \"v0.18.0\"\n"),
	}

	_ = fs.WalkDir(boiste, "boiste", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".cue" {
			return err
		}

		b, _ := boiste.ReadFile(p)
		ov[filepath.Join(dir, filepath.FromSlash(p))] = load.FromBytes(b)

		return nil
	})

	return ov
}

// hostVars are the values of the Host that the library reads (@tag(name,
// var=name) in the CUE files): the architecture of the guest, which is the one
// of the Host. A variable that no file reads is not an error.
func hostVars(arch string) map[string]load.TagVar {
	return map[string]load.TagVar{
		"arch": {Func: func() (ast.Expr, error) { return ast.NewString(arch), nil }},
	}
}
