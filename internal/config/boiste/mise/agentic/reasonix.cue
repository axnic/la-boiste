package agentic

// Reasonix (reasonix).
reasonix: #Harness & {
	#harness: "reasonix"
	#npm:     ["reasonix"]

	// Published by the vendor, not tested on a MicroVM.
	// https://api-docs.deepseek.com/
	outbounds: {
		"api.deepseek.com:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.reasonix": #state
			...
		}
		...
	}
}
