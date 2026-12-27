package agentic

// OpenCode 2 (beta) (opencode2).
//
// It uses the folders of OpenCode: do not select "opencode" and "opencode2"
// with different volumes.
opencode2: #Harness & {
	#harness: "opencode2"
	#npm:     ["@opencode-ai/cli"]

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state:  _ // a volume for this harness only; do not share it with another harness
	#config: _ // a second volume, for the settings

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.local/share/opencode": #state
			"/home/agent/.config/opencode":      #config
			...
		}
		...
	}
}
