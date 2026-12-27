package agentic

// Trae CLI (traecli).
//
// The installer is the distribution for China (trae.cn). The download is
// slow from Europe.
trae: #Harness & {
	#harness: "trae"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"curl -fsSL https://trae.cn/trae-cli/install.sh -o /tmp/i.sh && HOME=/opt/trae TRAECLI_INSTALL_DIR=/usr/local/bin sh /tmp/i.sh && rm /tmp/i.sh && chmod -R a+rX /opt/trae"#,
	]
	#registries: {[string]: _|_}

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"trae.cn:443":            true
		"lf-cdn.trae.com.cn:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.trae": #state
			...
		}
		...
	}
}
