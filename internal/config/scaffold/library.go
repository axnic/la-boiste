package scaffold

import (
	"fmt"
	"slices"
	"strings"

	"la-boiste/internal/config"
)

// The first answers of init and onboarding.
const (
	DefaultAgent = "claude"
	DefaultForge = "github"
)

// Repository is the home of la-boiste on GitHub.
const Repository = "axnic/la-boiste"

const libraryURL = "https://github.com/" + Repository + "/blob/main/docs/boiste-library.md"

// otherNames are usual names of products of the library, by package.
var otherNames = map[string]map[string]string{
	"lang": {"javascript": "node", "nodejs": "node", "golang": "go"},
	"agentic": {
		"claude-code": "claude", "codex-cli": "codex", "gemini-cli": "gemini",
		"github-copilot": "copilot", "copilot-cli": "copilot", "qwen-code": "qwen",
	},
}

// Category is the products of a package of the library.
func Category(pkg string) (config.Category, error) {
	all, err := config.Library()
	if err != nil {
		return config.Category{}, err
	}

	i := slices.IndexFunc(all, func(c config.Category) bool { return c.Package == pkg })
	if i < 0 {
		return config.Category{}, fmt.Errorf("the library has no package %s", pkg)
	}

	return all[i], nil
}

// FindProduct is the product of the package that v names, never by a part of a
// word: its name, a usual name (otherNames), the last part of a variant ("deno"
// for "node.deno"), or its name with hyphens that the library does not have
// ("mistral-vibe"). found is false for a name that the library does not have.
func FindProduct(pkg, v string) (p Product, found bool, err error) {
	c, err := Category(pkg)
	if err != nil {
		return p, false, err
	}

	if name, ok := otherNames[pkg][v]; ok {
		v = name
	}

	i := slices.IndexFunc(c.Products, func(p config.Product) bool { return p.Name == v })

	if i < 0 {
		var like, group []string

		for j, p := range c.Products {
			if strings.HasSuffix(p.Name, "."+v) || p.Name == strings.ReplaceAll(v, "-", "") {
				like, i = append(like, p.Name), j
			}

			if strings.HasPrefix(p.Name, v+".") {
				group = append(group, p.Name)
			}
		}

		switch {
		case len(like) > 1:
			return p, false, fmt.Errorf("for %s, use %s", v, strings.Join(like, " or "))
		case i < 0 && len(group) > 0:
			return p, false, fmt.Errorf("for %s, use %s", v, strings.Join(group, " or "))
		case i < 0:
			return p, false, nil
		}
	}

	found = true
	lib := c.Products[i]

	if len(lib.Missing) > 0 {
		return p, false, fmt.Errorf("%s.%s needs %s, which has no default: write its #use in the file (%s)", pkg, lib.Name, strings.Join(lib.Missing, ", "), libraryURL)
	}

	p = Product{Package: pkg, Name: lib.Name, NoHost: lib.NoHost}
	for _, v := range lib.Volumes {
		p.Volumes = append(p.Volumes, Volume{Param: v.Name, Kind: v.Kind, Mount: v.Mount})
	}

	return p, found, nil
}

// AddProduct appends p to the list, one time.
func AddProduct(list []Product, p Product) []Product {
	if slices.ContainsFunc(list, func(q Product) bool { return q.Package == p.Package && q.Name == p.Name }) {
		return list
	}

	return append(list, p)
}

// ProductNames are the names of the products of the list.
func ProductNames(list []Product) []string {
	names := make([]string, len(list))
	for i, p := range list {
		names[i] = p.Name
	}

	return names
}

// ForgeNames are the forges of the library, then NoForge.
func ForgeNames() ([]string, error) {
	c, err := Category("scm")

	return append(c.Names(), NoForge), err
}
