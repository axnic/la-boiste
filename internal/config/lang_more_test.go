package config

import (
	"slices"
	"strings"
	"testing"
)

// The products of zig, node.deno, swift, nim, cpp, bash, typescript and racket:
// tools, packages, hosts and the runtime volume.
func TestLangMoreProducts(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		product, tool, run, build, env string
	}{
		{"zig", `"zig"`, "", "ziglang.org:443", "ZIG_GLOBAL_CACHE_DIR"},
		{"node.deno", `"deno"`, "jsr.io:443", "dl.deno.land:443", "DENO_DIR"},
		{"swift", `"swift"`, "", "download.swift.org:443", ""},
		{"nim", `"nim"`, "raw.githubusercontent.com:443", "nim-lang.org:443", "NIMBLE_DIR"},
		{"cpp", `"cmake"`, "", "mise-versions.jdx.dev:443", "VCPKG_DOWNLOADS"},
		{"cpp.conan", `"conan"`, "center2.conan.io:443", "pypi.org:443", "CONAN_HOME"},
		{"bash", `"shellcheck"`, "", "mise-versions.jdx.dev:443", ""},
		{"typescript", `"npm:typescript"`, "registry.npmjs.org:443", "nodejs.org:443", "npm_config_cache"},
		{"racket", `"racket"`, "pkgs.racket-lang.org:443", "mirror.racket-lang.org:443", "PLTADDONDIR"},
	} {
		s, _, _ := decodeSrc(t, `package lb

import (
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "langs"
volumes: runtime: {kind: "disk", size: "20G"}
sandbox: mise.#Sandbox &
	(lang.`+c.product+` & {#runtime: volumes.runtime}).#use
`)

		if !strings.Contains(s.Sandbox.Image.Dockerfile.Inline, c.tool+" = ") {
			t.Errorf("%s: no tool %s", c.product, c.tool)
		}

		if c.run != "" && !slices.Contains(s.Sandbox.AllowOutbound, c.run) {
			t.Errorf("%s: rule %s missing: %v", c.product, c.run, s.Sandbox.AllowOutbound)
		}

		if c.run == "" && len(s.Sandbox.AllowOutbound) != 0 {
			t.Errorf("%s: no host at run time, got %v", c.product, s.Sandbox.AllowOutbound)
		}

		if b := s.Sandbox.Image.Build; b == nil || !slices.Contains(b.AllowOutbound, c.build) {
			t.Errorf("%s: build rules %v: %s missing", c.product, b, c.build)
		}

		if c.env != "" && !strings.HasPrefix(s.Sandbox.Env[c.env].Literal, "/home/agent/.runtime/") {
			t.Errorf("%s: %s = %q", c.product, c.env, s.Sandbox.Env[c.env].Literal)
		}
	}
}
