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

// Each helper is a function: give it a volume in "#volume" and embed its "out"
// in "sandbox". "out" holds the variables ("env") and the mounts ("mounts") of
// the harness. The outputs of several helpers merge. Add the outbounds entry of
// the harness to "allowOutbound".
//
//	sandbox: {
//		(boiste.#ClaudeCode & {#volume: volumes.claude}).out
//		(boiste.#Codex & {#volume: volumes.codex}).out
//		...
//	}

// Claude Code: sign-in, settings and history.
#ClaudeCode: {
	#volume: _
	out: {
		env:    {CLAUDE_CONFIG_DIR: "/home/agent/.claude", ...}
		mounts: {"/home/agent/.claude": #volume, ...}
		...
	}
}

// Codex: auth.json, config.toml and history.jsonl in CODEX_HOME.
// https://learn.chatgpt.com/docs/config-file/config-advanced
#Codex: {
	#volume: _
	out: {
		env:    {CODEX_HOME: "/home/agent/.codex", ...}
		mounts: {"/home/agent/.codex": #volume, ...}
		...
	}
}

// Gemini CLI: settings.json, the Google sign-in and the history in ~/.gemini.
// https://geminicli.com/docs/reference/configuration
#GeminiCLI: {
	#volume: _
	out: {
		mounts: {"/home/agent/.gemini": #volume, ...}
		...
	}
}

// GitHub Copilot CLI: config.json (sign-in), session-state and
// command-history-state in COPILOT_HOME.
// https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference
#CopilotCLI: {
	#volume: _
	out: {
		env:    {COPILOT_HOME: "/home/agent/.copilot", ...}
		mounts: {"/home/agent/.copilot": #volume, ...}
		...
	}
}

// Qwen Code: settings.json and the session backups in ~/.qwen. The
// documentation does not give the file of the sign-in.
// https://qwenlm.github.io/qwen-code-docs/en/users/configuration/settings/
#QwenCode: {
	#volume: _
	out: {
		mounts: {"/home/agent/.qwen": #volume, ...}
		...
	}
}

// Auggie: settings.json and the user rules in ~/.augment. The documentation
// does not give the file of the sign-in; a report of a third party gives
// ~/.augment/session.json.
// https://docs.augmentcode.com/llms-full.txt
#Auggie: {
	#volume: _
	out: {
		mounts: {"/home/agent/.augment": #volume, ...}
		...
	}
}

// OpenCode: two volumes, so that the data and the settings stay in different
// folders. "#volume" keeps the data (database, logs), "#configVolume" keeps
// the settings (opencode.json). The documentation does not give the file of
// the sign-in.
// https://opencode.ai/docs/troubleshooting/
// https://opencode.ai/docs/config/
#OpenCode: {
	#volume:       _
	#configVolume: _
	out: {
		mounts: {
			"/home/agent/.local/share/opencode": #volume
			"/home/agent/.config/opencode":      #configVolume
			...
		}
		...
	}
}

// goose: two volumes, so that the data and the settings stay in different
// folders. "#volume" keeps the data (sessions.db, logs), "#configVolume"
// keeps the settings (config.yaml) and secrets.yaml.
// https://goose-docs.ai/docs/guides/config-files
// https://goose-docs.ai/docs/guides/sessions/session-management
#Goose: {
	#volume:       _
	#configVolume: _
	out: {
		mounts: {
			"/home/agent/.local/share/goose": #volume
			"/home/agent/.config/goose":      #configVolume
			...
		}
		...
	}
}
