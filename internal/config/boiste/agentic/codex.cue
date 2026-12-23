package agentic

// Codex (codex).
codex: {
	// The API, the sign-in with ChatGPT, and the model stream of a ChatGPT
	// plan (wss://chatgpt.com).
	// https://help.openai.com/en/articles/9247338
	outbounds: {"api.openai.com:443": true, "auth.openai.com:443": true, "chatgpt.com:443": true}

	// auth.json, config.toml and history.jsonl in CODEX_HOME.
	// https://learn.chatgpt.com/docs/config-file/config-advanced
	#use: {
		#state:   _            // a volume for this harness only; do not share it with another harness
		#install: *true | bool // false: an image that is not "mise"
		out: {
			env:    {CODEX_HOME: "/home/agent/.codex", ...}
			mounts: {"/home/agent/.codex": #state, ...}
			if #install {image: from: mise: harness: codex: true}
			...
		}
	}
}
