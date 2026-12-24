package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "audit-mcp"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
	mounts: "/home/agent/work": volumes.work
	strict:        true
	allowOutbound: ["api.anthropic.com:443"]
	secrets: ANTHROPIC_API_KEY: {
		from: file: "$TMPDIR/lb-documentation-review/202612231728/round-4/work/ines/fake-api-key"
		sendTo: ["api.anthropic.com"]
	}
}

toolset: mcp: servers: github: {
	transport:     "stdio"
	image: from:   "ghcr.io/github/github-mcp-server:v0.20.1"
	strict:        true
	allowOutbound: ["api.github.com:443"]
	secrets: GITHUB_PERSONAL_ACCESS_TOKEN: {
		from: file: "$TMPDIR/lb-documentation-review/202612231728/round-4/work/ines/fake-api-key"
		sendTo: ["api.github.com"]
	}
}
