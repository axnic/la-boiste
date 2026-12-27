package agentic

// Qoder CLI (qodercli).
qoder: #Harness & {
	#harness: "qoder"
	#npm:     ["@qoder-ai/qodercli"]

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"center.qoder.sh:443":                       true
		"qoder-ide.oss-accelerate.aliyuncs.com:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.qoder": #state
			...
		}
		...
	}
}
