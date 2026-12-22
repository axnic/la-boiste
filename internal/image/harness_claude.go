package image

// installClaude installs Claude Code from npm.
func installClaude(r *install) {
	r.npm = append(r.npm, "@anthropic-ai/claude-code")
}
