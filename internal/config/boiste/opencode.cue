package boiste

// OpenCode (opencode).
opencode: {
	// The OpenCode Console endpoints. A provider of your own needs its own
	// hosts, for example boiste.claude.outbounds.
	// https://opencode.ai/docs/zen/
	outbounds: ["opencode.ai:443"]

	// Two volumes, so that the data and the settings stay in different
	// folders. "#state" keeps the data (database, logs), "#config" keeps the
	// settings (opencode.json). The documentation does not give the file of
	// the sign-in.
	// https://opencode.ai/docs/troubleshooting/
	// https://opencode.ai/docs/config/
	#use: {
		#state:  _
		#config: _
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
