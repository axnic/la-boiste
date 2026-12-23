package agentic

// goose (goose). No outbounds: goose uses the provider that you select. Add
// the outbounds of that provider.
goose: {
	// Two volumes, so that the data and the settings stay in different
	// folders. "#state" keeps the data (sessions.db, logs), "#config" keeps
	// the settings (config.yaml) and secrets.yaml.
	// https://goose-docs.ai/docs/guides/config-files
	// https://goose-docs.ai/docs/guides/sessions/session-management
	// No host is opened: goose uses the provider that you select.
	outbounds: {}

	#state: _ // a volume for this harness only; do not share it with another harness
	#config: _ // a second volume, for the settings

	// false: do not add this harness to the managed image (the "mise" package).
	#install: *true | bool

	// The result to unify into "sandbox": the state of the harness, its hosts (open;
	// set one to false to close it) and its part of the managed image.
	#use: {
		mounts: {
			"/home/agent/.local/share/goose": #state
			"/home/agent/.config/goose": #config
			...
		}
		allowOutbound: {for h, _ in outbounds {(h): *true | bool}, ...}
		if #install {#mise: {harness: {goose: true, ...}, ...}}
		...
	}
}
