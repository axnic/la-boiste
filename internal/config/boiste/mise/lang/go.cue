package lang

import "la-boiste.dev/boiste/mise/hosts"

// Go. The hosts were tested with a closed network on a MicroVM (msb 0.8.5);
// the build hosts are in the image (the "mise" package).
go: #Product & {
	// Hosts of "go get": the module proxy and the checksum database. A module
	// from a repository that the proxy cannot serve needs the host of its forge.
	outbounds: hosts.lang.go.run

	// Hosts of the build of an image that installs Go with mise (the archive
	// is on dl.google.com).
	buildOutbounds: hosts.lang.go.build

	// Go. #version: a version of Go ("1.26"...). #registries sets GOPROXY: the
	// URLs in a list (the default first), without the "direct" fallback if one is the default.
	#version:      *"latest" | string
	#tools:        {go: #version}
	#registryTool: "go"
}
