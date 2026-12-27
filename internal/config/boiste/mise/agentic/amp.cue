package agentic

// Amp (amp).
amp: #Harness & {
	#harness: "amp"
	#npm:     ["@ampcode/cli"]

	// Published by the vendor, not tested on a MicroVM.
	// https://ampcode.com/manual
	outbounds: {
		"ampcode.com:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state:  _ // a volume for this harness only; do not share it with another harness
	#config: _ // a second volume, for the settings

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.local/share/amp": #state
			"/home/agent/.config/amp":      #config
			...
		}
		...
	}
}
