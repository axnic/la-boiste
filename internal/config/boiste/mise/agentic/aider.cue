package agentic

// Aider (aider).
//
// Aider reads the API key of your provider from the environment. Its
// settings file ~/.aider.conf.yml is not in the volume.
aider: #Harness & {
	#harness: "aider"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"apk add --no-cache uv && UV_TOOL_DIR=/opt/uv/tools UV_TOOL_BIN_DIR=/usr/local/bin UV_PYTHON_INSTALL_DIR=/opt/uv/python uv tool install --no-cache --python 3.12 aider-chat@latest"#,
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
		mounts: {
			"/home/agent/.aider": #state
			...
		}
		...
	}
}
