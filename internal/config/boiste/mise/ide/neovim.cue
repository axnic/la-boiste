package ide

import "la-boiste.dev/boiste/mise/preset"

// Neovim in the sandbox, from apk. https://neovim.io, https://lazy.folke.io
// Use: (ide.neovim & {#config: v1, #data: v2}).#use
neovim: preset.#Preset & {
	// The plugins (lazy.nvim and others) come from GitHub.
	outbounds: {
		"github.com:443":                           true
		"codeload.github.com:443":                  true
		"release-assets.githubusercontent.com:443": true
	}
	#packages: neovim: true
	#config: _
	#data:   _ // plugins
	#use: mounts: {
		"/home/agent/.config/nvim":      #config
		"/home/agent/.local/share/nvim": #data
		...
	}
}
