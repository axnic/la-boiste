package cli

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

// MCP servers: which ones, then one conversation about all of them: where each
// one runs, its image or its command, its hosts and its secrets. The agent reads
// the documentation of the servers first: the user decides with facts.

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

var mcpStep = onboardStep{
	key: "mcp", many: true, talk: true, ask: "Which MCP servers does the agent need? Each one gives it tools, and is one more program to trust.",
	options: []string{"none: no MCP server. You can add one later", "<name>,<name>: servers that fit what the user said. The MCP servers that you have yourself can be a proposal: say it"},
	hint:    "short names in lower case, for example github,grafana. The next step is about where each one runs. A server that has a URL already, on the Internet or on the local network, is possible too",
	set:     setServers,
}

// setServers keeps the answers of the servers that stay.
func setServers(o *onboarding, v string) error {
	old := o.Servers
	o.Servers = nil

	if v == noAnswer {
		return nil
	}

	for name := range strings.SplitSeq(v, ",") {
		name = strings.TrimSpace(name)
		if !serverName.MatchString(name) {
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

// onServer makes the setter of an answer about the server i. It changes a copy
// of the list: the caller can try an answer on a copy of o.
func onServer(i int, set func(s *scaffold.Server, v string) error) func(o *onboarding, v string) error {
	return func(o *onboarding, v string) error {
		o.Servers = slices.Clone(o.Servers)

		return set(&o.Servers[i], v)
	}
}

// serverSteps are the answers about the server i. onboardServers asks for them.
func serverSteps(i int, s scaffold.Server) []onboardStep {
	key := serverPrefix + s.Name + "."
	hosts := func(s *scaffold.Server, v string) error {
		s.Secrets = nil

		return setHosts(&s.Hosts, v)
	}

	steps := []onboardStep{{key: key + "where", clears: key, set: onServer(i, setWhere)}}
	if s.Remote {
		return append(steps,
			onboardStep{key: key + "url", clears: key + "secrets", set: onServer(i, setURL)},
			onboardStep{key: key + "hosts", clears: key + "secrets", set: onServer(i, setRemoteHosts)},
			onboardStep{key: key + "secrets", set: onServer(i, setSecrets)})
	}

	if !s.Host {
		steps = append(steps,
			onboardStep{key: key + "image", set: onServer(i, setImage)},
			onboardStep{key: key + "hosts", clears: key + "secrets", set: onServer(i, hosts)})
	}

	return append(steps,
		onboardStep{key: key + "command", optional: !s.Host, set: onServer(i, setCommand)},
		onboardStep{key: key + "port", optional: true, set: setPort(i)},
		onboardStep{key: key + "env", optional: true, set: onServer(i, setEnv)},
		// No network, no secret to send.
		onboardStep{key: key + "secrets", when: func(*onboarding) bool { return s.Host || len(s.Hosts) > 0 }, set: onServer(i, setSecrets)})
}

// onboardServers leads the conversation about the servers with no complete
// answer.
func onboardServers(o *onboarding, answers map[string]string) string {
	var names, missing []string

	for i, s := range o.Servers {
		for _, step := range serverSteps(i, s) {
			if _, done := answers[step.key]; !done && !step.optional && (step.when == nil || step.when(o)) {
				missing = append(missing, step.key+"=")

				if !slices.Contains(names, s.Name) {
					names = append(names, s.Name)
				}
			}
		}
	}

	return fmt.Sprintf(serverTalk, strings.Join(names, ", "), apkArch(), nextCommand(o, answers, ""), strings.Join(missing, " "))
}

const serverTalk = `TALK WITH THE USER ABOUT THESE MCP SERVERS: %s.
This is a conversation: write text, use no question tool, and end your turn after each message. The user can ask, refuse or change something. With "do it all", take your proposal.

1. READ the documentation of each server: its official repository and its registry page. Do not guess. Find:
   - who publishes it, and its last version;
   - its image, or its npm or PyPI package, for %s;
   - stdio or HTTP, its command, its variables;
   - the hosts that it calls, the secrets that it needs and their smallest rights;
   - what it needs on this computer: files, a program, a session that is open;
   - if it runs already somewhere, its URL, and how to sign in: nothing, a token that does not change, or OAuth. For OAuth, the hosts of the sign-in: curl <URL>/.well-known/oauth-protected-resource

2. PROPOSE the complete setup of all of them in one message, some lines for each one:
   - what it can do, and who publishes it;
   - where it runs, and why:
     remote: it has an HTTP URL already, on the Internet or on the local network. Recommended then: the agent calls the URL directly, and nothing runs here. A token that does not change stays on this computer: the sandbox gets a placeholder. With OAuth, the sign-in is a file in the sandbox: say that a hostile text can make the agent use it, or send it to an open host.
     host, as a relay to this URL: only if the user wants the OAuth sign-in to stay on this computer. The command is mcp-remote at an exact version, with the URL, in nono. The relay protects the sign-in, not the data: the agent can still use the server.
     isolated (recommended with no URL): in its own small virtual machine. It never sees a file of this computer, it reaches only its hosts, and it gets a placeholder in the place of each secret.
     host: on this computer, with the rights of the user. Say the risk: a text that the agent reads (a web page, an issue) can make it use this server on the files, the sessions and the network of the user. Only for this relay, or for a server that needs something of this computer: it cannot work isolated, and no folder can be shared with it.
   - its image, its hosts (it can send data to them) and its secrets. Never ask for the value of a secret: the user saves it in a file at the end.

3. WHEN THE USER AGREES, run this with the answers of each server, in this order, and do what it prints:

  %s <answers>

  Still missing: %s

  remote:   mcp.<name>.where=remote mcp.<name>.url=<URL> mcp.<name>.hosts=<hosts of the sign-in> mcp.<name>.secrets=<VARIABLE>@<host>
  isolated: mcp.<name>.where=isolated mcp.<name>.image=<image> mcp.<name>.hosts=<host>,<host> mcp.<name>.secrets=<VARIABLE>@<host>
  host:     mcp.<name>.where=host mcp.<name>.command='<command>' mcp.<name>.secrets=<VARIABLE>,<VARIABLE>

The answers:
- image: prefer a small and secure image, with few known vulnerabilities, in this order:
    image:cgr.dev/chainguard/<name>:<version>, if Chainguard has one that the user can pull
    npm:<package>@<version> or pypi:<package>==<version>: la-boiste builds it on Wolfi, the secure base of the sandbox
    image:<reference>:<version>: the official image of the server
  Check that it exists, with an exact version. A program in another form: say that you will build it at the end, on cgr.dev/chainguard/wolfi-base with apk packages, not on Debian or Alpine.
- hosts: names with commas, port 443. none: no network, and then no secrets.
- secrets: none if there is none. Two hosts for one secret: write it two times.
- To add if the documentation asks for it: mcp.<name>.port=<port> (HTTP, not stdio; isolated, it must listen on 0.0.0.0), mcp.<name>.env='NAME=value,NAME=value' (never a secret), and for an isolated server mcp.<name>.command='<command>' (replaces the command of the image, with no shell).
- command, on this computer: limit it with nono, and say to the user what each right gives:
    nono run --silent --workdir <folder of the server> --read <folder of the server> <rights> -- <command>
  - --workdir: with no terminal, nono starts only if its folder is open. Do not use --allow-cwd: it opens the folder of Boistefile.cue
  - files: --read-file <file> or --read <folder>, and --allow <folder> only where it writes. The temporary folder of the system stays open for writing. Never the home folder, ~/.ssh, ~/.aws, ~/.config or the folder of a browser
  - the program: --read <folder> for its runtime (the real folder of node or python, often in a version manager) and for its package
  - npx and uvx download at the start: they need the registry and write in their cache. Prefer a package at an exact version that the user installs in its own folder before the first start, and give them that command
  - network: --allow-domain <host> for each host, or --block-net. A server that talks HTTP: --listen-port <port>
  Look at nono run --help for the options of the installed version. nono is missing: install nothing, give https://nono.sh to the user. With no nono, the server can read all the files of the user: say it.
  --silent hides the errors of nono. Test the rights with no --silent and the runtime only: nono run --workdir <folder> <rights> -- <runtime> --version </dev/null
  Do not start the server yourself.

` + networkFacts + `
`

// networkFacts is what the filter can do. An agent that does not know it tells
// the user that a server of the local network is impossible, or proposes an IP.
const networkFacts = `THE NETWORK OF THE SANDBOX. This is tested: do not say that a host is impossible, and do not replace a name with an IP address.
- Any server can be open by its name, on the Internet, on the local network or behind a VPN. Only this computer cannot.
- Port 443, "<name>:443": true. HTTPS goes through the TLS interception of msb: it reads the name of each request, so another name on the same address stays closed. The server needs a certificate of a public CA. A program with its own list of CAs, or that pins a certificate, fails.
- Another port, "<name>:22": true. There is no interception: strict mode must be off, and it goes off by itself. On such a port, msb checks the address and not the name.
- A name with a private address (10.x, 172.16-31.x, 192.168.x, 100.64-127.x): also allowPrivateDomains: true, next to allowOutbound. Without it, the name does not resolve. The names that no rule opens stay closed.
- An IP address does not make its name resolve, and opens every name behind it (a reverse proxy).
`

func setWhere(s *scaffold.Server, v string) error {
	*s = scaffold.Server{Name: s.Name, Host: v == "host", Remote: v == "remote"}
	if v != "host" && v != "isolated" && v != "remote" {
		return fmt.Errorf("use remote, isolated or host")
	}

	return nil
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

// lookupHost resolves a name on the Host. The tests replace it.
var lookupHost = net.DefaultResolver.LookupHost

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

		addresses, err := lookupHost(ctx, h)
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
func setPort(i int) func(o *onboarding, v string) error {
	return func(o *onboarding, v string) error {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("use a port, from 1 to 65535")
		}

		for j, other := range o.Servers {
			if j != i && other.Port == n {
				return fmt.Errorf("it is the port of the server %s", other.Name)
			}
		}

		return onServer(i, func(s *scaffold.Server, _ string) error {
			s.Port = n

			return nil
		})(o, v)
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

	for item := range strings.SplitSeq(v, ",") {
		name, host, _ := strings.Cut(strings.TrimSpace(item), "@")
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

// secretSteps are what the user does for the secrets of the servers.
func secretSteps(o *onboarding) []string {
	var steps []string

	for _, s := range o.Servers {
		for i, secret := range s.Secrets {
			// A secret is there one time for each host that gets it.
			if slices.ContainsFunc(s.Secrets[:i], func(before scaffold.Secret) bool { return before.Name == secret.Name }) {
				continue
			}

			steps = append(steps, "Save "+secret.Name+", the secret of the MCP server "+s.Name+"."+howToPaste+saveSecret(s.SecretFile(secret), pasteSecret+s.SecretFile(secret)))
		}
	}

	return steps
}

// pasteSecret writes what the user pastes in the file that follows. howToPaste
// is not in the code block: zsh does not take a comment in a pasted command.
const (
	pasteSecret = "cat > "
	howToPaste  = " Run this, paste it, press Enter, then Ctrl-D:\n\n"
)

// saveSecret makes the file that only the user can read, then runs the command
// that fills it. It works in zsh, bash and fish.
func saveSecret(file, command string) string {
	return fence("sh", "mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste\ninstall -m 600 /dev/null "+file+"\n"+command)
}

// mcpCLI is how an agent CLI declares a server, for the user and not for one
// project. In the formats: 1 is the name, 2 the URL. In token: the variable.
type mcpCLI struct{ title, stdio, http, token, signIn string }

// mcpCLIs has the three most used agents only: the leading agent finds the
// commands of the others, see researchServers.
var mcpCLIs = map[string]mcpCLI{
	"claude": {
		"Claude Code", "claude mcp add --scope user %[1]s -- lbguest mcp connect %[1]s", "claude mcp add --transport http --scope user %[1]s %[2]s",
		` --header "Authorization: Bearer $%s"`, "run /mcp in Claude Code. If the browser cannot open the last page, paste its address in Claude Code",
	},
	"codex": {
		"Codex", "codex mcp add %[1]s -- lbguest mcp connect %[1]s", "codex mcp add %[1]s --url %[2]s",
		" --bearer-token-env-var %s", "run codex mcp login <server> --no-browser",
	},
	"gemini": {
		"Gemini CLI", "gemini mcp add --scope user %[1]s lbguest mcp connect %[1]s", "gemini mcp add --scope user --transport http %[1]s %[2]s",
		` --header "Authorization: Bearer $%s"`, "run /mcp auth <server> in Gemini CLI",
	},
}

// declareServers are the steps that tell each agent CLI about the servers.
func declareServers(o *onboarding) []string {
	if len(o.Servers) == 0 {
		return nil
	}

	var steps []string

	for _, agent := range slices.Concat(productNames(o.Agents), o.otherAgents) {
		cli, ok := mcpCLIs[agent]
		if !ok {
			steps = append(steps, "In the sandbox, declare the MCP servers in "+agent+".\n\n"+researchMark(agent)+"\n\n")

			continue
		}

		var lines strings.Builder

		for _, s := range o.Servers {
			lines.WriteString(cli.command(s) + "\n")
		}

		steps = append(steps, "In the sandbox, declare the MCP servers in "+cli.title+". One time only: a rebuild keeps them. If a server asks for a sign-in, "+cli.signIn+".\n\n"+fence("sh", lines.String()))
	}

	return steps
}

func (c mcpCLI) command(s scaffold.Server) string {
	url := addressOf(s)
	if url == "" {
		return fmt.Sprintf(c.stdio, s.Name)
	}

	command := fmt.Sprintf(c.http, s.Name, url)
	if token := tokenVar(s); token != "" {
		command += fmt.Sprintf(c.token, token)
	}

	return command
}

// addressOf is the address of a server in the sandbox, or "" for a stdio server.
func addressOf(s scaffold.Server) string {
	switch {
	case s.Remote:
		return s.URL
	case s.Port != 0:
		return fmt.Sprintf("http://127.0.0.1:%d/mcp", s.Port)
	default:
		return ""
	}
}

// tokenVar is the variable that has the placeholder of the token of a remote
// server. The other servers get their secrets outside the sandbox.
func tokenVar(s scaffold.Server) string {
	if !s.Remote || len(s.Secrets) == 0 {
		return ""
	}

	return s.Secrets[0].Name
}

func researchMark(agent string) string { return "<REPLACE: the commands for " + agent + ">" }

// researchServers makes the leading agent find and write the commands of the
// agents that mcpCLIs does not have, before it shows the steps.
func researchServers(o *onboarding) string {
	agents := slices.DeleteFunc(slices.Concat(productNames(o.Agents), o.otherAgents), func(a string) bool { return mcpCLIs[a].title != "" })
	if len(o.Servers) == 0 || len(agents) == 0 {
		return ""
	}

	var b strings.Builder

	b.WriteString("FIRST, DO THIS RESEARCH, before you show the steps. The steps have a line <REPLACE: ...> for " + strings.Join(agents, ", ") + ". The user must get commands to copy, not an instruction to search.\n" +
		"For EACH of these agents, read its official documentation about MCP servers now. Do not write from memory. Then replace its line with:\n" +
		"- The exact commands, for all the servers below, for the user and not for one project. If the agent has no command for this, a command that writes its configuration file, complete. It must keep what the file has already.\n" +
		"- How to sign in, for a server that needs it. There is no browser in the sandbox.\n" +
		"- The link of the page that you read.\n" +
		"- If the file is not in a folder that a volume of the Boistefile keeps: \"do it again after a rebuild\".\n" +
		"If the documentation says that the agent has no MCP support, or if you do not find it, write this in place of the commands. Do not invent a command.\n\nThe servers:\n")

	for _, s := range o.Servers {
		if url := addressOf(s); url == "" {
			b.WriteString("- " + s.Name + ": stdio, the command is: lbguest mcp connect " + s.Name + "\n")
		} else {
			b.WriteString("- " + s.Name + ": streamable HTTP, " + url)

			if token := tokenVar(s); token != "" {
				b.WriteString(", with the header Authorization: Bearer and the value of the variable " + token)
			}

			b.WriteString("\n")
		}
	}

	return b.String() + "\n"
}

// installReminder is what only the agent knows, from its research: the install
// command of a server on the Host, and the header of a token.
func installReminder(o *onboarding) string {
	var text string

	if slices.ContainsFunc(o.Servers, func(s scaffold.Server) bool { return s.Host }) {
		text = "An MCP server runs on this computer. If its program is not installed there, give its install command, with its exact version, BEFORE the start step. Do not run it yourself.\n\n"
	}

	if slices.ContainsFunc(o.RemoteServers(), func(s scaffold.Server) bool { return len(s.Secrets) > 0 }) {
		text += "The commands send a token as \"Authorization: Bearer\". If the documentation of a server wants another header, change it in the command, and keep the variable.\n\n"
	}

	return text
}
