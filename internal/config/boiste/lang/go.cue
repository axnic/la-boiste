package lang

// Go. The hosts were tested with a closed network on a MicroVM (msb 0.8.5);
// the build hosts are in the image (the "mise" package).
go: {
	// Hosts of "go get": the module proxy and the checksum database. A module
	// from a repository that the proxy cannot serve needs the host of its forge.
	outbounds: {"proxy.golang.org:443": true, "sum.golang.org:443": true}

	// Hosts of the build of an image that installs Go with mise (the archive
	// is on dl.google.com).
	buildOutbounds: {"dl.google.com:443": true}

	// Go. #version: a version of Go ("1.26"...). #registry sets GOPROXY: the
	// URL is the proxy, without the "direct" fallback.
	#use: #Use & {
		#buildOutbounds: buildOutbounds
		#version:     *"latest" | string
		#tools:       {go: #version}
		#registryEnv: ["GOPROXY"]
		#tokenError:    "the credentials go in the URL as basic auth, and msb does not replace a placeholder inside a base64 header"
	}
}
