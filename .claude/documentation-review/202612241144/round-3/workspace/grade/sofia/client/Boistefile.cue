// Claude Code and Codex on one private client repository, with Python and uv
// from PyPI, and one API key for api.client-example.com.
//
// Narrowest set: only the hosts of each product, the client API on port 443,
// strict mode on, no container engine, no SSH, no MCP server, no signing key.
// Replace the placeholder name and e-mail before "start".

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "client"

// Disk volumes: not folders of the Host (a "dir" volume is one, see
// docs/sandbox/secrets.md#sign-in-of-an-agent-cli). One environment per client.
volumes: {
	work:   {kind: "disk", size: "10G"}
	claude: {kind: "disk", size: "1G"}
	codex:  {kind: "disk", size: "1G"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &
	scm.github.#use &
	lang.python.uv.#use &
{
	// A rule on a port other than 443 turns strict mode off: refuse it instead.
	strict: true

	// The git identity of the commits. Replace the placeholders.
	#mise: git: {name: "Your Name", email: "you@example.com"}

	mounts: "/home/agent/work": volumes.work

	secrets: {
		// Fine-grained token of the client repository only (Contents: read and write).
		// git sends it to github.com only, in the Basic header.
		GH_TOKEN: {
			from: file: "~/.config/client/github-token"
			sendTo: "github.com": true
		}

		// The agent calls the client API with the placeholder. The real key goes
		// into the headers of requests to api.client-example.com only.
		CLIENT_API_KEY: {
			from: file: "~/.config/client/api-key"
			sendTo: "api.client-example.com": true
		}
	}

	// uv uses the Python of mise and downloads none (a download needs more hosts).
	env: UV_PYTHON_DOWNLOADS: "never"

	allowOutbound: {
		// gh (the GitHub CLI) is not needed: git uses github.com only.
		"api.github.com:443": false

		// The client API. The secret above must reach this host, so it is open.
		"api.client-example.com:443": true
	}
}
