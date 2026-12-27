package agentic

// Grok Build (grok).
grok: #Harness & {
	#harness: "grok"
	#npm:     ["@xai-official/grok"]

	// Published by the vendor, not tested on a MicroVM.
	// https://cursor.com/docs/enterprise/network-configuration
	outbounds: {
		"cli-chat-proxy.grok.com:443": true
		"auth.x.ai:443":               true
		"api.x.ai:443":                true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		env: {GROK_HOME: "/home/agent/.grok", ...}
		mounts: {
			"/home/agent/.grok": #state
			...
		}
		...
	}
}
