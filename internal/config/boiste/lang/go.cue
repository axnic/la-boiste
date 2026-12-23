package lang

import "la-boiste.dev/boiste"

// Go. The hosts come from the documentation of the tool, not from a build of
// this helper.
go: {
	// Hosts of "go get": the module proxy and the checksum database. A module
	// from a repository that the proxy cannot serve needs the host of its forge.
	outbounds: {"proxy.golang.org:443": true, "sum.golang.org:443": true}

	// Hosts of the build of an image that installs Go with mise (the archive
	// is on dl.google.com).
	buildOutbounds: boiste.mise.tools & {"dl.google.com:443": true}

	// Go. #version: a version of Go ("1.26"...). #registry sets GOPROXY: the
	// URL is the proxy, without the "direct" fallback.
	#use: #Use & {
		#version:     *"latest" | string
		#tools:       {go: #version}
		#registryEnv: ["GOPROXY"]
	}
}
