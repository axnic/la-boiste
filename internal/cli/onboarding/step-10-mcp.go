package onboarding

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"la-boiste/internal/config"
	"la-boiste/internal/config/scaffold"
)

// serverPrefix starts the keys of the answers about a server.
const serverPrefix = "mcp."

var (
	serverName   = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)
	npmPackage   = regexp.MustCompile(`^(@[a-z0-9._-]+/)?[a-z0-9][a-z0-9._-]*@[a-zA-Z0-9][a-zA-Z0-9._+-]*$`)
	pypiPackage  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*==[a-zA-Z0-9][a-zA-Z0-9._+-]*$`)
	imageRef     = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._/:-]*[:@][a-zA-Z0-9][a-zA-Z0-9._:-]*$`)
	variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	serverURL    = regexp.MustCompile(`^https?://[a-z0-9.-]+(:[1-9][0-9]{0,4})?(/[A-Za-z0-9._~/-]*)?$`)
	noControl    = regexp.MustCompile(`^[^\x00-\x1f\x7f]+$`)
)

var mcpStep = step{
	key: "mcp", many: true, talk: true, ask: "Which MCP servers does the agent need? Each server gives it tools. Each server is also one more program to trust.",
	options: []string{"none: no MCP server. You can add one later", "<name>,<name>: servers that fit what the user said. You can propose the MCP servers that you have yourself. Say that they are yours"},
	hint:    "short names in lower case, for example github,grafana. The next step is about where each server runs. You can also use a server that already has a URL, on the Internet or on the local network",
	set:     setServers,
}

// setServers keeps the answers of the servers that stay.
func setServers(o *setup, v string) error {
	old := o.Servers
	o.Servers = nil

	if v == noAnswer {
		return nil
	}

	for _, name := range values(v) {
		if name == noAnswer || !serverName.MatchString(name) {
			return fmt.Errorf("use names with a-z, 0-9 and -, with commas between them, or none")
		}

		if slices.ContainsFunc(o.Servers, func(s scaffold.Server) bool { return s.Name == name }) {
			continue
		}

		s := scaffold.Server{Name: name}
		if i := slices.IndexFunc(old, func(s scaffold.Server) bool { return s.Name == name }); i >= 0 {
			s = old[i]
		}

		o.Servers = append(o.Servers, s)
	}

	return nil
}

// onServer makes the setter of an answer about the server i.
func onServer(i int, set func(s *scaffold.Server, v string) error) func(o *setup, v string) error {
	return func(o *setup, v string) error {
		return set(&o.Servers[i], v)
	}
}

// serverSteps are the answers about the server i. talkAboutServers asks for them.
func serverSteps(i int, s scaffold.Server) []step {
	key := serverPrefix + s.Name + "."
	hosts := func(s *scaffold.Server, v string) error {
		s.Secrets = nil

		return setHosts(&s.Hosts, v)
	}

	steps := []step{{key: key + "where", clears: key, set: onServer(i, setWhere)}}
	if s.Remote {
		return append(steps,
			step{key: key + "url", clears: key + "secrets", set: onServer(i, setURL)},
			step{key: key + "hosts", clears: key + "secrets", set: onServer(i, setRemoteHosts)},
			step{key: key + "secrets", set: onServer(i, setSecrets)})
	}

	if !s.Host {
		steps = append(steps,
			step{key: key + "image", set: onServer(i, setImage)},
			step{key: key + "hosts", clears: key + "secrets", set: onServer(i, hosts)})
	}

	return append(steps,
		step{key: key + "command", optional: !s.Host, set: onServer(i, setCommand)},
		step{key: key + "port", optional: true, set: setPort(i)},
		step{key: key + "env", optional: true, set: onServer(i, setEnv)},
		// No network, no secret to send.
		step{key: key + "secrets", when: func(*setup) bool { return s.Host || len(s.Hosts) > 0 }, set: onServer(i, setSecrets)})
}

// talkAboutServers leads the conversation about the servers with no complete
// answer.
func talkAboutServers(o *setup, answers map[string]string) string {
	var names, missing []string

	for i, s := range o.Servers {
		for _, q := range serverSteps(i, s) {
			if _, done := answers[q.key]; !done && q.isAsked(o) {
				missing = append(missing, q.key+"=")

				if !slices.Contains(names, s.Name) {
					names = append(names, s.Name)
				}
			}
		}
	}

	return fmt.Sprintf(serverTalk, strings.Join(names, ", "), apkArch(), nextCommand(o, answers, ""), strings.Join(missing, " "))
}

