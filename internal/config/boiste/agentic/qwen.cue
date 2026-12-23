package agentic

// Qwen Code (qwen).
qwen: {
	// The Qwen sign-in and the DashScope API. The API host of the Qwen OAuth
	// plan is not in the documentation: it is not listed.
	// https://qwenlm.github.io/qwen-code-docs/en/users/configuration/auth/
	outbounds: {"chat.qwen.ai:443": true, "dashscope.aliyuncs.com:443": true}

	// settings.json and the session backups in ~/.qwen. The documentation
	// does not give the file of the sign-in.
	// https://qwenlm.github.io/qwen-code-docs/en/users/configuration/settings/
	#state: _ // a volume for this harness only; do not share it with another harness

	// false: do not add this harness to the managed image (the "mise" package).
	#install: *true | bool

	// The result to unify into "sandbox": the state of the harness, its hosts (open;
	// set one to false to close it) and its part of the managed image.
	#use: {
		mounts: {
			"/home/agent/.qwen": #state
			...
		}
		allowOutbound: {for h, _ in outbounds {(h): *true | bool}, ...}
		if #install {#mise: {harness: {qwen: true, ...}, ...}}
		...
	}
}
