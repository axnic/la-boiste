package agentic

// Antigravity (agy).
antigravity: #Harness & {
	#harness: "antigravity"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"curl -fsSL https://antigravity.google/cli/install.sh -o /tmp/i.sh && HOME=/opt/antigravity bash /tmp/i.sh --dir /usr/local/bin && rm /tmp/i.sh"#,
	]
	#registries: {[string]: _|_}

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"antigravity.google:443":                                            true
		"antigravity-cli-auto-updater-974169037036.us-central1.run.app:443": true
		"storage.googleapis.com:443":                                        true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.gemini/antigravity-cli": #state
			...
		}
		...
	}
}
