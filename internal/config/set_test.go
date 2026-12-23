package config

import (
	"encoding/json"
	"slices"
	"testing"
)

// A set reads as its keys, sorted. An empty set is not nil: "closed" is not
// "absent".
func TestSetJSON(t *testing.T) {
	t.Parallel()

	var s Set
	if err := json.Unmarshal([]byte(`{"b": true, "a": true}`), &s); err != nil || !slices.Equal(s, Set{"a", "b"}) {
		t.Errorf("got %v, %v; want [a b]", s, err)
	}

	var empty Set
	if err := json.Unmarshal([]byte(`{}`), &empty); err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("{} gave %#v, %v; want empty and not nil", empty, err)
	}

	var absent struct{ A Set }
	if err := json.Unmarshal([]byte(`{}`), &absent); err != nil || absent.A != nil {
		t.Errorf("absent gave %#v, %v; want nil", absent.A, err)
	}

	out, _ := json.Marshal(Set{"a"})
	if string(out) != `{"a":true}` {
		t.Errorf("marshal gave %s", out)
	}
}

// Two sets of rules merge with "&": every rule stays, and a set from a helper
// joins a set that is written in the file.
func TestAllowOutboundMerges(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, `package lb
name: "x"
sandbox: {
	image: from: "i"
	allowOutbound: {"a.example.com:443": true}
	allowOutbound: {"b.example.com:443": true}
}
allowOutbound: {"c.example.com": true}
`)

	if want := (Set{"a.example.com:443", "b.example.com:443"}); !slices.Equal(s.Sandbox.AllowOutbound, want) {
		t.Errorf("sandbox rules %v, want %v", s.Sandbox.AllowOutbound, want)
	}

	if want := (Set{"c.example.com"}); !slices.Equal(s.AllowOutbound, want) {
		t.Errorf("root rules %v, want %v", s.AllowOutbound, want)
	}
}

// An empty "build.allowOutbound" closes the build; no field leaves it open.
func TestBuildAllowOutboundEmptyIsClosed(t *testing.T) {
	t.Parallel()

	closed, _, _ := decodeSrc(t, "package lb\nname: \"x\"\nsandbox: image: {from: dockerfile: inline: \"FROM a\", build: allowOutbound: {}}\n")
	if b := closed.Sandbox.Image.Build; b == nil || b.AllowOutbound == nil || len(b.AllowOutbound) != 0 {
		t.Errorf("closed build = %#v", b)
	}

	open, _, _ := decodeSrc(t, "package lb\nname: \"x\"\nsandbox: image: {from: dockerfile: inline: \"FROM a\", build: resources: cpus: 2}\n")
	if b := open.Sandbox.Image.Build; b == nil || b.AllowOutbound != nil {
		t.Errorf("open build = %#v", b)
	}
}

// Every package of the library loads from the embedded files, with no cue.mod.
func TestLibraryPackagesLoad(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, `package lb

import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/agentic"
	"la-boiste.dev/boiste/scm"
)

name: "pkgs"
volumes: claude: kind: "dir"
sandbox: {
	(agentic.claude.#use & {#state: volumes.claude, #install: false}).out
	image: from: "alpine:3"
	knownHosts: scm.github.knownHosts
	allowOutbound: agentic.claude.outbounds & scm.github.outbounds & (boiste.#OnPort & {#port: 443, #hosts: ["example.org"]}).out
}
`)

	if !slices.Contains(s.Sandbox.AllowOutbound, "example.org:443") || !slices.Contains(s.Sandbox.AllowOutbound, "github.com:22") {
		t.Errorf("rules %v", s.Sandbox.AllowOutbound)
	}
}
