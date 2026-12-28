package lang

import (
	"list"
	"strings"
)

// Go. The hosts were tested with a closed network on a MicroVM (msb 0.8.5);
// the build hosts are in the image (the "mise" package).
go: #Product & {
	#aliases: ["golang"]
	// Hosts of "go get": the module proxy and the checksum database. A module
	// from a repository that the proxy cannot serve needs the host of its forge.
	outbounds: {"proxy.golang.org:443": true, "sum.golang.org:443": true}

	// Hosts of the build of an image that installs Go with mise (the archive
	// is on dl.google.com).
	buildOutbounds: {"dl.google.com:443": true}

	// Go. #version: a version of Go ("1.26"...). #registries sets GOPROXY: the
	// URLs in a list (the default first), without the "direct" fallback if one is the default.
	#version:      *"latest" | string
	#tools:        {go: #version}
	#registryTool: {name: "go", scoped: false, token: false, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN", render: #goEnv}
	#pkgEnv: {
		GOPATH:     "\(#pkgMount)/go"
		GOMODCACHE: "\(#pkgMount)/go/pkg/mod"
		GOCACHE:    "\(#pkgMount)/go-build"
	}
}

// "," : the next proxy only after a 404 or a 410.
#goEnv: {
	in: #RegistryIn
	out: GOPROXY: strings.Join(list.Concat([[for e in in.default {e.url}], [for e in in.others {e.url}], [if len(in.default) == 0 {"https://proxy.golang.org,direct"}]]), ",")
}
