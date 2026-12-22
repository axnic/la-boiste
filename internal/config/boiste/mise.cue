package boiste

// Hosts of the build of a "mise" image, for "build.allowOutbound". They come
// from one test of the first build: not all of them are proved necessary.
// A helper lists a source. Use only the sources that your image needs.
mise: {
	// Wolfi packages, mise, Node and the builder itself.
	base: [
		"cgr.dev:443", "apk.cgr.dev:443",
		// cgr.dev and apk.cgr.dev redirect the layers and the apk files to the
		// R2 bucket of Chainguard. Not "*.r2.cloudflarestorage.com": any R2
		// account matches it, so a build step could send data to an R2 bucket
		// of an attacker.
		"9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com:443",
		"mise.jdx.dev:443", "mise-versions.jdx.dev:443", "nodejs.org:443",
		"cdn.alpinelinux.org:443", "dl-cdn.alpinelinux.org:443",
		"cdn.alpinelinux.org:80", "dl-cdn.alpinelinux.org:80", // apk reads these mirrors over plain HTTP by default
	]

	// Tools that mise downloads from GitHub, and mise itself.
	github: [
		"github.com:443", "api.github.com:443", "raw.githubusercontent.com:443",
		"objects.githubusercontent.com:443", "release-assets.githubusercontent.com:443",
		"tuf-repo-cdn.sigstore.dev:443", // attestations of the tools
	]

	// Agent CLIs from npm. The native binaries of Claude Code and OpenCode
	// are npm packages too.
	npm: ["registry.npmjs.org:443"]
}
