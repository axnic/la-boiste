package ade

import "la-boiste.dev/boiste/mise/preset"

// Devin Desktop, ex Windsurf (Remote-SSH).
// https://docs.devin.ai/desktop/devin-desktop-faq
// Use: (ade.devin & {#server: v1, #data: v2}).#use
devin: preset.#Preset & {
	outbounds: {"windsurf-stable.codeiumdata.com:443": true}
	#server:   _
	#data:     _
	#use: mounts: {
		"/home/agent/.windsurf-server": #server
		"/home/agent/.codeium":         #data
		...
	}
}
