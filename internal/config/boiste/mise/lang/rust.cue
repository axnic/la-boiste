package lang

import "la-boiste.dev/boiste/mise/hosts"

// Rust with cargo. The hosts were tested with a closed network on a MicroVM
// (msb 0.8.5); the build hosts are in the image (the "mise" package). A git dependency needs the
// host of its forge (not tested). #registries writes the config.toml of cargo.
rust: #Product & {
	// Hosts of "cargo build": the index and the crates of crates.io.
	outbounds: hosts.lang.rust.run

	// Hosts of the build of an image that installs Rust with mise (rustup).
	buildOutbounds: hosts.lang.rust.build

	// Rust. #version: a version of Rust ("stable"...).
	#version:      *"stable" | string
	#tools:        {rust: #version}
	#registryTool: "cargo"
}
