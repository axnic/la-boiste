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
		#install: *true | bool // false: do not add this harness to the "mise" image
		#mise:    {if #install {harness: {opencode: true, ...}}, ...} // the inputs of the "mise" image
		out: {
			mounts: {
				"/home/agent/.local/share/opencode": #state
				"/home/agent/.config/opencode":      #config
				...
			}
			...
		}
	}
}
