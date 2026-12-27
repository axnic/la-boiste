package agentic

// Muse Code (muse).
muse: #Harness & {
	#harness: "muse"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"curl -fsSL https://dev.meta.ai/install.sh -o /tmp/i.sh && HOME=/opt/muse MUSE_INSTALL_DIR=/usr/local/bin bash /tmp/i.sh && rm /tmp/i.sh"#,
	]
	#registries: {[string]: _|_}

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"dev.meta.ai:443":            true
		"api.meta.ai:443":            true
		"lookaside.facebook.com:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		env: {MUSE_NO_AUTO_UPDATE: "1", ...}
		mounts: {
			"/home/agent/.config/muse": #state
			...
		}
		...
	}
}
