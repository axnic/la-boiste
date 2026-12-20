// Spec of T11: every harness of the catalog, outside mise. jq is a witness:
// mise must list it, so a check of mise ls that lists nothing cannot pass.
image: managed: {
	shell: "zsh"
	tools: jq: "1.7.1"
	harness: {
		claude:   "latest"
		codex:    "latest"
		gemini:   "latest"
		opencode: "latest"
		copilot:  "latest"
		goose:    "latest"
		qwen:     "latest"
		auggie:   "latest"
	}
}
