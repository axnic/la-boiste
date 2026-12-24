package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

name: "pydb"
volumes: {work: {kind: "dir"}, claude: {kind: "dir"}}
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	scm.github.#use &
	lang.python.uv.#use &
{
	strict: true
	mounts: "/home/agent/work": volumes.work
	allowOutbound: "203.0.113.10:5432": true
	secrets: GH_TOKEN: {from: file: "./gh-token", sendTo: "github.com": true}
	env: PGPASSWORD: from: file: "./db-password"
}
