package boiste

// Hosts of the build of a "mise" image, for "build.allowOutbound". They come
// from one test of the first build: not all of them are proved necessary,
// and a wildcard is not tested. A helper lists a source. Use only the sources
// that your image needs.
mise: {
	// Wolfi packages, mise, Node and the builder itself.
	base: [
		"cgr.dev:443", "apk.cgr.dev:443", "*.r2.cloudflarestorage.com:443",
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

	// Agent CLIs from npm. Claude Code also loads a native binary.
	npm: ["registry.npmjs.org:443", "storage.googleapis.com:443"]
}
