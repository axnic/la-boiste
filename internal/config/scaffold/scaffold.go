// Package scaffold writes the first Boistefile.cue of an environment, for
// la-boiste init and la-boiste onboarding. It is the only Go code that knows the names of the products
// of the CUE library (internal/config/boiste). It returns text: it reads
// nothing on the Host and writes no file.
package scaffold

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"text/template"

	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/literal"
)

// NoForge is the forge of an environment that opens no Git host.
const NoForge = "none"

// Agents are the agent CLIs of the library that work with no more
// configuration. The first one is the default. goose and auggie are not here:
// the library opens no host for them, so the user must choose the hosts.
var Agents = []string{"claude", "codex", "gemini", "copilot", "qwen", "opencode"}

// Forges are the Git forges of the library, and NoForge. The first one is the
// default.
var Forges = []string{"github", "gitlab", "codeberg", "bitbucket", "sourcehut", "azuredevops", NoForge}

// Languages are the products of the library for the programming languages that
// onboarding offers: Python comes with uv, Java needs Maven or Gradle.
var Languages = []string{"node", "python.uv", "go", "rust", "java.maven", "java.gradle"}

// Options are the choices of the user.
type Options struct {
	Name   string   // the name of the environment: see Name
	Agents []string // some of Agents, or none with an agent of Tools
	Forge  string   // one of Forges
	// The author of the commits in the sandbox. Without both, or with a
	// character that the library refuses, the file has a comment instead.
	GitName, GitEmail string

	Languages []string // some of Languages
	Token     bool     // git over HTTPS signs in with the token of TokenFile
	SSH       bool     // git over SSH signs in with the key of SSHKeyFile
	Large     bool     // 4 CPUs and 8G, not the default size

	// For a language or an agent that the library does not have. The caller checks the
	// values: the names go in the file as they are.
	Packages   []string // apk packages of the image
	Tools      []Tool   // tools of mise
	CAVars     []string // variables that take a file of CA certificates
	States     []string // folders of the home that a volume keeps, for example .vibe
	BuildHosts []string // hosts of the build of the image, on port 443
	Hosts      []string // hosts of the sandbox, on port 443

	Open bool // the sandbox reaches every public server

	Servers []Server // MCP servers
}

// Tool is a tool of mise and its version.
type Tool struct{ Name, Version string }

// StateVolume is the volume of a folder of States.
func (Options) StateVolume(folder string) string { return "state-" + Name(folder) }

// HasExtra reports whether the file installs what the library does not have.
func (o Options) HasExtra() bool { return len(o.Packages)+len(o.Tools) > 0 }

// HasForge reports whether the sandbox uses a forge of the library.
func (o Options) HasForge() bool { return o.Forge != "" && o.Forge != NoForge }

// Has reports whether the user chose the language.
func (o Options) Has(language string) bool { return slices.Contains(o.Languages, language) }

