package sandbox

import "testing"

func TestShq(t *testing.T) {
	t.Parallel()

	if Shq("a'b") != `'a'\''b'` {
		t.Fatal(Shq("a'b"))
	}
}
