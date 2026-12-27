package agentic

// Hermes Agent (hermes).
//
// Hermes uses the provider that you select. Add the outbounds of that
// provider.
hermes: #Harness & {
	#harness: "hermes"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"apk add --no-cache uv && UV_TOOL_DIR=/opt/uv/tools UV_TOOL_BIN_DIR=/usr/local/bin UV_PYTHON_INSTALL_DIR=/opt/uv/python uv tool install --no-cache --python 3.13 hermes-agent"#,
	]
	#registries: {[string]: _|_}

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"pypi.org:443":               true
		"files.pythonhosted.org:443": true
		"releases.astral.sh:443":     true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		env: {HERMES_HOME: "/home/agent/.hermes", ...}
		mounts: {
			"/home/agent/.hermes": #state
			...
		}
		...
	}
}
