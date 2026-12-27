package agentic

// OpenClaw (openclaw).
//
// OpenClaw uses the provider that you select. Add the outbounds of that
// provider. With the Node.js of the image (24.22.3, 2026-12-27), it shows a
// security warning.
openclaw: #Harness & {
	#harness: "openclaw"
	#npm:     ["openclaw"]

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.openclaw": #state
			...
		}
		...
	}
}
