// Package scaffold writes the first Boistefile.cue of an environment, for
// la-boiste init and la-boiste onboarding. It writes any product of the CUE
// library (internal/config/boiste), and finds a product by the name that a user
// gives. It returns text: it reads nothing on the Host and writes no file.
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

// A Product is a product of the library, as the caller read it there.
type Product struct {
	Package string // "agentic": the folder of boiste/mise
	Name    string // "node.pnpm"
	Volumes []Volume
	NoHost  bool // the product opens no host of its own
}

// A Volume is a parameter of a product that takes a volume.
type Volume struct {
	Param string // "state"
	Kind  string // "dir" or "disk"
	Mount string // where the product mounts it
}

// Expr is the product in CUE, for example agentic.claude.
func (p Product) Expr() string {
	segments := strings.Split(p.Name, ".")
	for i, s := range segments {
		segments[i] = label(s)
	}

	return p.Package + "." + strings.Join(segments, ".")
}

var identifier = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func label(s string) string {
	if identifier.MatchString(s) {
		return s
	}

	return literal.String.Quote(s)
}

// diskSize is the size of a volume that must be a disk, as in the reference of
// the library.
const diskSize = "2G"

// A declared volume of the file.
type declared struct{ Name, Kind, Comment string }

// A use is a product that the file unifies into "sandbox", with the CUE of the
// volumes that its parameters take.
type use struct{ Expr, Args string }

// volumes gives each parameter a volume. Two products that mount the same path
// get the same one, because one path takes one volume.
func (o Options) volumes() (all []declared, uses []use) {
	byMount, seen := map[string]string{}, map[string]bool{}

	for _, p := range slices.Concat(o.Agents, o.Languages, o.Extras) {
		var args []string

		for _, v := range p.Volumes {
			name, ok := byMount[v.Mount]
			if !ok {
				name = Name(p.Name)
				if v.Param != "state" {
					name += "-" + Name(v.Param)
				}

				byMount[v.Mount] = name
			}

			if !seen[name] {
				seen[name] = true
				d := declared{Name: label(name), Kind: `kind: "` + v.Kind + `"`, Comment: "~" + strings.TrimPrefix(v.Mount, "/home/agent")}

				if p.Package == "agentic" && v.Param == "state" {
					d.Comment = "sign-in and history of " + p.Name
				}

				if v.Kind == "disk" {
					d.Kind += `, size: "` + diskSize + `"`
				}

				all = append(all, d)
			}

			ref := "volumes." + name
			if !identifier.MatchString(name) {
				ref = "volumes[" + literal.String.Quote(name) + "]"
			}

			args = append(args, "#"+v.Param+": "+ref)
		}

		uses = append(uses, use{Expr: p.Expr(), Args: strings.Join(args, ", ")})
	}

	return all, uses
}

// Hostless are the agents that open no host: the user must add theirs.
func (o Options) Hostless() string {
	var names []string

	for _, p := range o.Agents {
		if p.NoHost {
			names = append(names, p.Name)
		}
	}

	return strings.Join(names, ", ")
}

// Imports are the packages of the products of the file.
func (o Options) Imports() []string {
	var all []string

	if o.HasForge() {
		all = append(all, "scm")
	}

	for _, p := range slices.Concat(o.Agents, o.Languages, o.Extras) {
		all = append(all, p.Package)
	}

	slices.Sort(all)

	return slices.Compact(all)
}

// Options are the choices of the user.
type Options struct {
	Name   string    // the name of the environment: see Name
	Agents []Product // of "agentic", or none with an agent of Tools
	Forges []string  // products of "scm", or none
	// The author of the commits in the sandbox. Without both, or with a
	// character that the library refuses, the file has a comment instead.
	GitName, GitEmail string

	Languages []Product // of "lang"
	Extras    []Product // of "preset", "ade" and "ide"
	Token     bool      // git over HTTPS signs in with the token of TokenFile
	SSH       bool      // git over SSH signs in with the key of SSHKeyFile
	Large     bool      // 4 CPUs and 8G, not the default size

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
func (o Options) HasForge() bool { return len(o.Forges) > 0 }

// Has reports whether the user chose the language.
func (o Options) Has(language string) bool {
	return slices.ContainsFunc(o.Languages, func(p Product) bool { return p.Name == language })
}

var file = template.Must(template.New("Boistefile.cue").Funcs(template.FuncMap{
	"q": literal.String.Quote,
	"indent": func(s string) string {
		return "\t\t\t\t" + strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n\t\t\t\t")
	},
}).Parse(`package lb

import (
	"la-boiste.dev/boiste/mise"
{{- range .Imports}}
	"la-boiste.dev/boiste/mise/{{.}}"
{{- end}}
)

schema: 1
name: "{{.Name}}"

// Only the volumes survive a rebuild.
volumes: {
	work: {kind: "dir"} // your clones
{{- range .Volumes}}
	{{.Name}}: { {{- .Kind -}} } // {{.Comment}}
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
{{- with .Hostless}}
// The library opens no host for {{.}}: add the ones of its service.
{{- end}}
sandbox: mise.#Sandbox &
{{- range .Uses}}
{{- if .Args}}
	({{.Expr}} & { {{- .Args -}} }).#use &
{{- else}}
	{{.Expr}}.#use &
{{- end}}
{{- end}}
{{- range .Forges}}
{{- if $.UsesSSH .}}
	(scm.{{.}} & {#ssh: true}).#use & // HTTPS, and SSH on port 22
{{- else}}
	scm.{{.}}.#use & // HTTPS only
{{- end}}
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
{{- range .Tokens}}

	// The sandbox gets a placeholder. Only {{.Host}} gets the token.
	secrets: {{.Var}}: {from: file: "{{.File}}", sendTo: {"{{.Host}}": true}}
{{- end}}

	// The credential helper of git: it signs in to {{.TokenHosts}} with the token.
	env: {
		GIT_CONFIG_COUNT:   "{{len .Tokens}}"
{{- range $i, $t := .Tokens}}
		GIT_CONFIG_KEY_{{$i}}:   "credential.https://{{$t.Host}}.helper"
		GIT_CONFIG_VALUE_{{$i}}: "!f() { echo username={{$t.User}}; echo \"password=${{$t.Var}}\"; }; f"
{{- end}}
	}
{{- end}}
{{- if .HasSSH}}

	// The SSH agent of this computer signs in with this key only. The private
	// key never enters the sandbox.
	sshAgent: key: from: file: "{{.SSHKeyFile}}.pub"
{{- if .HasAzureSSH}}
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

	volumes, uses := o.volumes()

	err := file.Execute(&b, struct {
		Options

		HasGit  bool
		Volumes []declared
		Uses    []use
	}{o, o.HasGit(), volumes, uses})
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
