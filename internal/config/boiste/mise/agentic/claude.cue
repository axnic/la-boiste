package agentic

// Claude Code (claude).
claude: #Harness & {
	#aliases: ["claude-code"]
	#harness: "claude"
	#npm:     ["@anthropic-ai/claude-code"]
	outbounds: {
		"api.anthropic.com:443":   true
		"claude.ai:443":           true
		"platform.claude.com:443": true
	}

	// Sign-in, settings and history.
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox": the state of the harness, its hosts (open;
	// set one to false to close it) and its part of the managed image (see
	// "#Harness").
	#use: {
		env: {CLAUDE_CONFIG_DIR: "/home/agent/.claude", ...}
		mounts: {
			"/home/agent/.claude": #state
			...
		}
		...
	}
}
