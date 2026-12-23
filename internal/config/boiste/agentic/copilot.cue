package agentic

// GitHub Copilot CLI (copilot).
copilot: {
	// The Copilot API and the GitHub sign-in.
	// https://docs.github.com/en/copilot/reference/allowlist-reference
	outbounds: {"*.githubcopilot.com:443": true, "github.com:443": true, "api.github.com:443": true}

	// config.json (sign-in), session-state and command-history-state in
	// COPILOT_HOME.
	// https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference
	#use: {
		#state:   _
		#install: *true | bool // false: do not add this harness to the "mise" image
		#mise:    {if #install {harness: {copilot: true, ...}}, ...} // the inputs of the "mise" image
		out: {
			env:    {COPILOT_HOME: "/home/agent/.copilot", ...}
			mounts: {"/home/agent/.copilot": #state, ...}
			...
		}
	}
}
