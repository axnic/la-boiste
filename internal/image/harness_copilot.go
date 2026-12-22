package image

// installCopilot installs GitHub Copilot CLI from npm.
func installCopilot(r *install) {
	r.npm = append(r.npm, "@github/copilot")
}
