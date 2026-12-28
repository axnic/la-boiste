package lang

import (
	"list"
	"strings"
)

// Rust with cargo. The hosts were tested with a closed network on a MicroVM
// (msb 0.8.5); the build hosts are in the image (the "mise" package). A git dependency needs the
// host of its forge (not tested). #registries writes the config.toml of cargo.
rust: #Product & {
	// Hosts of "cargo build": the index and the crates of crates.io.
	outbounds: {"index.crates.io:443": true, "static.crates.io:443": true}

	// Hosts of the build of an image that installs Rust with mise (rustup).
	buildOutbounds: {
		"static.rust-lang.org:443":  true
		"sh.rustup.rs:443":          true
		"mise-versions.jdx.dev:443": true
	}

	// Rust. #version: a version of Rust ("stable"...).
	#version:      *"stable" | string
	#tools:        {rust: #version}
	// A token is in the variable CARGO_REGISTRIES_<NAME>_TOKEN.
	#registryTool: {name: "cargo", scoped: false, token: true, tokenPre: "CARGO_REGISTRIES_", tokenSuf: "_TOKEN", file: "/home/agent/.cargo/config.toml", render: #cargoToml}

	// No CARGO_HOME: the "cargo" of mise is in CARGO_HOME/bin, so a CARGO_HOME
	// in an empty volume would lose it. Only the downloads move, with links.
	// "rmdir" keeps a folder that is not empty: the step then fails, with a warning.
	#runtime: _
	if #runtime != null {
		#provision: "cargo-cache": {
			optional: true
			run: #"""
				h=/home/agent/.cargo
				c=\#(#pkgMount)/cargo
				mkdir -p "$h" "$c/registry" "$c/git" || exit 1
				chown agent:agent "$h" "$c" "$c/registry" "$c/git" || exit 1
				for d in registry git; do
				  [ -L "$h/$d" ] && continue
				  [ ! -d "$h/$d" ] || rmdir "$h/$d" || exit 1
				  ln -s "$c/$d" "$h/$d" || exit 1
				done
				"""#
		}
	}
}

// config.toml of cargo. The default replaces crates.io.
#cargoToml: {
	in: #RegistryIn
	out: strings.Join(list.Concat([
		[for e in in.entries {"[registries.\(e.name)]\nindex = \"\(e.url)\"\n"}],
		[for e in in.default {"[registry]\ndefault = \"\(e.name)\"\n\n[source.crates-io]\nreplace-with = \"\(e.name)\"\n"}],
	]), "\n")
}
