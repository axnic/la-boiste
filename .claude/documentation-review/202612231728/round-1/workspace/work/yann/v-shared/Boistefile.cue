package lb
import (
	"list"
	"la-boiste.dev/boiste"
)
name: "shared"
volumes: {work: {kind: "dir"}, agents: {kind: "dir"}}
sandbox: {
	(boiste.claude.#use & {#state: volumes.agents}).out
	(boiste.codex.#use & {#state: volumes.agents}).out
	mounts: "/home/agent/work": volumes.work
	allowOutbound: list.Concat([boiste.claude.outbounds, boiste.codex.outbounds])
}
