package lb
import ("list", "la-boiste.dev/boiste")
name: "probe"
volumes: claude: {kind: "dir"}
sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
	allowOutbound: list.Concat([boiste.claude.outbounds, ["pypi.org"]])
}
