package main

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
)

func vtx(digest, name string, cached bool) []byte {
	var v []byte
	v = protowire.AppendTag(v, 1, protowire.BytesType)
	v = protowire.AppendString(v, digest)
	v = protowire.AppendTag(v, 3, protowire.BytesType)
	v = protowire.AppendString(v, name)
	v = protowire.AppendTag(v, 4, protowire.VarintType)
	if cached {
		v = protowire.AppendVarint(v, 1)
	} else {
		v = protowire.AppendVarint(v, 0)
	}
	var s []byte
	s = protowire.AppendTag(s, 1, protowire.BytesType)
	return protowire.AppendBytes(s, v)
}

func TestReadBuild(t *testing.T) {
	var raw []byte
	raw = append(raw, vtx("sha256:a", "[internal] load build definition", true)...)
	raw = append(raw, vtx("sha256:b", "[1/2] FROM alpine", true)...)
	raw = append(raw, vtx("sha256:c", "[2/2] COPY hello.txt /", false)...)
	trace, _ := json.Marshal(map[string]any{"id": "moby.buildkit.trace", "aux": base64.StdEncoding.EncodeToString(raw)})
	img, _ := json.Marshal(map[string]any{"id": "moby.image.id", "aux": map[string]string{"ID": "sha256:img"}})
	o, err := readBuild(strings.NewReader(string(trace) + string(img)))
	if err != nil {
		t.Fatal(err)
	}
	if o.cached != 1 || !o.sawTrace || o.imageID != "sha256:img" {
		t.Fatalf("got %+v", o)
	}
}

func TestReadBuildError(t *testing.T) {
	if _, err := readBuild(strings.NewReader(`{"error":"boom"}`)); err == nil {
		t.Fatal("want error")
	}
}
