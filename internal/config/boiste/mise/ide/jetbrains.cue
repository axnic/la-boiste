package ide

import "la-boiste.dev/boiste/mise/preset"

// JetBrains Gateway: the backend of the IDE runs in the sandbox.
// https://www.jetbrains.com/help/idea/remote-development-troubleshooting.html
// Use: (ide.jetbrains & {#cache: v1, #config: v2, #plugins: v3}).#use
jetbrains: preset.#Preset & {
	outbounds: {
		"download.jetbrains.com:443":         true
		"download-cdn.jetbrains.com:443":     true
		"download-cf.jetbrains.com:443":      true
		"cache-redirector.jetbrains.com:443": true
		"plugins.jetbrains.com:443":          true
	}
	#cache:   _ // the backend, the indexes and the logs
	#config:  _
	#plugins: _
	#use: mounts: {
		"/home/agent/.cache/JetBrains":       #cache
		"/home/agent/.config/JetBrains":      #config
		"/home/agent/.local/share/JetBrains": #plugins
		...
	}
}
