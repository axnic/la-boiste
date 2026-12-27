package agentic

// Jcode (jcode).
jcode: #Harness & {
	#harness: "jcode"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"curl -fsSL https://jcode.sh/install -o /tmp/i.sh && HOME=/opt/jcode JCODE_INSTALL_DIR=/usr/local/bin bash /tmp/i.sh && rm /tmp/i.sh && chmod -R a+rX /opt/jcode"#,
	]
	#registries: {[string]: _|_}

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"jcode.sh:443":       true
		"api.github.com:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		env: {JCODE_HOME: "/home/agent/.jcode", ...}
		mounts: {
			"/home/agent/.jcode": #state
			...
		}
		...
	}
}
