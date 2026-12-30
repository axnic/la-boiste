package grammar

import "testing"

func TestCount(t *testing.T) {
	for want, got := range map[string]string{
		"0 images":          Count(0, "image"),
		"1 image":           Count(1, "image"),
		"2 images":          Count(2, "image"),
		"2 stdio processes": Count(2, "stdio process"),
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
