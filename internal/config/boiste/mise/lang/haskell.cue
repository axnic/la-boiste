package lang

// Haskell: GHC, cabal and Stack, installed with mise. Tested: the build of the
// image, "ghc" on one file and "cabal update". A build with a dependency failed
// at the link step (the GHC of mise expects its own clang).
haskell: #Product & {
	// Hosts of "cabal update": Hackage.
	outbounds: {"hackage.haskell.org:443": true}

	// Hosts of the build of an image that installs the tools with mise.
	buildOutbounds: {"conda.anaconda.org:443": true, "downloads.haskell.org:443": true, "mise-versions.jdx.dev:443": true}

	// #version: a version of GHC. #cabal, #stack: versions of the tools.
	#version:  *"latest" | string
	#cabal:    *"latest" | string
	#stack:    *"latest" | string
	#tools:    {ghc: #version, cabal: #cabal, stack: #stack}
	#packages: {gcc: true, "glibc-dev": true, make: true, "gmp-dev": true, "zlib-dev": true}
	// cabal reads Hackage over HTTP by default, and only port 443 is open: write
	// a configuration with the HTTPS URL, if there is none.
	#runtime: _
	let dir = [if #runtime != null {"\(#pkgMount)/cabal"}, "/home/agent/.config/cabal"][0]
	#provision: "cabal-config": {
		optional: true
		run: #"""
			c=\#(dir)/config
			[ -e "$c" ] && exit 0
			install -d -o agent -g agent "${c%/*}" || exit 1
			printf 'repository hackage.haskell.org\n  url: https://hackage.haskell.org/\n  secure: True\n' >"$c" || exit 1
			chown agent:agent "$c"
			"""#
	}

	#pkgEnv: {
		CABAL_DIR:  "\(#pkgMount)/cabal"
		STACK_ROOT: "\(#pkgMount)/stack"
	}
}
