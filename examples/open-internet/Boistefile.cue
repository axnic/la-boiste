// Open Internet: the sandbox reaches every public address and every name, except
// a few sites that it must not reach. The local network stays closed. This is
// less safe than a list of hosts: the agent can send data to any server that is
// not denied (docs/configuration/network.md). "check" warns about "@public".
//
// In the sandbox, "curl -I https://example.org" works and
// "curl -I https://pastebin.com" fails.

package lb

import (
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/agentic"
)

name: "open-internet"

volumes: {
	work: {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
{
	mounts: "/home/agent/work": volumes.work

	allowOutbound: {
		// The group of every public address. With it, every name resolves.
		"@public": true

		// The local network, said out loud: it is closed with no line too.
		// Write true here to open it (check warns).
		"@private": false

		// A deny wins over "@public" and over every allow rule. "null" erases a
		// rule that a wider level or the library wrote.
		"pastebin.com":    false
		"*.pastebin.com":  false
		"transfer.sh":     false
		"*.ngrok-free.app": false

		// With "@public", the library writes none of the :443 hosts of the
		// harness: the group opens them already. A rule of yours stays.
	}
}
