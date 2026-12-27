package agentic

// Kiro CLI (kiro-cli).
kiro: #Harness & {
	#harness: "kiro"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"mkdir -p /opt/kiro && curl -fsSL https://cli.kiro.dev/install -o /tmp/i.sh && HOME=/opt/kiro bash /tmp/i.sh --no-modify-path && rm /tmp/i.sh && ln -s /opt/kiro/.local/bin/kiro-cli* /usr/local/bin/ && chmod -R a+rX /opt/kiro"#,
	]
	#registries: {[string]: _|_}

	// Published by the vendor, not tested on a MicroVM.
	// https://kiro.dev/docs/privacy-and-security/firewalls/
	outbounds: {
		"app.kiro.dev:443":                         true
		"cli.kiro.dev:443":                         true
		"prod.us-east-1.auth.desktop.kiro.dev:443": true
		"q.us-east-1.amazonaws.com:443":            true
		"q.eu-central-1.amazonaws.com:443":         true
		"runtime.us-east-1.kiro.dev:443":           true
		"runtime.eu-central-1.kiro.dev:443":        true
		"management.us-east-1.kiro.dev:443":        true
		"management.eu-central-1.kiro.dev:443":     true
	}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"cli.kiro.dev:443":               true
		"prod.download.cli.kiro.dev:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state:  _ // a volume for this harness only; do not share it with another harness
	#config: _ // a second volume, for the settings

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.local/share/kiro-cli": #state
			"/home/agent/.kiro":                 #config
			...
		}
		...
	}
}
