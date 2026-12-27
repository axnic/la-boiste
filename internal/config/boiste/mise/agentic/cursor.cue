package agentic

// Cursor CLI (cursor-agent).
cursor: #Harness & {
	#harness: "cursor"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"curl -fsSL https://cursor.com/install -o /tmp/i.sh && HOME=/opt/cursor bash /tmp/i.sh && rm /tmp/i.sh && ln -s /opt/cursor/.local/bin/cursor-agent /usr/local/bin/cursor-agent"#,
	]
	#registries: {[string]: _|_}

	// Published by the vendor, not tested on a MicroVM.
	// https://cursor.com/docs/enterprise/network-configuration
	outbounds: {
		"*.cursor.sh:443":  true
		"cursor.com:443":   true
		"*.cursor.com:443": true
	}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"cursor.com:443":           true
		"downloads.cursor.com:443": true
		"api2.cursor.sh:443":       true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state:  _ // a volume for this harness only; do not share it with another harness
	#config: _ // a second volume, for the settings

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.cursor":        #state
			"/home/agent/.config/cursor": #config
			...
		}
		...
	}
}