const serverTalk = `TALK WITH THE USER ABOUT THESE MCP SERVERS: %s.
This is a conversation. Write text, do not use a question tool, and end your turn after each message. The user can ask, refuse or change something. If the user said "do it all", take your proposal.

1. READ the documentation of each server: its official repository and its registry page. Do not guess. Find:
   - who publishes it, and its last version
   - its image, or its npm or PyPI package, for %s
   - stdio or HTTP, its command and its variables
   - the hosts that it calls
   - the secrets that it needs, and their smallest rights
   - what it needs on this computer: files, a program or an open session
   - if it already runs somewhere, its URL and how to sign in: nothing, a token that does not change, or OAuth. For OAuth, find the hosts of the sign-in: curl <URL>/.well-known/oauth-protected-resource

2. PROPOSE the complete setup of all the servers in one message. For each server, write some lines:
   - What it can do, and who publishes it.
   - Where it runs, and why. Choose one:
     - remote: it already has an HTTP URL, on the Internet or on the local network. Recommend this then. The agent calls the URL directly, and nothing runs here.
       A token that does not change stays on this computer. The sandbox gets a placeholder.
       With OAuth, the sign-in is a file in the sandbox. Say that a hostile text can make the agent use it, or send it to an open host.
     - host, as a relay to this URL: only if the user wants the OAuth sign-in to stay on this computer.
       The command is mcp-remote at an exact version, with the URL, in nono. The relay protects the sign-in, not the data: the agent can still use the server.
     - isolated (recommended with no URL): in its own small virtual machine. It never sees a file of this computer and reaches only its hosts. It gets a placeholder in place of each secret.
     - host: on this computer, with the rights of the user. Say the risk: a text that the agent reads (a web page, an issue) can make it use this server.
       Then the server can act on the files, the sessions and the network of the user.
       Use host only for this relay, or for a server that needs something of this computer. Such a server cannot work isolated, and la-boiste cannot share a folder with it.
   - Its image, its hosts (it can send data to them) and its secrets. Never ask for the value of a secret: the user saves it in a file at the end.

3. WHEN THE USER AGREES, run this command with the answers of each server, in this order. Then obey its output.

  %s <answers>

  Still missing: %s

  remote:   mcp.<name>.where=remote mcp.<name>.url=<URL> mcp.<name>.hosts=<hosts of the sign-in> mcp.<name>.secrets=<VARIABLE>@<host>
  isolated: mcp.<name>.where=isolated mcp.<name>.image=<image> mcp.<name>.hosts=<host>,<host> mcp.<name>.secrets=<VARIABLE>@<host>
  host:     mcp.<name>.where=host mcp.<name>.command='<command>' mcp.<name>.secrets=<VARIABLE>,<VARIABLE>

The answers:
- image: prefer a small and secure image, with few known vulnerabilities. Use this order:
    image:cgr.dev/chainguard/<name>:<version>, if Chainguard has one that the user can pull
    npm:<package>@<version> or pypi:<package>==<version>: la-boiste builds it on Wolfi, the secure base of the sandbox
    image:<reference>:<version>: the official image of the server
  Check that it exists, with an exact version.
  For a program in another form, say that you will build it at the end. Build it on cgr.dev/chainguard/wolfi-base with apk packages, not on Debian or Alpine.
- hosts: names with commas, port 443. With none, there is no network, and then no secrets.
- secrets: none if there is none. If two hosts need one secret, write it two times.
- Add these only if the documentation asks for them:
    mcp.<name>.port=<port>: HTTP, not stdio. An isolated server must listen on 0.0.0.0.
    mcp.<name>.env='NAME=value,NAME=value': never a secret.
    mcp.<name>.command='<command>', for an isolated server: replaces the command of the image, with no shell.
- command, on this computer: limit it with nono, and tell the user what each right gives:
    nono run --silent --workdir <folder of the server> --read <folder of the server> <rights> -- <command>
  - --workdir: with no terminal, nono starts only if its folder is open. Do not use --allow-cwd: it opens the folder of Boistefile.cue.
  - Files: use --read-file <file> or --read <folder>. Use --allow <folder> only where the server writes. The temporary folder of the system stays open for writing.
    Never open the home folder, ~/.ssh, ~/.aws, ~/.config or the folder of a browser.
  - The program: use --read <folder> for its runtime and for its package. The runtime is the real folder of node or python, often in a version manager.
  - npx and uvx download at the start. They need the registry and write in their cache.
    Prefer a package at an exact version that the user installs in its own folder before the first start. Give the user that command.
  - Network: use --allow-domain <host> for each host, or --block-net. For a server that talks HTTP, use --listen-port <port>.
  Run nono run --help for the options of the installed version. If nono is missing, install nothing and give https://nono.sh to the user. Say that with no nono, the server can read all the files of the user.
  --silent hides the errors of nono. Test the rights with no --silent and only the runtime: nono run --workdir <folder> <rights> -- <runtime> --version </dev/null
  Do not start the server yourself.

` + networkFacts + `
`

// networkFacts is what the filter can do. An agent that does not know it tells
// the user that a server of the local network is impossible, or proposes an IP.
const networkFacts = `THE NETWORK OF THE SANDBOX. We tested this. Do not say that a host is impossible. Do not replace a name with an IP address.
- You can open any server by its name: on the Internet, on the local network or behind a VPN. You cannot open this computer.
- Port 443, "<name>:443": true. HTTPS goes through the TLS interception of msb. It reads the name of each request, so another name on the same address stays closed.
  The server needs a certificate of a public CA. A program with its own list of CAs, or that pins a certificate, fails.
- Another port, "<name>:22": true. There is no interception. Strict mode must be off, and it goes off by itself. On such a port, msb checks the address and not the name.
- A name with a private address (10.x, 172.16-31.x, 192.168.x, 100.64-127.x) also needs allowPrivateDomains: true, next to allowOutbound.
  Without it, the name does not resolve. The names that no rule opens stay closed.
- An IP address does not make its name resolve. It opens each name behind it (a reverse proxy).
`

