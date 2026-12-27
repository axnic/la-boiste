package lang

// Swift with SwiftPM. A dependency is a Git URL, with no central registry: open
// the host of each one (for a forge, the "scm" product).
swift: #Product & {
	outbounds: {}

	// Hosts of the build of an image that installs Swift with mise.
	buildOutbounds: {"download.swift.org:443": true, "www.swift.org:443": true, "mise-versions.jdx.dev:443": true}

	// The apk packages that the toolchain needs to compile and link.
	#packages: {"build-base": true, "libcurl-openssl4": true, "libxml2-2.13-2": true, "sqlite-libs": true, libuuid: true, gnupg: true}

	// Swift. #version: a version of Swift ("6"...).
	#version: *"latest" | string
	#tools:   {swift: #version}

	// SwiftPM reads no variable for its cache: the step links the folder.
	#runtime: _
	if #runtime != null {
		#provision: "swiftpm-cache": {
			optional: true
			run:      (_linkCache & {#dir: "/home/agent/.cache/org.swift.swiftpm", #name: "swiftpm"}).out
		}
	}
}

// A script that links a cache folder of agent into the runtime volume, for a
// tool that reads no variable. "rmdir" keeps a folder that is not empty: the
// step then fails, with a warning.
_linkCache: {
	#dir:  string
	#name: string
	out: #"""
		d=\#(#dir)
		c=\#(#pkgMount)/\#(#name)
		mkdir -p "$(dirname "$d")" "$c" || exit 1
		chown agent:agent /home/agent/.cache "$(dirname "$d")" "$c" || exit 1
		[ -L "$d" ] && exit 0
		[ ! -d "$d" ] || rmdir "$d" || exit 1
		ln -s "$c" "$d"
		"""#
}
