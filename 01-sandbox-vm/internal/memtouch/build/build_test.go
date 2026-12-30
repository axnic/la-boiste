package build

import (
	"errors"
	"strings"
	"testing"
)

func TestBuildCommand(t *testing.T) {
	var got string
	run := func(_, _ string, args ...string) (string, error) { got = args[len(args)-1]; return "", nil }
	out, err := Build(run, "/tmp/it's", "arm64")
	if err != nil || out != "/tmp/it's/memtouch" {
		t.Fatalf("got %q, %v", out, err)
	}
	for _, want := range []string{"CGO_ENABLED=0", "GOOS=linux", "GOARCH=arm64", `'/tmp/it'\''s/memtouch'`, "internal/memtouch"} {
		if !strings.Contains(got, want) {
			t.Errorf("command %q lacks %q", got, want)
		}
	}
}

func TestBuildErrors(t *testing.T) {
	if _, err := Build(nil, "relative", "arm64"); err == nil {
		t.Fatal("want an error for a relative dir")
	}
	boom := errors.New("boom")
	run := func(_, _ string, _ ...string) (string, error) { return "", boom }
	if _, err := Build(run, "/tmp/x", "arm64"); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
}
