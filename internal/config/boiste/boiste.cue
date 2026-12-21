// Helpers for Boistefile.cue files. Plain CUE: no network, no access to the Host.
//
//	import "la-boiste.dev/boiste"
package boiste

// --- Known destinations ------------------------------------------------------

// Domains that a known service needs, to use in "allowOutbound".
outbounds: {
	// From the documentation of Claude Code. Not tested in a sandbox.
	Anthropic: ["api.anthropic.com:443", "claude.ai:443", "platform.claude.com:443"]

	GitHub: ["github.com:443", "api.github.com:443"]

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
}

// --- Functions ---------------------------------------------------------------

// Restricts each host to one port.
//
//	(boiste.#OnPort & {#port: 443, #hosts: boiste.outbounds.GitHub}).out
#OnPort: {
	#port:  int & >0 & <65536
	#hosts: [...string]
	out:    [for h in #hosts {"\(h):\(#port)"}]
}

// --- Agents ------------------------------------------------------------------

// Keeps the sign-in and the history of Claude Code in a volume. Embed it in
// "sandbox", and add boiste.outbounds.Anthropic to "allowOutbound".
//
//	sandbox: {
//		boiste.#ClaudeCode & {#volume: volumes.claude}
//		...
//	}
#ClaudeCode: {
	#volume: _
	env:     {CLAUDE_CONFIG_DIR: "/home/agent/.claude", ...}
	mounts:  {"/home/agent/.claude": #volume, ...}
	...
}
