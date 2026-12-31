package config

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

const presetHead = `package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/preset"
)

name: "presets"
`

// A preset brings the tools and the build hosts of the presets that it requires,
// and two users of one preset merge.
func TestPresetRequires(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, presetHead+`
sandbox: mise.#Sandbox &
	preset.devops.argocd.#use &
	(preset.devops.kubernetes & {#tools: kubectl: "1.33"}).#use &
	(preset.devops.argocd & {#free: true}).#use
`)

	df := s.Sandbox.Image.Dockerfile.Inline
	for _, want := range []string{`"argocd" = "latest"`, `"kubectl" = "1.33"`, `"kustomize" = "latest"`, `"helm" = "latest"`} {
		if !strings.Contains(df, want) {
			t.Errorf("no %s in the Dockerfile:\n%s", want, df)
		}
	}

	if b := s.Sandbox.Image.Build; b == nil || !slices.Contains(b.AllowOutbound, "get.helm.sh:443") {
		t.Errorf("build rules %v: get.helm.sh:443 missing", b)
	}
}

// "#free" selects the open-source tool, in the required presets too.
func TestPresetFree(t *testing.T) {
	t.Parallel()

	const src = presetHead + `
_base: preset.#Preset & {
	#free: _
	_t: [if #free {"opentofu"}, "terraform"][0]
	#tools: (_t): "latest"
}
_top: preset.#Preset & {#requires: [_base]}
`

	for use, want := range map[string]string{
		"_top.#use":                   "terraform",
		"(_top & {#free: true}).#use": "opentofu",
	} {
		s, _, _ := decodeSrc(t, src+"sandbox: mise.#Sandbox & "+use+"\n")

		for _, tool := range []string{"terraform", "opentofu"} {
			if got := strings.Contains(s.Sandbox.Image.Dockerfile.Inline, `"`+tool+`" =`); got != (tool == want) {
				t.Errorf("%s: %s in the Dockerfile = %v", use, tool, got)
			}
		}
	}
}

// The "#free" flag of the devops presets selects one tool of the two, and its
// hosts.
func TestDevopsPresetFree(t *testing.T) {
	t.Parallel()

	for _, free := range []bool{false, true} {
		s, _, _ := decodeSrc(t, presetHead+fmt.Sprintf(`
sandbox: mise.#Sandbox &
	(preset.devops.terraform & {#free: %[1]t}).#use &
	(preset.devops.vault & {#free: %[1]t}).#use
`, free))

		df := s.Sandbox.Image.Dockerfile.Inline
		for tool, want := range map[string]bool{"terraform": !free, "vault": !free, "opentofu": free, "openbao": free, "terragrunt": true} {
			if got := strings.Contains(df, `"`+tool+`" =`); got != want {
				t.Errorf("free %t: %s in the Dockerfile = %t", free, tool, got)
			}
		}

		if got := slices.Contains(s.Sandbox.Image.Build.AllowOutbound, "releases.hashicorp.com:443"); got == free {
			t.Errorf("free %t: releases.hashicorp.com in the build rules = %t", free, got)
		}
	}
}

// flux brings kubernetes, and gcp brings Python, which "lang.python" shares.
func TestDevopsPresetRequires(t *testing.T) {
	t.Parallel()

	src := strings.Replace(presetHead, `mise/preset"`, "mise/preset\"\n\t\"la-boiste.dev/boiste/mise/lang\"", 1)
	s, _, _ := decodeSrc(t, src+`
sandbox: mise.#Sandbox & lang.python.#use & preset.devops.flux.#use & preset.devops.gcp.#use
`)

	df := s.Sandbox.Image.Dockerfile.Inline
	for _, want := range []string{`"flux2"`, `"kubectl"`, `"k9s"`, `"gcloud"`, `"python" = "3.13"`, `"uv"`} {
		if !strings.Contains(df, want) {
			t.Errorf("no %s in the Dockerfile:\n%s", want, df)
		}
	}

	for _, h := range []string{"dl.k8s.io:443", "dl.google.com:443", "pypi.org:443"} {
		if !slices.Contains(s.Sandbox.Image.Build.AllowOutbound, h) {
			t.Errorf("build rules: %s missing", h)
		}
	}
}

// Each dev preset decodes, and a preset with a language brings its tools and its
// hosts.
func TestDevPresets(t *testing.T) {
	t.Parallel()

	// A tool of the preset or of its language.
	for name, tool := range map[string]string{
		"web": "pnpm", "rust-native": "rust", "database": "usql", "api": "grpcurl",
	} {
		s, _, _ := decodeSrc(t, presetHead+`sandbox: mise.#Sandbox & preset.dev."`+name+`".#use`+"\n")

		if df := s.Sandbox.Image.Dockerfile.Inline; !strings.Contains(df, `"`+tool+`" =`) {
			t.Errorf("%s: no %s in the Dockerfile:\n%s", name, tool, df)
		}
	}
}

