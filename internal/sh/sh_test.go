package sh

import "testing"

func TestQuote(t *testing.T) {
	t.Parallel()

	if got := Quote("a'b"); got != `'a'\''b'` {
		t.Fatal(got)
	}
}
