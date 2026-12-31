package config

import (
	"path/filepath"
	"slices"
	"strings"

	"cuelang.org/go/cue"
)

// SharedFile is a CUE file that the Boistefile imports, and the fields that it
// gives a value to. The files of the library are not in it.
type SharedFile struct {
	File   string // relative to the folder of the Boistefile, when it is near
	Fields []string
}

// SharedFiles tells which values of a configuration come from another file than
// path, so that the user knows where to read before they validate.
func SharedFiles(v cue.Value, path string) []SharedFile {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}

	fields := map[string][]string{}

	v.Walk(func(x cue.Value) bool {
		if x.IncompleteKind() == cue.StructKind {
			return true
		}

		_, parts := x.Expr() // one part for each file that gives the value
		seen := map[string]bool{}

		for _, part := range append(parts, x, cue.Dereference(x)) {
			file := part.Pos().Filename()
			if seen[file] || !filepath.IsAbs(file) || file == path || strings.Contains(filepath.ToSlash(file), "/la-boiste.dev/boiste/") ||
				strings.HasPrefix(file, filepath.Join(filepath.Dir(path), "boiste")+string(filepath.Separator)) {
				continue
			}

			seen[file] = true
			fields[file] = append(fields[file], x.Path().String())
		}

		return true
	}, nil)

	out := make([]SharedFile, 0, len(fields))

	for file, list := range fields {
		if rel, err := filepath.Rel(filepath.Dir(path), file); err == nil && len(rel) < len(file) {
			file = rel
		}

		slices.Sort(list)
		out = append(out, SharedFile{File: file, Fields: slices.Compact(list)})
	}

	slices.SortFunc(out, func(a, b SharedFile) int { return strings.Compare(a.File, b.File) })

	return out
}
