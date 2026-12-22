package image

// installGemini installs Gemini CLI of Google from npm.
func installGemini(r *install) {
	r.npm = append(r.npm, "@google/gemini-cli")
}
