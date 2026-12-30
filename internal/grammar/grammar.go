// Package grammar holds the few words that the messages of several packages share.
package grammar

import (
	"strconv"
	"strings"
)

// Word is noun, in the plural unless n is 1. noun must be a regular one.
func Word(n int, noun string) string {
	switch {
	case n == 1:
		return noun
	case strings.HasSuffix(noun, "s"):
		return noun + "es"
	}

	return noun + "s"
}

// Count is n with its noun: "1 image", "2 images".
func Count(n int, noun string) string { return strconv.Itoa(n) + " " + Word(n, noun) }
