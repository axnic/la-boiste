package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "tut"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work
	allowOutbound: list.Concat([boiste.claude.outbounds, ["github.com:443", "api.github.com:443"]])
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
	image: from: mise: {
		harness: {claude: true}
		dotfiles: {repository: "https://github.com/yann/my-dotfiles", ref: "main"}
	}
}
