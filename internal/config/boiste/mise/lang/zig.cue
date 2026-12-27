package lang

// Zig. A dependency is a URL in "build.zig.zon", with no central registry: open
// the host of each one (for a forge, the "scm" product).
zig: #Product & {
	outbounds: {}

	// Hosts of the build of an image that installs Zig with mise.
	buildOutbounds: {"ziglang.org:443": true, "mise-versions.jdx.dev:443": true}

	// Zig. #version: a version of Zig ("0.15"...).
	#version: *"latest" | string
	#tools:   {zig: #version}
	#pkgEnv:  ZIG_GLOBAL_CACHE_DIR: "\(#pkgMount)/zig"
}
