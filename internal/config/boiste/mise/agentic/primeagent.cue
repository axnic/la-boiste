package agentic

// Prime Agent (prime-agent).
primeagent: #Harness & {
	#harness: "primeagent"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"apk add --no-cache posix-libc-utils && curl -fsSL https://app.primeintellect.ai/prime-agent/install.sh -o /tmp/i.sh && HOME=/opt/prime sh /tmp/i.sh && rm /tmp/i.sh && printf '%s\n' '#!/bin/sh' 'exec /opt/prime/.local/bin/prime-agent "$@"' > /usr/local/bin/prime-agent && chmod 755 /usr/local/bin/prime-agent && chmod -R a+rX /opt/prime"#,
	]
	#registries: {[string]: _|_}

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"app.primeintellect.ai:443":                       true
		"pub-728493de92a943e2a9b2d17b4719f318.r2.dev:443": true
		"astral.sh:443":                                   true
		"pypi.org:443":                                    true
		"files.pythonhosted.org:443":                      true
		"releases.astral.sh:443":                          true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.prime/agent": #state
			...
		}
		...
	}
}
