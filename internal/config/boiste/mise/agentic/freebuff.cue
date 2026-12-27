package agentic

// Freebuff (freebuff).
//
// The npm package is a launcher: the first run downloads the binary from
// codebuff.com.
freebuff: #Harness & {
	#harness: "freebuff"
	#npm:     ["freebuff"]

	// Seen at the first run in a container, not tested on a MicroVM.
	outbounds: {
		"codebuff.com:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.config/manicode": #state
			...
		}
		...
	}
}
