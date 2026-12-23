package lang

// Rust with cargo. The hosts were tested with a closed network on a MicroVM
// (msb 0.8.5); the build hosts are in the image (the "mise" package). A git dependency needs the
// host of its forge (not tested). No registry parameter: cargo names its registries in
// the configuration of the project.
rust: {
	// Hosts of "cargo build": the index and the crates of crates.io.
	outbounds: {"index.crates.io:443": true, "static.crates.io:443": true}

	// Hosts of the build of an image that installs Rust with mise (rustup).
	buildOutbounds: {"static.rust-lang.org:443": true, "sh.rustup.rs:443": true, "mise-versions.jdx.dev:443": true}

	// Rust. #version: a version of Rust ("stable"...).
	#use: #Use & {
		#buildOutbounds: buildOutbounds
		#version:     *"stable" | string
		#tools:       {rust: #version}
		#registryEnv: []
	}
}
