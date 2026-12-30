package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"la-boiste/experimentations/buildimage/internal/builder"
)

func TestParseAndCheck(t *testing.T) {
	ins, err := parse("# c\nFROM alpine:3.21\nENV A=1 B=\"x y\"\nCMD [\"cat\", \"/f\"]\nRUN apk add \\\n  curl\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(ins) != 4 || ins[1].kv[1] != [2]string{"B", "x y"} {
		t.Fatalf("unexpected parse: %+v", ins)
	}
	if got := ins[2].exec(); len(got) != 2 || got[0] != "cat" {
		t.Fatalf("exec form: %v", got)
	}
	var ue *builder.UnsupportedError
	if err := ins[3].check(); !errors.Is(err, builder.ErrUnsupported) || !errors.As(err, &ue) || ue.Instruction != "RUN" {
		t.Fatalf("RUN must be unsupported, got %v", err)
	}
	cp, _ := parse("FROM a\nCOPY --from=b /x /x\n")
	if err := cp[1].check(); !errors.Is(err, builder.ErrUnsupported) {
		t.Fatalf("COPY --from must be unsupported, got %v", err)
	}
}

// TestBuildNetwork pulls alpine: run with LB_NET=1 (writes the archive to $LB_OUT if set).
func TestBuildNetwork(t *testing.T) {
	if os.Getenv("LB_NET") == "" {
		t.Skip("set LB_NET=1 to pull from Docker Hub")
	}
	b := newBuilder().(*Builder)
	if err := b.Start(nil); err != nil {
		t.Fatal(err)
	}
	defer b.Stop(nil)
	res, err := b.Build(nil, builder.Request{ContextDir: "../internal/testdata/simple", Tag: "lb-b-t1:latest"})
	if err != nil {
		t.Fatal(err)
	}
	if out := os.Getenv("LB_OUT"); out != "" {
		data, _ := os.ReadFile(res.Tar)
		os.WriteFile(out, data, 0o644)
	}
	os.RemoveAll(filepath.Dir(res.Tar))
}
