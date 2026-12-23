package agentic

// OpenCode (opencode).
opencode: {
	// The OpenCode Console endpoints. A provider of your own needs its own
	// hosts, for example agentic.claude.outbounds.
	// https://opencode.ai/docs/zen/
	outbounds: {"opencode.ai:443": true}

	// Two volumes, so that the data and the settings stay in different
	// folders. "#state" keeps the data (database, logs), "#config" keeps the
	// settings (opencode.json). The documentation does not give the file of
	// the sign-in.
	// https://opencode.ai/docs/troubleshooting/
	// https://opencode.ai/docs/config/
	#use: {
		#state:   _
		#config:  _
		#install: *true | bool // false: an image that is not "mise"
		out: {
			mounts: {
				"/home/agent/.local/share/opencode": #state
				"/home/agent/.config/opencode":      #config
				...
			}
			if #install {image: from: mise: harness: opencode: true}
			...
		}
	}
}