func setWhere(s *scaffold.Server, v string) error {
	*s = scaffold.Server{Name: s.Name, Host: v == "host", Remote: v == "remote"}

	return oneOf(v, "remote", "isolated", "host")
}

// setURL keeps the URL of a remote server. A secret in the URL would be in the
// file and in the configuration of the agent.
func setURL(s *scaffold.Server, v string) error {
	s.URL, s.Secrets = v, nil

	if !serverURL.MatchString(v) || !hostName.MatchString(s.URLHost()) {
		return fmt.Errorf("use a URL with a name, for example https://mcp.example.com/mcp, with no user, no \"?\" and no \"#\": a secret goes in the answer secrets")
	}

	return findPrivate(s)
}

func setRemoteHosts(s *scaffold.Server, v string) error {
	s.Secrets = nil

	if err := setHosts(&s.Hosts, v); err != nil {
		return err
	}

	return findPrivate(s)
}

// LookupHost resolves a name on the Host. The tests replace it.
var LookupHost = net.DefaultResolver.LookupHost

// findPrivate finds whether a host of the server has a private address: the
// sandbox resolves such a name only if the file says it.
func findPrivate(s *scaffold.Server) error {
	s.Private = false

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for _, h := range append([]string{s.URLHost()}, s.Hosts...) {
		if h == "" || strings.HasPrefix(h, "*.") {
			continue
		}

		addresses, err := LookupHost(ctx, h)
		if err != nil {
			return fmt.Errorf("the name %s does not resolve on this computer. Check it, or connect the VPN, and run the command again", h)
		}

		for _, a := range addresses {
			if ip, err := netip.ParseAddr(a); err == nil && (ip.IsLoopback() || ip.IsUnspecified()) {
				return fmt.Errorf("%s is this computer, and the sandbox cannot reach it. Use host", h)
			} else if err == nil && config.OpensLocalNetwork(ip.String()) {
				s.Private = true
			}
		}
	}

	return nil
}

func setImage(s *scaffold.Server, v string) error {
	s.Image, s.NPM, s.PyPI = "", "", ""
	form, name, _ := strings.Cut(v, ":")

	switch {
	case form == "image" && imageRef.MatchString(name):
		s.Image = name
	case form == "npm" && npmPackage.MatchString(name):
		s.NPM = name
	case form == "pypi" && pypiPackage.MatchString(name):
		s.PyPI = name
	default:
		return fmt.Errorf("use image:<reference>:<version>, npm:<package>@<version> or pypi:<package>==<version>")
	}

	return nil
}

// setPort makes the server i talk HTTP. Two servers cannot share a port.
func setPort(i int) func(o *setup, v string) error {
	return func(o *setup, v string) error {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("use a port, from 1 to 65535")
		}

		for j, other := range o.Servers {
			if j != i && other.Port == n {
				return fmt.Errorf("it is the port of the server %s", other.Name)
			}
		}

		o.Servers[i].Port = n

		return nil
	}
}

func setCommand(s *scaffold.Server, v string) error {
	if s.Command = v; !noControl.MatchString(v) {
		return fmt.Errorf("give a command on one line")
	}

	// Some agents give the name of the option, not the command.
	if first, _, _ := strings.Cut(v, " "); path.Base(first) == "nono" && !strings.Contains(v, " -- ") {
		return fmt.Errorf("give the complete command that the user accepted: nono run <rights> -- <command>")
	}

	return nil
}

func setEnv(s *scaffold.Server, v string) error {
	s.Env = nil

	for item := range strings.SplitSeq(v, ",") {
		name, value, ok := strings.Cut(item, "=")
		if !ok || !variableName.MatchString(name) || !noControl.MatchString(value) {
			return fmt.Errorf("use NAME=value, with commas between them")
		}

		s.Env = append(s.Env, scaffold.EnvVar{Name: name, Value: value})
	}

	return nil
}

func setSecrets(s *scaffold.Server, v string) error {
	s.Secrets = nil

	if v == noAnswer {
		return nil
	}

	for _, item := range values(v) {
		name, host, _ := strings.Cut(item, "@")
		if !variableName.MatchString(name) {
			return fmt.Errorf("use the names of the variables, never the values")
		}

		hosts := s.Hosts
		if strings.HasPrefix(s.URL, "https://") {
			hosts = append([]string{s.URLHost()}, hosts...)
		}

		if s.Host {
			host = ""
		} else if !slices.Contains(hosts, host) {
			return fmt.Errorf("use <VARIABLE>@<host>, with an HTTPS host of this server: %s", listOrNone(hosts))
		}

		s.Secrets = append(s.Secrets, scaffold.Secret{Name: name, SendTo: host})
	}

	return nil
}
