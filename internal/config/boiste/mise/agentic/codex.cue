package agentic

// Codex (codex).
codex: #Harness & {
	#aliases: ["codex-cli"]
	#harness: "codex"
	#npm:     ["@openai/codex"]

	// The API, the sign-in with ChatGPT, and the model stream of a ChatGPT
	// plan (wss://chatgpt.com).
	// https://help.openai.com/en/articles/9247338
	outbounds: {
		"api.openai.com:443":  true
		"auth.openai.com:443": true
		"chatgpt.com:443":     true
	}

	// auth.json, config.toml and history.jsonl in CODEX_HOME.
	// https://learn.chatgpt.com/docs/config-file/config-advanced
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox": the state of the harness, its hosts (open;
	// set one to false to close it) and its part of the managed image (see
	// "#Harness").
	#use: {
		env: {CODEX_HOME: "/home/agent/.codex", ...}
		mounts: {
			"/home/agent/.codex": #state
			...
		}
		...
	}
}
