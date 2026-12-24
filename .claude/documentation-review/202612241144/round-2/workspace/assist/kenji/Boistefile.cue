// Python project with uv, worked on by Claude Code. The Gitea token is NOT here:
// the sandbox has no route to the Gitea server (192.168.1.20:3000). Code goes in
// and out with git over SSH, and the Host pushes to Gitea with the token.

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "gitea-python"

volumes: {
	work:   kind: "dir" // the bare repository and the clone of the agent
	claude: kind: "dir" // sign-in and history of Claude Code
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.python.uv.#use &
{
	// Strict mode stays on: no rule of this file opens a port other than 443.
	strict: true

	mounts: "/home/agent/work": volumes.work

	// uv uses the Python of mise and downloads none: a download needs more hosts.
	env: UV_PYTHON_DOWNLOADS: "never"
}
