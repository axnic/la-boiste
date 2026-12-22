package image

// installQwen installs Qwen Code from npm.
func installQwen(r *install) {
	r.npm = append(r.npm, "@qwen-code/qwen-code")
}
