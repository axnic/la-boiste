import (
	"list"
	"la-boiste.dev/boiste"
)

name: "two"
volumes: {
	claude: {kind: "dir"}
	codex:  {kind: "dir"}
}
sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	(boiste.codex.#use & {#state: volumes.codex}).out
	allowOutbound: list.Concat([boiste.claude.outbounds, boiste.codex.outbounds])
}
