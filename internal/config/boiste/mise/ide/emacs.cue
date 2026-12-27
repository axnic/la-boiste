package ide

import "la-boiste.dev/boiste/mise/preset"

// Emacs in a terminal ("emacs -nw"), from apk. https://www.gnu.org/software/emacs/
// Use: (ide.emacs & {#config: volumes.emacs}).#use
emacs: preset.#Preset & {
	// GNU ELPA, NonGNU ELPA, MELPA; straight.el and elpaca use GitHub.
	outbounds: {
		"elpa.gnu.org:443":    true
		"elpa.nongnu.org:443": true
		"melpa.org:443":       true
		"github.com:443":      true
	}
	#packages: emacs: true
	#config: _ // the configuration and the packages
	#use: mounts: {"/home/agent/.emacs.d": #config, ...}
}
