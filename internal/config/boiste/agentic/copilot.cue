package agentic

// GitHub Copilot CLI (copilot).
copilot: {
	// The Copilot API and the GitHub sign-in.
	// https://docs.github.com/en/copilot/reference/allowlist-reference
	outbounds: {"*.githubcopilot.com:443": true, "github.com:443": true, "api.github.com:443": true}

	// config.json (sign-in), session-state and command-history-state in
	// COPILOT_HOME.
	// https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference
	#state: _ // a volume for this harness only; do not share it with another harness

	// false: do not add this harness to the managed image (the "mise" package).
	#install: *true | bool

	// The result to unify into "sandbox": the state of the harness, its hosts (open;
	// set one to false to close it) and its part of the managed image.
	#use: {
		env: {COPILOT_HOME: "/home/agent/.copilot", ...}
		mounts: {
			"/home/agent/.copilot": #state
			...
		}
		allowOutbound: {for h, _ in outbounds {(h): *true | bool}, ...}
		if #install {#mise: {harness: {copilot: true, ...}, ...}}
		...
	}
}
