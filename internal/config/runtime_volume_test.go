package config

import (
	"strings"
	"testing"
)

// With "#runtime", every language mounts the one volume and moves its package
// stores into it. Without it, a product adds no mount and no variable.
func TestLangRuntimeVolume(t *testing.T) {
	t.Parallel()

	products := []string{
		"node", "node.pnpm", "node.yarn", "node.bun", "node.deno", "node.aube",
		"python", "python.uv", "python.poetry",
		"go", "rust", "java.maven", "java.gradle",
		"dotnet", "php", "ruby", "scala", "clojure", "clojure.lein", "groovy", "perl",
		"dart", "elixir", "erlang", "haskell", "julia", "ocaml", "r", "lua", "crystal",
	}

	src := func(param string) string {
		var b strings.Builder

		b.WriteString(langHead + `
volumes: runtime: {kind: "disk", size: "20G"}
sandbox: {
	image: from: "i"
`)

		for _, p := range products {
			b.WriteString("\t(lang." + p + " & {" + param + "}).#use\n")
		}

		b.WriteString("}\n")

		return b.String()
	}

	s, _, _ := decodeSrc(t, src("#runtime: volumes.runtime"))

	const mount = "/home/agent/.runtime"

	if got := s.Sandbox.Mounts[mount].Name; got != "runtime" || len(s.Sandbox.Mounts) != 1 {
		t.Errorf("mounts = %+v", s.Sandbox.Mounts)
	}

	for _, name := range []string{
		"npm_config_cache", "pnpm_config_store_dir", "npm_config_store_dir", "YARN_GLOBAL_FOLDER",
		"BUN_INSTALL_CACHE_DIR", "DENO_DIR", "AUBE_STORE_DIR", "AUBE_CACHE_DIR", "PIP_CACHE_DIR", "UV_CACHE_DIR", "POETRY_CACHE_DIR",
		"GOPATH", "GOMODCACHE", "GOCACHE", "MAVEN_OPTS", "GRADLE_USER_HOME",
		"NUGET_PACKAGES", "COMPOSER_CACHE_DIR", "BUNDLE_PATH", "COURSIER_CACHE", "SBT_OPTS", "GITLIBS",
		"JAVA_OPTS", "PERL_CPANM_HOME", "PERL_CPANM_OPT", "PERL5LIB",
		"PUB_CACHE", "MIX_HOME", "HEX_HOME", "REBAR_CACHE_DIR", "CABAL_DIR", "STACK_ROOT",
		"JULIA_DEPOT_PATH", "OPAMROOT", "R_LIBS_USER", "SHARDS_CACHE_PATH", "CRYSTAL_CACHE_DIR",
	} {
		if got := s.Sandbox.Env[name].Literal; !strings.Contains(got, mount+"/") {
			t.Errorf("%s = %q, want a path under %s", name, got, mount)
		}
	}

	if _, ok := s.Sandbox.Env["CARGO_HOME"]; ok {
		t.Error("CARGO_HOME would hide the cargo of mise")
	}

	if got := s.Sandbox.Provision["cargo-cache"].Run; !strings.Contains(got, mount+"/cargo") {
		t.Errorf("cargo-cache = %q", got)
	}

	if got := s.Sandbox.Provision["m2-cache"].Run; !strings.Contains(got, mount+"/maven") {
		t.Errorf("m2-cache = %q", got)
	}

	for step, dir := range map[string]string{"r-library": "/r", "luarocks-cache": "/lua"} {
		if got := s.Sandbox.Provision[step].Run; !strings.Contains(got, mount+dir) {
			t.Errorf("%s = %q", step, got)
		}
	}

	s, _, _ = decodeSrc(t, src(""))
	if len(s.Sandbox.Mounts) != 0 || s.Sandbox.Env["GOPATH"].Literal != "" || s.Sandbox.Provision["cargo-cache"].Run != "" {
		t.Errorf("without #runtime: mounts %+v, env %+v, provision %+v", s.Sandbox.Mounts, s.Sandbox.Env, s.Sandbox.Provision)
	}
}
