package boiste

// Helpers for the harness catalog: the hosts of each harness and the mounts
// that keep its sign-in, its settings and its history after a rebuild.
// The paths and the hosts come from the documentation of each harness. They
// are not tested in a sandbox.

// --- Known destinations ------------------------------------------------------

outbounds: {
	// Claude Code (claude).
	Anthropic: ["api.anthropic.com:443", "claude.ai:443", "platform.claude.com:443"]

	// Codex (codex). The API, the sign-in with ChatGPT, and the model stream
	// of a ChatGPT plan (wss://chatgpt.com).
	// https://help.openai.com/en/articles/9247338
	OpenAI: ["api.openai.com:443", "auth.openai.com:443", "chatgpt.com:443"]

	// Gemini CLI (gemini). The Gemini API (API key), Gemini Code Assist (sign-in
	// with Google) and the Google token endpoint. The Google sign-in page opens
	// in the browser of the Host.
	// https://aistudio.google.com/api-reference
	// https://developers.google.com/gemini-code-assist/docs/network-access
	Google: ["generativelanguage.googleapis.com:443", "cloudcode-pa.googleapis.com:443", "oauth2.googleapis.com:443"]

	// GitHub Copilot CLI (copilot). The Copilot API and the GitHub sign-in.
	// https://docs.github.com/en/copilot/reference/allowlist-reference
	GitHubCopilot: ["*.githubcopilot.com:443", "github.com:443", "api.github.com:443"]

	// Qwen Code (qwen). The Qwen sign-in and the DashScope API. The API host
	// of the Qwen OAuth plan is not in the documentation: it is not listed.
	// https://qwenlm.github.io/qwen-code-docs/en/users/configuration/auth/
	Qwen: ["chat.qwen.ai:443", "dashscope.aliyuncs.com:443"]

	// OpenCode (opencode). The OpenCode Console endpoints. A provider of your
	// own needs its own hosts, for example Anthropic.
	// https://opencode.ai/docs/zen/
	OpenCode: ["opencode.ai:443"]

	// Auggie and goose have no entry. The API host of Augment is not in its
	// documentation (one host per tenant). goose uses the provider that you
	// select: add the entry of that provider.
}

// --- Agents ------------------------------------------------------------------

// Each helper goes in "sandbox". Add the outbounds entry of the harness to
// "allowOutbound". Each helper has its own parameter name, so that one
// sandbox can embed several helpers.
//
//	sandbox: {
//		boiste.#ClaudeCode & {#volume: volumes.claude}
//		boiste.#Codex & {#codex: volumes.codex}
//		...
//	}

// Claude Code: sign-in, settings and history.
#ClaudeCode: {
	#volume: _
	env:     {CLAUDE_CONFIG_DIR: "/home/agent/.claude", ...}
	mounts:  {"/home/agent/.claude": #volume, ...}
	...
}

// Codex: auth.json, config.toml and history.jsonl in CODEX_HOME.
// https://learn.chatgpt.com/docs/config-file/config-advanced
#Codex: {
	#codex: _
	env:    {CODEX_HOME: "/home/agent/.codex", ...}
	mounts: {"/home/agent/.codex": #codex, ...}
	...
}

// Gemini CLI: settings.json, the Google sign-in and the history in ~/.gemini.
// https://geminicli.com/docs/reference/configuration
#GeminiCLI: {
	#gemini: _
	mounts:  {"/home/agent/.gemini": #gemini, ...}
	...
}

// GitHub Copilot CLI: config.json (sign-in), session-state and
// command-history-state in COPILOT_HOME.
// https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference
#CopilotCLI: {
	#copilot: _
	env:      {COPILOT_HOME: "/home/agent/.copilot", ...}
	mounts:   {"/home/agent/.copilot": #copilot, ...}
	...
}

// Qwen Code: settings.json and the session backups in ~/.qwen. The
// documentation does not give the file of the sign-in.
// https://qwenlm.github.io/qwen-code-docs/en/users/configuration/settings/
#QwenCode: {
	#qwen:  _
	mounts: {"/home/agent/.qwen": #qwen, ...}
	...
}

// Auggie: settings.json and the user rules in ~/.augment. The documentation
// does not give the file of the sign-in; a report of a third party gives
// ~/.augment/session.json.
// https://docs.augmentcode.com/llms-full.txt
#Auggie: {
	#auggie: _
	mounts:  {"/home/agent/.augment": #auggie, ...}
	...
}

// OpenCode: two volumes. "#opencode" keeps the data (database, logs),
// "#opencodeConfig" keeps the settings (opencode.json). The documentation
// does not give the file of the sign-in.
// https://opencode.ai/docs/troubleshooting/
// https://opencode.ai/docs/config/
#OpenCode: {
	#opencode:       _
	#opencodeConfig: _
	mounts: {
		"/home/agent/.local/share/opencode": #opencode
		"/home/agent/.config/opencode":      #opencodeConfig
		...
	}
	...
}

// goose: two volumes. "#goose" keeps the data (sessions.db, logs),
// "#gooseConfig" keeps the settings (config.yaml) and secrets.yaml.
// https://goose-docs.ai/docs/guides/config-files
// https://goose-docs.ai/docs/guides/sessions/session-management
#Goose: {
	#goose:       _
	#gooseConfig: _
	mounts: {
		"/home/agent/.local/share/goose": #goose
		"/home/agent/.config/goose":      #gooseConfig
		...
	}
	...
}
