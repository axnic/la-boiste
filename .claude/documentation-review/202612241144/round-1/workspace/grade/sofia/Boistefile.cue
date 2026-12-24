// Client "acme": Claude Code and Codex on one private GitHub repository,
// Python with uv from PyPI, and one API key that the agent can use but not read.
// Change the name, the file paths and the host of the API only.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "acme"

volumes: {
	work:   {kind: "dir"} // the clone of the client repository
	claude: {kind: "dir"} // sign-in of Claude Code
	codex:  {kind: "dir"} // sign-in of Codex
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &
	scm.github.#use & // HTTPS only: github.com:443 and api.github.com:443 (api closed below)
	lang.python.uv.#use & // PyPI: pypi.org and files.pythonhosted.org
{
	strict: true // a rule that needs strict mode off fails at check

	secrets: {
		// Fine-grained token, one repository, Contents read and write. The sandbox holds a placeholder.
		GH_TOKEN: {
			from: file:   "~/.config/acme/github-token"
			sendTo: "github.com": true
		}
		// The agent calls the client API with the placeholder. The real value goes to this host only.
		ACME_API_KEY: {
			from: file:   "~/.config/acme/api-key"
			sendTo: "api.client-example.com": true
		}
	}

	// uv must use the Python of the image and never download one from GitHub.
	env: UV_PYTHON_DOWNLOADS: "never"

	mounts: "/home/agent/work": volumes.work

	allowOutbound: {
		"api.client-example.com:443": true // the client API, the only host of ACME_API_KEY
		"api.github.com:443":         false // not needed for git over HTTPS: closed
	}
}
