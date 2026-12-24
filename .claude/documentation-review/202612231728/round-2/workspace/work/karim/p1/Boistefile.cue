package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "claude-github"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work
	image: from: mise: git: {name: "Your Name", email: "you@example.com"}
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		(boiste.#OnPort & {#port: 443, #hosts: ["github.com", "api.github.com"]}).out,
	])
	secrets: GH_TOKEN: {from: file: "./gh-token", sendTo: ["github.com"]}
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}
