package agentic

// Crush (crush).
//
// Crush uses the provider that you select. Add the outbounds of that
// provider.
crush: #Harness & {
	#harness: "crush"
	#npm:     ["@charmland/crush"]

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state:  _ // a volume for this harness only; do not share it with another harness
	#config: _ // a second volume, for the settings

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.local/share/crush": #state
			"/home/agent/.config/crush":      #config
			...
		}
		...
	}
}
