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
	Title    string    // "languages"
	Package  string    // "lang": the folder of boiste/mise
	Products []Product // sorted by name
}

// A Product is what a user of the library must know to write its "#use".
type Product struct {
	Name string // for example "node.pnpm"
	// Aliases are the other names that users give to the product ("#aliases").
	Aliases []string
	// Volumes are the parameters that take a volume.
	Volumes []VolumeParam
	// Missing are the other parameters that have no default.
	Missing []string
	// NoHost: the product opens no host of its own.
	NoHost bool
}

// A VolumeParam is a parameter of a product that takes a volume.
type VolumeParam struct {
	Name  string // the definition without "#": "state"
	Kind  string // "dir" or "disk"
	Mount string // where "#use" mounts it, "" when it does not
}

// Names are the names of the products.
func (c Category) Names() []string {
	names := make([]string, len(c.Products))
	for i, p := range c.Products {
		names[i] = p.Name
	}

	return names
}

// Library are the products of the embedded helpers. A product is a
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
		slices.SortFunc(all[i].Products, func(a, b Product) int { return strings.Compare(a.Name, b.Name) })
	}

	return all, nil
})

func products(v cue.Value, prefix string) []Product {
	fields, err := v.Fields()
	if err != nil {
		return nil // not a struct
	}

	var all []Product

	for fields.Next() {
		name := prefix + fields.Selector().Unquoted()
		if fields.Value().LookupPath(cue.MakePath(cue.Def("#use"))).Exists() {
			all = append(all, product(fields.Value(), name))
		}

		all = append(all, products(fields.Value(), name+".")...)
	}

	return all
}

// product reads the parameters of a product: a definition with no default. "_"
// or a struct with a "kind" takes a volume, as each file of the library writes
// it; an incomplete scalar is a parameter that the user must give.
func product(v cue.Value, name string) Product {
	p := Product{Name: name}

	if out := v.LookupPath(cue.ParsePath("outbounds")); out.Exists() {
		hosts, err := out.Fields()
		p.NoHost = err == nil && !hosts.Next()
	}

	if a := v.LookupPath(cue.MakePath(cue.Def("#aliases"))); a.Exists() {
		_ = a.Decode(&p.Aliases) // TestAliases checks the value
	}

	fields, err := v.Fields(cue.Definitions(true))
	if err != nil {
		return p
	}

	for fields.Next() {
		sel, def := fields.Selector(), fields.Value()
		if !sel.IsDefinition() || sel.String() == "#use" {
			continue
		}

		if _, ok := def.Default(); ok {
			continue
		}

		// "#tools" of a preset can hold a tool named "kind": only the kinds of
		// a volume count.
		kind := def.LookupPath(cue.ParsePath("kind"))
		k, _ := kind.String()
		isVolume := def.IncompleteKind() == cue.TopKind || k == "dir" || k == "disk"

		switch {
		case isVolume:
			p.Volumes = append(p.Volumes, volumeParam(v, sel, kind))
		case def.IncompleteKind()&(cue.StructKind|cue.ListKind) == 0 && !def.IsConcrete():
			p.Missing = append(p.Missing, sel.String())
		}
	}

	return p
}

// volumeParam fills the parameter with a marked volume, and finds its mount in
// "#use".
func volumeParam(v cue.Value, sel cue.Selector, kind cue.Value) VolumeParam {
	param := VolumeParam{Name: strings.TrimPrefix(sel.String(), "#"), Kind: "dir"}
	if k, err := kind.String(); err == nil {
		param.Kind = k
	}

	filled := v.FillPath(cue.MakePath(sel), map[string]string{"kind": param.Kind, "name": param.Name})

	mounts, err := filled.LookupPath(cue.MakePath(cue.Def("#use"), cue.Str("mounts"))).Fields()
	if err != nil {
		return param
	}

	for mounts.Next() {
		if n, err := mounts.Value().LookupPath(cue.ParsePath("name")).String(); err == nil && n == param.Name {
			param.Mount = mounts.Selector().Unquoted()
		}
	}

	return param
}

// LibraryList is the list of the library for an AI agent, in Markdown: one line
// for each category. With packages ("lang", "agentic"...), only these categories,
// in this order.
func LibraryList(packages ...string) (string, error) {
	all, err := Library()
	if err != nil {
		return "", err
	}

	var b strings.Builder

	for _, c := range all {
		if len(packages) == 0 || slices.Contains(packages, c.Package) {
			fmt.Fprintf(&b, "- %s (`%s.`): %s\n", c.Title, c.Package, strings.Join(c.Names(), ", "))
		}
	}

	return b.String(), nil
}
