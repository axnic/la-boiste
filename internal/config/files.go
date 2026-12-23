package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Render returns the content of the file, with each "{{name}}" replaced by the
// value "name", read on the Host. A value is trimmed, and refused when it holds
// a control character, a double quote or a backslash: it could add a line or
// leave the quoted string that it stands in.
func (f GuestFile) Render(run Runner) (string, error) {
	var pairs []string

	for _, n := range slices.Sorted(maps.Keys(f.Values)) {
		v, err := f.Values[n].Read(run)
		if err != nil {
			return "", fmt.Errorf("value %s: %w", n, err)
		}

		v = strings.TrimSpace(v)
		if strings.ContainsFunc(v, func(r rune) bool { return r < 0x20 || r == 0x7f || r == '"' || r == '\\' }) {
			return "", fmt.Errorf("value %s: no control character, double quote or backslash allowed", n)
		}

		pairs = append(pairs, "{{"+n+"}}", v)
	}

	return strings.NewReplacer(pairs...).Replace(f.Content), nil
}
