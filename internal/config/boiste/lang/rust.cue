package lang

// Rust with cargo. The hosts come from the documentation of the tool, not from
// a build of this helper. No registry parameter: cargo names its registries in
// the configuration of the project.
rust: {
	// Hosts of "cargo build": the index and the crates of crates.io.
	outbounds: {"index.crates.io:443": true, "static.crates.io:443": true}

	// Hosts of the build of an image that installs Rust with mise (rustup).
	buildOutbounds: {"static.rust-lang.org:443": true, "github.com:443": true}

	// Rust. #version: a version of Rust ("stable"...).
	#use: #Use & {
		#version:     *"stable" | string
		#tools:       {rust: #version}
		#registryEnv: []
	}
}
