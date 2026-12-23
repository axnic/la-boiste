package boiste

// Hosts of the build of a "mise" image, for "build.allowOutbound". Join the
// lists that the image needs. A harness-only image needs base and npm. The
// builder adds the Alpine mirrors itself: they are not in a list.
mise: {
	// Every "mise" image: the Wolfi base image and packages, and the mise
	// release from GitHub. Enough for "packages" and for "dotfiles" from a
	// public https repository.
	base: {
		"cgr.dev:443":     true
		"apk.cgr.dev:443": true
		// cgr.dev and apk.cgr.dev redirect the layers and the apk files to the
		// R2 bucket of Chainguard. Not "*.r2.cloudflarestorage.com": any R2
		// account matches it, so a build step could send data to an R2 bucket
		// of an attacker.
		"9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com:443": true
		"github.com:443":                                                true
		"release-assets.githubusercontent.com:443":                      true
	}

	// The tools that mise installs ("tools", or a mise configuration in the
	// dotfiles): the version lists, Node, and the trust root of the GitHub
	// attestations. A tool from another source needs its own hosts.
	tools: {
		"mise-versions.jdx.dev:443":     true
		"nodejs.org:443":                true
		"tuf-repo-cdn.sigstore.dev:443": true
	}

	// The harnesses from npm. The native binaries of Claude Code and OpenCode
	// are npm packages too.
	npm: {"registry.npmjs.org:443": true}
}
