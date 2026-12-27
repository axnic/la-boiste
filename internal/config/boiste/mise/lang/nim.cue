package lang

// Nim with nimble. nimble has its own list of root certificates, so it cannot
// download its package list through the filter of msb: a "provision" step does
// it with curl. nimble then clones the packages with git.
nim: #Product & {
	// Hosts of the step and of "nimble install": the package list, and the
	// packages on GitHub.
	outbounds: {"github.com:443": true, "raw.githubusercontent.com:443": true}

	// Hosts of the build of an image that installs Nim with mise.
	buildOutbounds: {"nim-lang.org:443": true, "mise-versions.jdx.dev:443": true}

	// The Nim compiler calls gcc.
	#packages: {"build-base": true}

	// Nim. #version: a version of Nim ("2.2"...).
	#version: *"latest" | string
	#tools:   {nim: #version}
	#pkgEnv:  NIMBLE_DIR: "\(#pkgMount)/nimble"

	#runtime: _
	_dir: [if #runtime != null {"\(#pkgMount)/nimble"}, "/home/agent/.nimble"][0]
	#provision: "nimble-packages": {
		optional: true
		run:      #"""
			f=\#(_dir)/packages_official.json
			[ -s "$f" ] && exit 0
			mkdir -p \#(_dir) || exit 1
			curl -sfSL -o "$f" https://raw.githubusercontent.com/nim-lang/packages/master/packages.json || { rm -f "$f"; exit 1; }
			chown -R agent:agent \#(_dir)
			"""#
	}
}
