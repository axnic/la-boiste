// Helpers for la-boiste.cue files. Plain CUE: no network, no access to the Host.
//
//	import "la-boiste.dev/boiste"
package boiste

// --- Known destinations ------------------------------------------------------

// Domains that a known service needs, to use in "allowOutbound".
outbounds: {
	// From the documentation of Claude Code. Not tested in a sandbox.
	Anthropic: ["api.anthropic.com", "claude.ai", "platform.claude.com"]

	GitHub: ["github.com", "api.github.com"]

	// Domains of the build of a "mise" image, for "build.allowOutbound". They come
	// from one test of the first build: not all of them are proved necessary,
	// and a wildcard is not tested. A helper lists a source. Use only the sources
	// that your image needs.
	mise: {
		// Wolfi packages, mise, Node and the builder itself.
		base: [
			"cgr.dev", "apk.cgr.dev", "*.r2.cloudflarestorage.com",
			"mise.jdx.dev", "mise-versions.jdx.dev", "nodejs.org",
			"cdn.alpinelinux.org", "dl-cdn.alpinelinux.org",
		]

		// Tools that mise downloads from GitHub, and mise itself.
		github: [
			"github.com", "api.github.com", "raw.githubusercontent.com",
			"objects.githubusercontent.com", "release-assets.githubusercontent.com",
		]

		// Agent CLIs from npm. Claude Code also loads a native binary.
		npm: ["registry.npmjs.org", "storage.googleapis.com"]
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
