package boiste

// goose (goose). No outbounds: goose uses the provider that you select. Add
// the outbounds of that provider.
goose: {
	// Two volumes, so that the data and the settings stay in different
	// folders. "#state" keeps the data (sessions.db, logs), "#config" keeps
	// the settings (config.yaml) and secrets.yaml.
	// https://goose-docs.ai/docs/guides/config-files
	// https://goose-docs.ai/docs/guides/sessions/session-management
	#use: {
		#state:  _
		#config: _
		out: {
			mounts: {
				"/home/agent/.local/share/goose": #state
				"/home/agent/.config/goose":      #config
				...
			}
			...
		}
	}
}
