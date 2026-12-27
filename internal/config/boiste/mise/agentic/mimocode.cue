package agentic

// MiMo Code (mimo).
mimocode: #Harness & {
	#harness: "mimocode"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"curl -fsSL https://mimo.xiaomi.com/install -o /tmp/i.sh && HOME=/opt/mimocode bash /tmp/i.sh && rm /tmp/i.sh && ln -s /opt/mimocode/.mimocode/bin/mimo /usr/local/bin/mimo && chmod -R a+rX /opt/mimocode"#,
	]
	#registries: {[string]: _|_}

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"mimo.xiaomi.com:443":           true
		"mimocode.cnbj1.mi-fds.com:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state:  _ // a volume for this harness only; do not share it with another harness
	#config: _ // a second volume, for the settings

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.local/share/mimocode": #state
			"/home/agent/.config/mimocode":      #config
			...
		}
		...
	}
}
