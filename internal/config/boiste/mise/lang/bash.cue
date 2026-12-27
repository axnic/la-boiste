package lang

// Bash: the tools to check, format and test shell scripts.
bash: #Product & {
	// The tools need no host at run time, and have no cache.
	outbounds: {}

	// Hosts of the build of an image that installs the tools with mise.
	buildOutbounds: {"mise-versions.jdx.dev:443": true, "tuf-repo-cdn.sigstore.dev:443": true}

	// Bats comes from apk: the mise tool downloads from api.github.com.
	#packages: {bats: true}

	// #shellcheck, #shfmt: versions.
	#shellcheck: *"latest" | string
	#shfmt:      *"latest" | string
	#tools:      {shellcheck: #shellcheck, shfmt: #shfmt}
}
