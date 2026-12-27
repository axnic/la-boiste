package ide

import "la-boiste.dev/boiste/mise/preset"

// VS Code with Remote-SSH. https://code.visualstudio.com/docs/remote/faq
// Use: (ide.vscode & {#server: volumes.vscode}).#use
vscode: preset.#Preset & {
	// The server of VS Code (the sandbox downloads it) and the extensions.
	outbounds: {
		"update.code.visualstudio.com:443":       true
		"vscode.download.prss.microsoft.com:443": true
		"marketplace.visualstudio.com:443":       true
		"*.gallerycdn.vsassets.io:443":           true
	}
	#server: _
	#use: mounts: {"/home/agent/.vscode-server": #server, ...}
}
