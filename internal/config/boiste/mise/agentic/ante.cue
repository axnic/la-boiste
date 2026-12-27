package agentic

// Ante (ante).
ante: #Harness & {
	#harness: "ante"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"curl -fsSL https://download.ante.run/install.sh -o /tmp/i.sh && HOME=/opt/ante ANTE_INSTALL_DIR=/usr/local/bin bash /tmp/i.sh && rm /tmp/i.sh"#,
	]
	#registries: {[string]: _|_}

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"download.ante.run:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.ante": #state
			...
		}
		...
	}
}
