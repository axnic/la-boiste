package image

// installAuggie installs Auggie of Augment Code from npm.
func installAuggie(r *install) {
	r.npm = append(r.npm, "@augmentcode/auggie")
}
