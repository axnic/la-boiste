// Python client: Claude Code and Codex on a private repository of a client,
// with an API key that the agent uses and cannot read (unless the API sends
// the header back).
//
// Save the token and the key in the two files of "secrets" before "start".
// In the sandbox, "echo $GH_TOKEN" prints LB_PH_GH_TOKEN. Tell git to send it
// (docs/tutorials/private-repository.md), clone, then run "uv sync".
// The token limits the repository, not the branch (docs/security/limits.md).

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

// One file for each client: change the name, the volumes, the hosts, the git
// identity and the files of the secrets (a token of one client must not go to another).
name: "acme"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work: {kind: "dir"}
	claude: {kind: "dir"}
	codex: {kind: "dir"}
}

// --- Sandbox -----------------------------------------------------------------

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &
	scm.github.#use &

	// Python and uv: opens pypi.org and files.pythonhosted.org.
	lang.python.uv.#use &
{
	// Strict mode stays on: "check" lists each rule that would need it off. For a
	// database on another port, remove this line.
	strict: true

	secrets: {
		// A fine-grained token of the client repository. git sends it to github.com only.
		GH_TOKEN: {
			from: file:                "~/.config/acme/github-token"
			sendTo: "github.com": true
		}

		// The agent calls the API with the placeholder. It does not read the key,
		// unless the API sends the header back.
		ACME_API_KEY: {
			from: file:                         "~/.config/acme/api-key"
			sendTo: "api.client-example.com": true
		}
	}

	mounts: "/home/agent/work": volumes.work

	// The identity of the commits of the agent.
	#mise: git: {name: "Your Name", email: "you@example.com"}

	// uv uses the Python of mise and downloads none: a download needs more hosts.
	env: UV_PYTHON_DOWNLOADS: "never"

	// A server in "sendTo" must also be open. Port 443 keeps strict mode on.
	allowOutbound: {
		"api.client-example.com:443": true
		// git over HTTPS needs github.com only.
		"api.github.com:443": false
	}
}
