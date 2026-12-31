// Package config loads and validates a Boistefile.cue file, and reads the
// values of its sources. It does not start anything and does not run a command
// of the configuration by itself: the caller gives a Runner.
package config

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
	"cuelang.org/go/cue/parser"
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
	cfg := &load.Config{Dir: dir}

	cfg.ModuleRoot, cfg.Overlay = modules(path)

	args := []string{filepath.Base(path)}
	if filepath.Ext(path) != ".cue" {
		args = []string{"cue:", args[0]} // the qualifier is its own argument
	}

	inst := load.Instances(args, cfg)[0]
	if inst.Err != nil {
		return cue.Value{}, inst.Err
	}

	file := ctx.BuildInstance(inst)
	if err := checkVersion(file); err != nil {
		return cue.Value{}, err
	}

	v := ctx.CompileString(schema, cue.Filename("schema.cue")).Unify(file)
	// Hidden(true): the rules across fields are hidden fields.
	return v, v.Validate(cue.Concrete(true), cue.Hidden(true))
}

// SchemaVersion is the version of the format of a Boistefile that this CLI
// reads: the schema and the library. Add 1 for a change that refuses a file
// that was valid, or that gives it another meaning (docs/compatibility.md).
const SchemaVersion = 1

// VersionError tells that the file is for another version of the format.
type VersionError struct{ File int64 }

func (e *VersionError) Error() string {
	if e.File > SchemaVersion {
		return fmt.Sprintf("the file has schema: %d, and this la-boiste reads schema: %d: update la-boiste", e.File, SchemaVersion)
	}

	return fmt.Sprintf("the file has schema: %d, and this la-boiste reads schema: %d: change the file as the release notes say, then write schema: %d",
		e.File, SchemaVersion, SchemaVersion)
}

// checkVersion comes before the schema: a file for another version has fields
// that this one does not know, and these errors do not tell the cause. A value
// that is not a number stays for the schema.
func checkVersion(file cue.Value) error {
	n, err := file.LookupPath(cue.ParsePath("schema")).Int64()
	if err != nil || n == SchemaVersion {
		return nil //nolint:nilerr // no version: the one of the CLI
	}

	return &VersionError{File: n}
}

// modules gives the root of the CUE module of the file, and the files that the
// CLI adds so that "la-boiste.dev/boiste" can be imported.
//
//   - The file imports a package of a module of the user (a cue.mod in its
//     folder or above): the library comes next to it, in cue.mod/pkg, where CUE
//     looks for a package of another module. The packages of the user can import
//     it too. A copy that the user has there is used as it is.
//   - The module is the one of the library, with its files (examples/): nothing to add.
//   - Another file: a module in its folder, whatever cue.mod is above.
func modules(path string) (root string, overlay map[string]load.Source) {
	dir := filepath.Dir(path)

	root, module := findModule(dir)

	switch {
	case strings.Contains(module, `"la-boiste.dev@`):
		if exists(filepath.Join(root, "boiste")) {
			return root, nil
		}
	case root != "" && importsOwnPackage(path):
		pkg := filepath.Join(root, "cue.mod", "pkg", "la-boiste.dev")
		if exists(filepath.Join(pkg, "boiste")) {
			return root, nil
		}

		return root, library(pkg)
	}

	return dir, libraryOverlay(dir)
}

// findModule gives the nearest folder with a cue.mod/module.cue, from dir up,
// and the text of that file. "" when there is none.
func findModule(dir string) (root, module string) {
	for {
		if b, err := os.ReadFile(filepath.Join(dir, "cue.mod", "module.cue")); err == nil {
			return dir, string(b)
		}

		up := filepath.Dir(dir)
		if up == dir {
			return "", ""
		}

		dir = up
	}
}

// importsOwnPackage tells whether the file imports a package that is not in the
// library and not in CUE itself (the packages of CUE have no dot in their first
// element). A file that does not parse imports none: Load reports the error.
func importsOwnPackage(path string) bool {
	f, err := parser.ParseFile(path, nil, parser.ImportsOnly)
	if err != nil {
		return false
	}

	for spec := range f.ImportSpecs() {
		name, _ := strconv.Unquote(spec.Path.Value)

		first, _, _ := strings.Cut(name, "/")
		if strings.Contains(first, ".") && first != "la-boiste.dev" {
			return true
		}
	}

	return false
}

func exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

// libraryOverlay is a virtual module "la-boiste.dev" in dir, with the library.
func libraryOverlay(dir string) map[string]load.Source {
	ov := library(dir)
	ov[filepath.Join(dir, "cue.mod", "module.cue")] = load.FromString("module: \"la-boiste.dev@v0\"\nlanguage: version: \"v0.18.0\"\n")

	return ov
}

// library is the embedded helpers in dir: every folder of boiste/ is a package,
// la-boiste.dev/boiste/<folder>.
func library(dir string) map[string]load.Source {
	ov := map[string]load.Source{}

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
