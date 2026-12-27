package lang

// Julia with Pkg.
julia: #Product & {
	// Hosts of "Pkg.add": the package server, which redirects to the server of a
	// region (eu-central.pkg.julialang.org).
	outbounds: {"pkg.julialang.org:443": true, "*.pkg.julialang.org:443": true, "storage.julialang.net:443": true}

	// Hosts of the build of an image that installs Julia with mise.
	buildOutbounds: {"julialang-s3.julialang.org:443": true, "mise-versions.jdx.dev:443": true}

	// Julia. #version: a version of Julia ("1.11"...).
	#version: *"latest" | string
	#tools:   {julia: #version}
	// The ":" at the end keeps the depots of the Julia installation.
	#pkgEnv: JULIA_DEPOT_PATH: "\(#pkgMount)/julia:"
}
