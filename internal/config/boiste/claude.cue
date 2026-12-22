package boiste

// Claude Code (claude).
claude: {
	outbounds: ["api.anthropic.com:443", "claude.ai:443", "platform.claude.com:443"]

	// Sign-in, settings and history.
	#use: {
		#state: _
		out: {
			env:    {CLAUDE_CONFIG_DIR: "/home/agent/.claude", ...}
			mounts: {"/home/agent/.claude": #state, ...}
			...
		}
	}
}