// The database preset installs "usql" only, and one client for each entry.
func TestDatabasePreset(t *testing.T) {
	t.Parallel()

	// The apk packages and mise tools that an entry adds, and its build host.
	all := []string{
		"postgresql-client", "postgresql-18-client", "mysql-client", "mariadb-client", "valkey-cli",
		"sqlite", "clickhouse", "cassandra-5.0", "neo4j-2026.07", "postgresql-18", "valkey",
		`"redis" =`, `"mongosh" =`, `"duckdb" =`, `"cockroach" =`, "conda.anaconda.org:443", "binaries.cockroachdb.com:443",
	}

	for entry, want := range map[string][]string{
		"{}":                 nil,
		"{postgresql: true}": {"postgresql-client"},
		`{postgresql: {version: "18", server: true}}`:    {"postgresql-18-client", "postgresql-18"},
		"{mysql: true, mariadb: true, sqlite: true}":     {"mysql-client", "mariadb-client", "sqlite"},
		"{redis: {free: true}}":                          {"valkey-cli"},
		"{#free: true, redis: {server: true}}":           {"valkey-cli", "valkey"},
		"{redis: true}":                                  {`"redis" =`, "conda.anaconda.org:443"},
		"{sqlite: false, mongodb: true, duckdb: true}":   {`"mongosh" =`, `"duckdb" =`},
		"{cockroachdb: true, clickhouse: true}":          {`"cockroach" =`, "clickhouse", "binaries.cockroachdb.com:443"},
		`{cassandra: true, neo4j: {version: "2026.07"}}`: {"cassandra-5.0", "neo4j-2026.07"},
	} {
		s, _, _ := decodeSrc(t, presetHead+"sandbox: mise.#Sandbox & (preset.dev.database & "+entry+").#use\n")

		if df := s.Sandbox.Image.Dockerfile.Inline; !strings.Contains(df, `"usql" =`) {
			t.Errorf("%s: no usql", entry)
		}

		got := slices.Concat(imageWords(s.Sandbox.Image.Dockerfile.Inline), s.Sandbox.Image.Build.AllowOutbound)
		for _, w := range all {
			if slices.Contains(got, w) != slices.Contains(want, w) {
				t.Errorf("%s: %s in the image = %t", entry, w, slices.Contains(got, w))
			}
		}
	}
}

// The words of a Dockerfile: the apk packages, and the mise tools as `"name" =`.
func imageWords(df string) []string {
	var words []string

	for _, l := range strings.Split(df, "\n") {
		if name, _, ok := strings.Cut(l, `" = `); ok {
			words = append(words, name+`" =`)

			continue
		}

		words = append(words, strings.Fields(l)...)
	}

	return words
}

// The removed presets are gone.
func TestRemovedPresets(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		`dev."python-data"`, `dev."backend-go"`, `dev."java-spring"`, "dev.mobile", "dev.dotnet", `dev."rust-systems"`,
	} {
		if _, err := loadSrc(t, presetHead+"sandbox: mise.#Sandbox & preset."+name+".#use\n"); err == nil {
			t.Errorf("%s still loads", name)
		}
	}
}

// What a preset adds besides the tools: the CA variable of "api", the run hosts
// of "terraform" and "aws", the files and tools of "ansible".
func TestPresetExtras(t *testing.T) {
	t.Parallel()

	s, _, _ := decodeSrc(t, presetHead+`
sandbox: mise.#Sandbox &
	preset.dev.api.#use &
	preset.devops.terraform.#use &
	preset.devops.ansible.#use &
	preset.devops.aws.#use
`)

	if v := s.Sandbox.Env["NODE_EXTRA_CA_CERTS"]; v.Literal != "/.msb/tls/ca.pem" {
		t.Errorf("NODE_EXTRA_CA_CERTS = %v", v)
	}

	for _, h := range []string{"github.com:443", "release-assets.githubusercontent.com:443", "registry.terraform.io:443", "*.amazonaws.com:443"} {
		if !slices.Contains(s.Sandbox.AllowOutbound, h) {
			t.Errorf("run rules: %s missing", h)
		}
	}

	for _, p := range []string{"/etc/ansible/ansible.cfg", "/etc/ssh/ssh_config.d/50-ansible.conf"} {
		if _, ok := s.Sandbox.Files[p]; !ok {
			t.Errorf("no file %s", p)
		}
	}

	for _, want := range []string{`uvx_args=--with jmespath --with passlib]" = "latest"`, `"pypi:molecule"`, `"s5cmd"`, "libxml2-2.13-2"} {
		if !strings.Contains(s.Sandbox.Image.Dockerfile.Inline, want) {
			t.Errorf("no %s in the Dockerfile", want)
		}
	}
}

// The presets of the engines set the engine and mount the volume that the user
// gives; "kind" brings Docker; two engines are an error.
func TestPresetEngine(t *testing.T) {
	t.Parallel()

	const head = presetHead + "volumes: store: {kind: \"disk\", size: \"4G\"}\nsandbox: mise.#Sandbox & "

	for use, want := range map[string]struct{ engine, path string }{
		"preset.container.docker.#use":                             {"docker", ""},
		"preset.devops.kind.#use":                                  {"docker", ""},
		"(preset.container.docker & {#state: volumes.store}).#use": {"docker", "/var/lib/docker"},
		"(preset.container.podman & {#state: volumes.store}).#use": {"podman", "/home/agent/.local/share/containers"},
	} {
		s, _, _ := decodeSrc(t, head+use+"\n")

		if got := s.Sandbox.ContainerEngine; got != want.engine {
			t.Errorf("%s: engine %q, want %q", use, got, want.engine)
		}

		if _, ok := s.Sandbox.Mounts[want.path]; ok != (want.path != "") {
			t.Errorf("%s: mounts %v", use, s.Sandbox.Mounts)
		}
	}

	if _, err := tryDecode(t, head+"preset.devops.kind.#use & preset.container.podman.#use\n"); err == nil {
		t.Error("two engines: no error")
	}
}