var file = template.Must(template.New("Boistefile.cue").Funcs(template.FuncMap{
	"q": literal.String.Quote,
	"indent": func(s string) string {
		return "\t\t\t\t" + strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n\t\t\t\t")
	},
}).Parse(`package lb

import (
	"la-boiste.dev/boiste/mise"
{{- if .Agents}}
	"la-boiste.dev/boiste/mise/agentic"
{{- end}}
{{- if .Languages}}
	"la-boiste.dev/boiste/mise/lang"
{{- end}}
{{- if .HasForge}}
	"la-boiste.dev/boiste/mise/scm"
{{- end}}
)

name: "{{.Name}}"

// Only the volumes survive a rebuild.
volumes: {
	work: {kind: "dir"} // your clones
{{- range .Agents}}
	{{.}}: {kind: "dir"} // sign-in and history of the agent
{{- end}}
{{- if .HasConfig}}
	config: {kind: "dir"} // settings of opencode
{{- end}}
{{- range .States}}
	"{{$.StateVolume .}}": {kind: "dir"} // ~/{{.}}
{{- end}}
}

{{if .Open -}}
// Each "#use" installs a product.
{{- else -}}
// Each "#use" installs a product and opens its hosts. All the others are denied.
{{- end}}
sandbox: mise.#Sandbox &
{{- range .Agents}}
	(agentic.{{.}} & {#state: volumes.{{.}}{{if eq . "opencode"}}, #config: volumes.config{{end}}}).#use &
{{- end}}
{{- if .HasSSH}}
	(scm.{{.Forge}} & {#ssh: true}).#use & // HTTPS, and SSH on port 22
{{- else if .HasForge}}
	scm.{{.Forge}}.#use & // HTTPS only
{{- end}}
{{- range .Languages}}
	lang.{{.}}.#use &
{{- end}}
{
	mounts: "/home/agent/work": volumes.work
{{- range .States}}
	mounts: "/home/agent/{{.}}": volumes["{{$.StateVolume .}}"]
{{- end}}

	// The author of the commits in the sandbox.
{{- if .HasGit}}
	#mise: git: {name: "{{.GitName}}", email: "{{.GitEmail}}"}
{{- else}}
	// #mise: git: {name: "Your Name", email: "you@example.com"}
{{- end}}
{{- if .HasToken}}

	// The sandbox gets a placeholder. Only {{.TokenHost}} gets the token.
	secrets: {{.TokenVar}}: {from: file: "{{.TokenFile}}", sendTo: {"{{.TokenHost}}": true}}

	// The credential helper of git: it signs in to {{.TokenHost}} with the token.
	env: {
		GIT_CONFIG_COUNT:   "1"
		GIT_CONFIG_KEY_0:   "credential.https://{{.TokenHost}}.helper"
		GIT_CONFIG_VALUE_0: "!f() { echo username={{.TokenUser}}; echo \"password=${{.TokenVar}}\"; }; f"
	}
{{- end}}
{{- if .HasSSH}}

	// The SSH agent of this computer signs in with this key only. The private
	// key never enters the sandbox.
	sshAgent: key: from: file: "{{.SSHKeyFile}}.pub"
{{- if eq .Forge "azuredevops"}}
	knownHosts: "ssh.dev.azure.com": "auto"
{{- end}}
{{- end}}
{{- if .Has "python.uv"}}

	// uv uses the Python of the image, and downloads none.
	env: UV_PYTHON_DOWNLOADS: "never"
{{- end}}
{{- if .HasExtra}}

	// Not in the library of la boiste, and not tested by it.
	#mise: {
{{- if .Packages}}
		packages: { {{- range .Packages}}"{{.}}": true, {{end -}} }
{{- end}}
{{- if .Tools}}
		tools: { {{- range .Tools}}"{{.Name}}": "{{.Version}}", {{end -}} }
{{- end}}
{{- if .BuildHosts}}
		buildOutbound: { {{- range .BuildHosts}}"{{.}}:443": true, {{end -}} }
{{- end}}
	}
{{- end}}
{{- if .CAVars}}

	// The CA of the network filter is in this file.
	env: { {{- range .CAVars}}{{.}}: "/etc/ssl/certs/ca-certificates.crt", {{end -}} }
{{- end}}
{{- if .Hosts}}

	// The hosts of what is not in the library.
	allowOutbound: { {{- range .Hosts}}"{{.}}:443": true, {{end -}} }
{{- end}}
{{- if .ServerBuildHosts}}

	// For the images of the MCP servers.
	#mise: buildOutbound: { {{- range .ServerBuildHosts}}"{{.}}:443": true, {{end -}} }
{{- end}}
{{- range $s := .RemoteServers}}

	// The MCP server {{.Name}}: the agents call it directly.
{{- range .Rules}}
	allowOutbound: {{q .}}: true
{{- end}}
{{- range .Secrets}}
	secrets: {{.Name}}: {from: file: {{q ($s.SecretFile .)}}, sendTo: {{q .SendTo}}: true}
{{- end}}
{{- end}}
{{- if .HasPrivateDomains}}

	// A name above has an address of the local network. Without this line, it does
	// not resolve. The names that no rule opens stay closed.
	allowPrivateDomains: true
{{- end}}
{{- if .Large}}

	resources: {cpus: 4, memory: "8G"}
{{- end}}

{{- if .Open}}

	// WARNING: the sandbox reaches every public server, so the agent can send
	// your code and your data to any of them. Without this line, only the hosts
	// of the products are open.
	allowOutbound: "@public": true
{{- else}}

	// One more host that the agent can reach:
	// allowOutbound: "registry.npmjs.org:443": true
{{- end}}
}
` + servers))

// File is the content of the Boistefile.cue of o.
func File(o Options) ([]byte, error) {
	var b bytes.Buffer

	err := file.Execute(&b, struct {
		Options

		HasConfig, HasGit bool
	}{o, slices.Contains(o.Agents, "opencode"), o.HasGit()})
	if err != nil {
		return nil, fmt.Errorf("write the Boistefile: %w", err)
	}

	src, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format the Boistefile: %w", err)
	}

	return src, nil
}

// HasGit reports whether the file gets the author of the commits.
func (o Options) HasGit() bool { return gitValue(o.GitName) && gitValue(o.GitEmail) }

// unquotable is what #mise.git refuses: quotes, backslashes and control
// characters. The value is then also safe in a CUE string.
var unquotable = regexp.MustCompile(`["\\\x00-\x1f\x7f]|\{\{`)

func gitValue(v string) bool { return v != "" && !unquotable.MatchString(v) }

var notName = regexp.MustCompile(`[^a-z0-9]+`)

// Name makes the name of an environment from the name of its folder: "My
// Site" gives "my-site". It is "sandbox" when nothing is left.
func Name(folder string) string {
	name := strings.Trim(notName.ReplaceAllString(strings.ToLower(folder), "-"), "-")
	if name == "" {
		return "sandbox"
	}

	return name
}
