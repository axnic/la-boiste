package scaffold

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// A Server is an MCP server: in its own MicroVM, on the Host, or somewhere else
// (Remote), and then the agents call its URL and the file opens its hosts.
type Server struct {
	Name string
	Host bool // runs on the Host: Command, Port, Env and the names of Secrets only

	Remote  bool
	URL     string // http or https
	Private bool   // a host of the server has a private address

	// One of the three: an existing image, or a package to build an image from,
	// as name@version (npm) or name==version (PyPI).
	Image, NPM, PyPI string

	Command string   // "": the command of the image
	Port    int      // 0: stdio
	Hosts   []string // on port 443
	Env     []EnvVar // plain values
	Secrets []Secret
}

// EnvVar is a plain variable.
type EnvVar struct{ Name, Value string }

// Secret is a variable that a file of the Host gives. In a MicroVM, only SendTo
// gets the value. On the Host, the server reads the value: SendTo is "".
type Secret struct{ Name, SendTo string }

// SecretFile is the file of the Host that holds the secret.
func (s Server) SecretFile(secret Secret) string {
	return "~/.config/la-boiste/" + s.Name + "-" + strings.ToLower(secret.Name)
}

// URLHost is the host of the URL.
func (s Server) URLHost() string {
	u, err := url.Parse(s.URL)
	if err != nil {
		return ""
	}

	return u.Hostname()
}

// Rules are the outbound rules that the sandbox needs to call a remote server.
func (s Server) Rules() []string {
	u, err := url.Parse(s.URL)
	if err != nil || s.URL == "" {
		return nil
	}

	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}

	rules := []string{u.Hostname() + ":" + port}

	for _, h := range s.Hosts {
		if r := h + ":443"; r != rules[0] {
			rules = append(rules, r)
		}
	}

	return rules
}

// RemoteServers are the servers that the agents call directly.
func (o Options) RemoteServers() []Server { return o.servers(true) }

// LocalServers are the servers that la boiste runs.
func (o Options) LocalServers() []Server { return o.servers(false) }

func (o Options) servers(remote bool) []Server {
	return slices.DeleteFunc(slices.Clone(o.Servers), func(s Server) bool { return s.Remote != remote })
}

// HasPrivateDomains reports whether a remote server has a private address.
func (o Options) HasPrivateDomains() bool {
	return slices.ContainsFunc(o.Servers, func(s Server) bool { return s.Remote && s.Private })
}

// Built reports whether la boiste builds the image of the server.
func (s Server) Built() bool { return !s.Host && !s.Remote && s.Image == "" }

// HasEnv reports whether the server has an "env" block.
func (s Server) HasEnv() bool { return len(s.Env) > 0 || s.Host && len(s.Secrets) > 0 }

// Dockerfile is the image of a server from npm or PyPI. Its base and packages
// are the ones of the managed image: only PyPI needs more hosts.
func (s Server) Dockerfile() string {
	const base = "FROM cgr.dev/chainguard/wolfi-base:latest\n"

	if s.NPM != "" {
		name := s.NPM[:strings.LastIndex(s.NPM, "@")]

		return base + "RUN apk add --no-cache nodejs-24 npm\nWORKDIR /app\nRUN npm install --no-fund --no-audit " + s.NPM +
			"\n" + fmt.Sprintf("ENTRYPOINT [\"npx\", \"--no-install\", %q]\n", name)
	}

	name, _, _ := strings.Cut(s.PyPI, "==")

	return base + "RUN apk add --no-cache python-3.13 py3.13-pip\nENV PIP_CERT=/etc/ssl/certs/ca-certificates.crt PATH=/app/bin:$PATH\nRUN python3.13 -m venv /app && /app/bin/pip install --no-cache-dir " + s.PyPI +
		"\n" + fmt.Sprintf("ENTRYPOINT [%q]\n", name)
}

// ServerBuildHosts are the hosts that the builds of the servers add. The sandbox
// gets them too: one list for all the images keeps the cache of the builder.
func (o Options) ServerBuildHosts() []string {
	var npm, pypi bool

	for _, s := range o.Servers {
		npm, pypi = npm || s.NPM != "", pypi || s.PyPI != ""
	}

	var hosts []string
	if npm {
		hosts = append(hosts, "registry.npmjs.org")
	}

	if pypi {
		hosts = append(hosts, "pypi.org", "files.pythonhosted.org")
	}

	return hosts
}

const servers = `
{{- if .LocalServers}}

// MCP servers. With an image, a server has its own MicroVM, and reaches only its
// hosts. With no image, it runs on this computer with your rights.
toolset: mcp: servers: {
{{- range $s := .LocalServers}}
	{{q .Name}}: {
{{- if .Port}}
		transport: "streamable-http"
		port: {{.Port}}
{{- else}}
		transport: "stdio"
{{- end}}
{{- if .Built}}
		image: {
			from: dockerfile: inline: """
{{indent .Dockerfile}}
				"""
			// One list for all the images: another one recreates the builder.
			build: allowOutbound: sandbox.image.build.allowOutbound
		}
{{- else if not .Host}}
		image: from: {{q .Image}}
{{- end}}
{{- if .Command}}
		command: {{q .Command}}
{{- end}}
{{- if .HasEnv}}
		env: {
{{- range .Env}}
			{{.Name}}: {{q .Value}}
{{- end}}
{{- if .Host}}{{range .Secrets}}
			{{.Name}}: from: file: {{q ($s.SecretFile .)}} // the server reads the value
{{- end}}{{end}}
		}
{{- end}}
{{- if not .Host}}
{{- if .Hosts}}
		allowOutbound: { {{- range .Hosts}}"{{.}}:443": true, {{end -}} }
{{- end}}
{{- range .Secrets}}
		secrets: {{.Name}}: {from: file: {{q ($s.SecretFile .)}}, sendTo: {"{{.SendTo}}": true}}
{{- end}}
{{- end}}
	}
{{- end}}
}
{{- end}}
`
