package agentic

// MiniMax Code (mcode).
//
// The package needs the install script of its dependency better-sqlite3, so
// it is not in "#npm".
minimax: #Harness & {
	#harness: "minimax"

	// Not the npm global prefix of the image: no registry.
	#cmds: [
		#"apk add --no-cache nodejs-24 npm && npm install -g --no-fund --no-audit --cache /tmp/lb-npm --allow-scripts=@minimax-ai/code,better-sqlite3 @minimax-ai/code && rm -rf /tmp/lb-npm"#,
	]
	#registries: {[string]: _|_}

	// The hosts of its service are not known: no host is opened. Add the hosts
	// that you use.
	outbounds: {}

	// The hosts that the install contacted (arm64, 2026-12-27).
	buildOutbounds: {
		"registry.npmjs.org:443": true
	}

	// Sign-in, settings and history (the content of the folder is not tested).
	#state: _ // a volume for this harness only; do not share it with another harness

	// The result to unify into "sandbox" (see "#Harness").
	#use: {
		mounts: {
			"/home/agent/.minimax": #state
			...
		}
		...
	}
}
