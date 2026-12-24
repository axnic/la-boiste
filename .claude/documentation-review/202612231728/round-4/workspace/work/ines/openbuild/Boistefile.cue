package lb

import (
	"la-boiste.dev/boiste"
)

name: "openbuild"

volumes: {
	work:   {kind: "dir"}
	claude: {kind: "dir"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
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
