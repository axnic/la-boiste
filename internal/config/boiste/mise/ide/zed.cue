package ide

import "la-boiste.dev/boiste/mise/preset"

// Zed remote server. https://zed.dev/docs/remote-development
// Use: (ide.zed & {#server: v1, #data: v2}).#use
zed: preset.#Preset & {
	// zed.dev redirects the server download to GitHub.
	outbounds: {
		"zed.dev:443":                              true
		"cloud.zed.dev:443":                        true
		"github.com:443":                           true
		"release-assets.githubusercontent.com:443": true
	}
	#server: _
	#data:   _ // language servers and state
	#use: mounts: {
		"/home/agent/.zed_server":      #server
		"/home/agent/.local/share/zed": #data
		...
	}
}
