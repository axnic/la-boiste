package onboarding

import (
	"fmt"
	"slices"
	"strings"

	"la-boiste/internal/config/scaffold"
)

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

	for _, agent := range slices.Concat(scaffold.ProductNames(o.Agents), o.otherAgents) {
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
	agents := slices.DeleteFunc(slices.Concat(scaffold.ProductNames(o.Agents), o.otherAgents), func(a string) bool { return mcpCLIs[a].title != "" })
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
