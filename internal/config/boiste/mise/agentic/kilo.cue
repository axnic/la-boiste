package agentic

// Kilo Code (kilo).
kilo: #Harness & {
	#harness: "kilo"
	#npm:     ["@kilocode/cli"]

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state:  _ // a volume for this harness only; do not share it with another harness
	#config: _ // a second volume, for the settings

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.local/share/kilo": #state
			"/home/agent/.config/kilo":      #config
			...
		}
		...
	}
}
