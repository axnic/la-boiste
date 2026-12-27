package ade

import "la-boiste.dev/boiste/mise/preset"

// Warp (SSH, with its remote server in ~/.warp).
// https://docs.warp.dev/code/ssh-feature-support/
// The host of the server download is not documented: none is open.
// Use: (ade.warp & {#data: volumes.warp}).#use
warp: preset.#Preset & {
	#data: _
	#use: mounts: {"/home/agent/.warp": #data, ...}
}
