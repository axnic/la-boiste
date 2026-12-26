// Package scaffold writes the first Boistefile.cue of an environment, for
// la-boiste init. It is the only Go code that knows the names of the products
// of the CUE library (internal/config/boiste). It returns text: it reads
// nothing on the Host and writes no file.
package scaffold

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"text/template"

	"cuelang.org/go/cue/format"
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

// Options are the choices of the user.
type Options struct {
	Name  string // the name of the environment: see Name
	Agent string // one of Agents
	Forge string // one of Forges
	// The author of the commits in the sandbox. Without both, or with a
	// character that the library refuses, the file has a comment instead.
	GitName, GitEmail string
}

var file = template.Must(template.New("Boistefile.cue").Parse(`package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
{{- if .HasForge}}
	"la-boiste.dev/boiste/mise/scm"
{{- end}}
)

name: "{{.Name}}"

// Only the volumes survive a rebuild.
volumes: {
	work: {kind: "dir"} // your clones
	{{.Agent}}: {kind: "dir"} // sign-in and history of the agent
{{- if .HasConfig}}
	config: {kind: "dir"} // settings of the agent
{{- end}}
}

// Each "#use" installs a product and opens its hosts. All the others are denied.
sandbox: mise.#Sandbox &
	(agentic.{{.Agent}} & {#state: volumes.{{.Agent}}{{if .HasConfig}}, #config: volumes.config{{end}}}).#use &
{{- if .HasForge}}
	scm.{{.Forge}}.#use & // HTTPS only
{{- end}}
{
	mounts: "/home/agent/work": volumes.work

	// The author of the commits in the sandbox.
{{- if .HasGit}}
	#mise: git: {name: "{{.GitName}}", email: "{{.GitEmail}}"}
{{- else}}
	// #mise: git: {name: "Your Name", email: "you@example.com"}
{{- end}}

	// One more host that the agent can reach:
	// allowOutbound: "registry.npmjs.org:443": true
}
`))

// File is the content of the Boistefile.cue of o.
func File(o Options) ([]byte, error) {
	var b bytes.Buffer

	err := file.Execute(&b, struct {
		Options

		HasForge, HasConfig, HasGit bool
	}{o, o.Forge != NoForge, o.Agent == "opencode", o.HasGit()})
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
