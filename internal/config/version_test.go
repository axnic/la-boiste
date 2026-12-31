package config

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// A file for another version of the format says so, and not that its fields are
// unknown.
func TestSchemaVersion(t *testing.T) {
	const rest = "\nname: \"x\"\nsandbox: image: from: \"alpine:3\"\n"

	for _, head := range []string{"", fmt.Sprintf("schema: %d", SchemaVersion)} {
		if _, err := tryDecode(t, head+rest); err != nil {
			t.Errorf("%q: %v", head, err)
		}
	}

	for n, want := range map[int]string{SchemaVersion + 1: "update la-boiste", SchemaVersion - 1: "release notes"} {
		_, err := tryDecode(t, fmt.Sprintf("schema: %d\nnewField: true", n)+rest)
		if _, ok := errors.AsType[*VersionError](err); !ok || !strings.Contains(err.Error(), want) {
			t.Errorf("schema: %d: %v, want %q", n, err, want)
		}
	}

	if _, err := tryDecode(t, `schema: "1"`+rest); err == nil {
		t.Error("a text: error expected")
	}
}
