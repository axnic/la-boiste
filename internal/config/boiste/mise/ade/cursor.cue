package ade

import "la-boiste.dev/boiste/mise/preset"

// Cursor (Remote-SSH). https://cursor.com/docs
// Use: (ade.cursor & {#server: v1, #data: v2}).#use
cursor: preset.#Preset & {
	outbounds: {
		"downloads.cursor.com:443":      true
		"marketplace.cursorapi.com:443": true
	}
	#server: _
	#data:   _
	#use: mounts: {
		"/home/agent/.cursor-server": #server
		"/home/agent/.cursor":        #data
		...
	}
}
