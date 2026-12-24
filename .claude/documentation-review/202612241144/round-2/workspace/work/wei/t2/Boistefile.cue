package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise/scm"
)

name: "quickstart"

volumes: {
	work: kind:   "dir" // your clones
	claude: kind: "dir" // sign-in and history of Claude Code
	gomod: {kind: "disk", size: "10G"} // Go module cache
}

sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
	lang.go.#use &
	(scm.github & {#ssh: true}).#use &
{
	#mise: tools: "golangci-lint": "latest"
	mounts: {
		"/home/agent/work":       volumes.work
		"/home/agent/go/pkg/mod": volumes.gomod
	}
}
