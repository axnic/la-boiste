package image

// installCodex installs Codex CLI of OpenAI from npm.
func installCodex(r *install) {
	r.npm = append(r.npm, "@openai/codex")
}
