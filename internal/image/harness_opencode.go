package image

// installOpencode installs OpenCode from npm.
func installOpencode(r *install) {
	r.npm = append(r.npm, "opencode-ai")
}
