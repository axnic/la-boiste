package lang

// Crystal with Shards, installed with mise (the release of GitHub).
crystal: #Product & {
	// Hosts of "shards install": the shards are in Git repositories.
	outbounds: {"github.com:443": true}

	// #version: a version of Crystal.
	#version:  *"latest" | string
	#tools:    {crystal: #version}
	#packages: {gcc: true, pkgconf: true, "glibc-dev": true, make: true, "pcre2-dev": true, "gc-dev": true, "libevent-dev": true, "openssl-dev": true, "zlib-dev": true}
	#pkgEnv: {
		SHARDS_CACHE_PATH: "\(#pkgMount)/shards"
		CRYSTAL_CACHE_DIR: "\(#pkgMount)/crystal"
	}
}
