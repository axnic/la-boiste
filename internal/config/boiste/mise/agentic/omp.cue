package agentic

// OMP (omp).
//
// OMP uses the provider that you select. Add the outbounds of that provider.
omp: #Harness & {
	#harness: "omp"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"apk add --no-cache bun && BUN_INSTALL=/opt/bun bun install -g @oh-my-pi/pi-coding-agent && ln -s /opt/bun/bin/omp /usr/local/bin/omp"#,
	]
	#registries: {[string]: _|_}

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"registry.npmjs.org:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.omp": #state
			...
		}
		...
	}
}
