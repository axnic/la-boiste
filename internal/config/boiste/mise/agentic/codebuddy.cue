package agentic

// CodeBuddy (codebuddy).
codebuddy: #Harness & {
	#harness: "codebuddy"
	#npm:     ["@tencent-ai/codebuddy-code"]

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		env: {CODEBUDDY_CONFIG_DIR: "/home/agent/.codebuddy", ...}
		mounts: {
			"/home/agent/.codebuddy": #state
			...
		}
		...
	}
}
