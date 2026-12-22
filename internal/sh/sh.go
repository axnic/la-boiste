// Package sh builds text for the POSIX shell. It quotes values; it does not run
// commands.
package sh

import "strings"

// Quote returns s as one single-quoted word for sh. The shell expands nothing
// in it.
func Quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
