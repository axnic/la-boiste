// Git over SSH: GitHub, and a self-hosted forge that the library does not know.

package lb

import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "ssh-forge"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work: kind:   "dir"
	claude: kind: "dir"
}

// --- Sandbox -----------------------------------------------------------------

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &

	// "#ssh: true" adds "github.com:22" and the host key of GitHub. A rule on
	// port 22 turns strict mode off for the whole sandbox.
	(scm.github & {#ssh: true}).#use &
{
	#mise: {
		packages: {"openssh-keygen": true}

		// The host key of a forge that no product knows. "auto": the CLI reads
		// it once and records it in Boistefile.lock.
		knownHosts: "git.corp.example.com": "auto"

		// The public key of the agent. The private key stays on the Host, in the
		// SSH agent: the sandbox can sign and authenticate with this key only.
		git: {name: "Me", email: "me@example.org", sign: from: file: "~/.ssh/id_ed25519.pub"}
	}

	mounts: "/home/agent/work": volumes.work

	// A self-hosted forge has no product: open SSH (22) and HTTPS (443) by hand.
	allowOutbound: (boiste.#OnPorts & {#ports: [22, 443], #hosts: ["git.corp.example.com"]}).out

	// "false" closes a host that a product opened. Here: no GitHub API, git only.
	allowOutbound: "api.github.com:443": false
}
