package agentic

// Devin CLI (devin).
//
// The installer also starts "devin setup", which fails in a build (no sign-
// in): the command tests the binary instead.
devin: #Harness & {
	#harness: "devin"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"curl -fsSL https://static.devin.ai/cli/setup.sh -o /tmp/i.sh && { HOME=/opt/devin bash /tmp/i.sh </dev/null || test -x /opt/devin/.local/bin/devin; } && rm /tmp/i.sh && ln -s /opt/devin/.local/bin/devin /usr/local/bin/devin && chmod -R a+rX /opt/devin"#,
	]
	#registries: {[string]: _|_}

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"static.devin.ai:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state:  _ // a volume for this harness only; do not share it with another harness
	#config: _ // a second volume, for the settings

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.local/share/devin": #state
			"/home/agent/.config/devin":      #config
			...
		}
		...
	}
}
