package agentic

// Droid (Factory) (droid).
droid: #Harness & {
	#harness: "droid"
	#npm:     ["droid"]

	// Published by the vendor, not tested on a MicroVM.
	// https://docs.factory.ai/enterprise/network-and-deployment
	outbounds: {
		"api.factory.ai:443": true
		"api.workos.com:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.factory": #state
			...
		}
		...
	}
}
