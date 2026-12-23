package agentic

// OpenCode (opencode).
opencode: {
	// The OpenCode Console endpoints. A provider of your own needs its own
	// hosts, for example agentic.claude.outbounds.
	// https://opencode.ai/docs/zen/
	outbounds: {"opencode.ai:443": true}

	// Two volumes, so that the data and the settings stay in different
	// folders. "#state" keeps the data (database, logs), "#config" keeps the
	// settings (opencode.json). The documentation does not give the file of
	// the sign-in.
	// https://opencode.ai/docs/troubleshooting/
	// https://opencode.ai/docs/config/
	#state: _ // a volume for this harness only; do not share it with another harness
	#config: _ // a second volume, for the settings

	// false: do not add this harness to the managed image (the "mise" package).
	#install: *true | bool

	// The result to unify into "sandbox": the state of the harness, its hosts (open;
	// set one to false to close it) and its part of the managed image.
	#use: {
		mounts: {
			"/home/agent/.local/share/opencode": #state
			"/home/agent/.config/opencode": #config
			...
		}
		allowOutbound: {for h, _ in outbounds {(h): *true | bool}, ...}
		if #install {#mise: {harness: {opencode: true, ...}, ...}}
		...
	}
}
