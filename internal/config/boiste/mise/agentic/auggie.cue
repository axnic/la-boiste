package agentic

import "la-boiste.dev/boiste/mise/hosts"

// Auggie (auggie, Augment Code). The hosts of its service are not known: no
// host is opened. Add the hosts that you use.
auggie: #Harness & {
	#harness:  "auggie"
	#npm:      ["@augmentcode/auggie"]
	outbounds: hosts.agentic.auggie

	// The sign-in and the settings in ~/.augment (the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox": the state of the harness and its part
	// of the managed image (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.augment": #state
			...
		}
		...
	}
}
