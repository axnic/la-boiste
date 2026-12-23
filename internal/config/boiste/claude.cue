package boiste

// Claude Code (claude).
claude: {
	outbounds: ["api.anthropic.com:443", "claude.ai:443", "platform.claude.com:443"]

	// Sign-in, settings and history.
	#use: {
		#state:   _ // a volume for this harness only; do not share it with another harness
		#install: *true | bool // false: an image that is not "mise"
		out: {
			env:    {CLAUDE_CONFIG_DIR: "/home/agent/.claude", ...}
			mounts: {"/home/agent/.claude": #state, ...}
			if #install {image: from: mise: harness: claude: true}
			...
		}
	}
}
