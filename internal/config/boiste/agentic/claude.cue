package agentic

// Claude Code (claude).
claude: {
	outbounds: {"api.anthropic.com:443": true, "claude.ai:443": true, "platform.claude.com:443": true}

	// Sign-in, settings and history.
	#state: _ // a volume for this harness only; do not share it with another harness

	// false: do not add this harness to the managed image (the "mise" package).
	#install: *true | bool

	// The result to unify into "sandbox": the state of the harness, its hosts (open;
	// set one to false to close it) and its part of the managed image.
	#use: {
		env: {CLAUDE_CONFIG_DIR: "/home/agent/.claude", ...}
		mounts: {
			"/home/agent/.claude": #state
			...
		}
		allowOutbound: {for h, _ in outbounds {(h): *true | bool}, ...}
		if #install {#mise: {harness: {claude: true, ...}, ...}}
		...
	}
}
