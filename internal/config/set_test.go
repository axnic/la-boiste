package config

import (
	"encoding/json"
	"slices"
	"strings"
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

	// Decode gives the root rules to the machine: the root set is then empty.
	if want := (Set{"a.example.com:443", "b.example.com:443", "c.example.com"}); !slices.Equal(s.Sandbox.AllowOutbound, want) {
		t.Errorf("sandbox rules %v, want %v", s.Sandbox.AllowOutbound, want)
	}

	if len(s.AllowOutbound) != 0 {
		t.Errorf("root rules %v, want none after Decode", s.AllowOutbound)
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
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/scm"
)

name: "pkgs"
volumes: claude: kind: "dir"
sandbox: (agentic.claude & {#state: volumes.claude, #install: false}).#use & (scm.github & {#ssh: true}).#use & {
	image: from: "alpine:3"
	allowOutbound: (boiste.#OnPort & {#port: 443, #hosts: ["example.org"]}).out
}
`)

	if !slices.Contains(s.Sandbox.AllowOutbound, "example.org:443") || !slices.Contains(s.Sandbox.AllowOutbound, "github.com:22") {
		t.Errorf("rules %v", s.Sandbox.AllowOutbound)
	}
}

// For one rule, the level nearest to the machine decides: false at the sandbox
// or at a server closes what the root or "mcp" opens, true opens what an upper
// level closes, and another machine is not touched.
func TestOutboundNearestLevelDecides(t *testing.T) {
	t.Parallel()

	const srv = `{transport: "stdio", image: from: "i"`

	cases := map[string]struct{ src, sandbox, a, b string }{
		"root open, sandbox closed": {`allowOutbound: "h.example.com:443": true
sandbox: allowOutbound: "h.example.com:443": false`, "", "h.example.com:443", "h.example.com:443"},
		"root closed, sandbox open": {`allowOutbound: "h.example.com:443": false
sandbox: allowOutbound: "h.example.com:443": true`, "h.example.com:443", "", ""},
		"mcp open, server closed": {`toolset: mcp: allowOutbound: "h.example.com:443": true
toolset: mcp: servers: a: ` + srv + `, allowOutbound: "h.example.com:443": false}`, "", "", "h.example.com:443"},
		"root open, mcp closed": {`allowOutbound: "h.example.com:443": true
toolset: mcp: allowOutbound: "h.example.com:443": false`, "h.example.com:443", "", ""},
		"mcp closed, server open": {`toolset: mcp: allowOutbound: "h.example.com:443": false
toolset: mcp: servers: a: ` + srv + `, allowOutbound: "h.example.com:443": true}`, "", "h.example.com:443", ""},
		"root open, server closed": {`allowOutbound: "h.example.com:443": true
toolset: mcp: servers: a: ` + srv + `, allowOutbound: "h.example.com:443": false}`, "h.example.com:443", "", "h.example.com:443"},
		"another port is another rule": {`allowOutbound: "h.example.com:443": true
sandbox: allowOutbound: "h.example.com:80": false`, "h.example.com:443", "h.example.com:443", "h.example.com:443"},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, _, _ := decodeSrc(t, `package lb
name: "x"
sandbox: image: from: "i"
toolset: mcp: servers: {a: `+srv+`}, b: `+srv+`}}
`+c.src)

			got := func(set Set) string { return strings.Join(set, ",") }
			if g := got(s.Sandbox.AllowOutbound); g != c.sandbox {
				t.Errorf("sandbox %q, want %q", g, c.sandbox)
			}

			if g := got(s.Toolset.MCP.Servers["a"].AllowOutbound); g != c.a {
				t.Errorf("server a %q, want %q", g, c.a)
			}

			if g := got(s.Toolset.MCP.Servers["b"].AllowOutbound); g != c.b {
				t.Errorf("server b %q, want %q", g, c.b)
			}
		})
	}
}

// The sendTo rule follows the same decision: a closed host at the sandbox is
// closed for the secret even if the root opens it, and a root false that the
// sandbox opens again is open.
func TestSendToNearestLevel(t *testing.T) {
	t.Parallel()

	const sec = `secrets: T: {from: env: "T", sendTo: "h.example.com": true}`

	head := "package lb\nname: \"x\"\nsandbox: image: from: \"i\"\n"

	if _, err := loadSrc(t, head+`allowOutbound: "h.example.com:443": true
sandbox: {`+sec+`, allowOutbound: "h.example.com:443": false}`); err == nil || !strings.Contains(err.Error(), "sendTo") {
		t.Errorf("root open, sandbox closed: err = %v, want a sendTo error", err)
	}

	decodeSrc(t, head+`allowOutbound: "h.example.com:443": false
sandbox: {`+sec+`, allowOutbound: "h.example.com:443": true}`)
}
