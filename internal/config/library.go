package config

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
)

// A Category is the products of one package of the library.
type Category struct {
	Title    string   // "languages"
	Package  string   // "lang": the folder of boiste/mise
	Products []string // sorted, for example "node", "node.pnpm"
}

// Library are the names of the products of the embedded helpers. A product is a
// field with "#use", at any depth: a new one in the library is in the list with
// no other change.
var Library = sync.OnceValues(func() ([]Category, error) {
	dir, err := os.MkdirTemp("", "la-boiste-library-")
	if err != nil {
		return nil, fmt.Errorf("make a temporary folder: %w", err)
	}

	defer func() { _ = os.RemoveAll(dir) }() // best effort: it stays empty

	cfg := &load.Config{Dir: dir, ModuleRoot: dir, Overlay: libraryOverlay(dir)}
	ctx := cuecontext.New()
	all := []Category{
		{Title: "languages", Package: "lang"},
		{Title: "agents", Package: "agentic"},
		{Title: "forges", Package: "scm"},
		{Title: "presets", Package: "preset"},
		{Title: "ADEs", Package: "ade"},
		{Title: "IDEs", Package: "ide"},
	}

	for i, c := range all {
		inst := load.Instances([]string{"la-boiste.dev/boiste/mise/" + c.Package}, cfg)[0]
		if inst.Err != nil {
			return nil, fmt.Errorf("load the library package %s: %w", c.Package, inst.Err)
		}

		// No check of the value: a product with no parameter is not complete,
		// and CUE reports it here. TestLibrary checks the names.
		all[i].Products = products(ctx.BuildInstance(inst), "")
		slices.Sort(all[i].Products)
	}

	return all, nil
})

func products(v cue.Value, prefix string) []string {
	fields, err := v.Fields()
	if err != nil {
		return nil // not a struct
	}

	var names []string

	for fields.Next() {
		name := prefix + fields.Selector().Unquoted()
		if fields.Value().LookupPath(cue.MakePath(cue.Def("#use"))).Exists() {
			names = append(names, name)
		}

		names = append(names, products(fields.Value(), name+".")...)
	}

	return names
}

// LibraryList is the list of the library for an AI agent, in Markdown: one line
// for each category.
func LibraryList() (string, error) {
	all, err := Library()
	if err != nil {
		return "", err
	}

	var b strings.Builder
	for _, c := range all {
		fmt.Fprintf(&b, "- %s (`%s.`): %s\n", c.Title, c.Package, strings.Join(c.Products, ", "))
	}

	return b.String(), nil
}
