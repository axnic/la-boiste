package agentic

import "la-boiste.dev/boiste/mise/hosts"

// goose (goose). No outbounds: goose uses the provider that you select. Add
// the outbounds of that provider.
goose: #Harness & {
	#harness: "goose"

	// The release binary of goose from GitHub (glibc), in ~/.local/bin of the
	// agent: uname -m gives aarch64 or x86_64, the words of the release names.
	#cmds: [
		"mkdir -p /home/agent/.local/bin && curl -fsSL https://github.com/block/goose/releases/latest/download/goose-$(uname -m)-unknown-linux-gnu.tar.bz2 | tar -xj -C /home/agent/.local/bin && chown -R agent:agent /home/agent/.local",
	]

	// Two volumes, so that the data and the settings stay in different
	// folders. "#state" keeps the data (sessions.db, logs), "#config" keeps
	// the settings (config.yaml) and secrets.yaml.
	// https://goose-docs.ai/docs/guides/config-files
	// https://goose-docs.ai/docs/guides/sessions/session-management
	// No host is opened: goose uses the provider that you select.
	outbounds: hosts.agentic.goose

	#state:  _ // a volume for this harness only; do not share it with another harness
	#config: _ // a second volume, for the settings

	// goose is a release binary, not an npm package: no registry.
	#registries: {[string]: _|_}

	// The result to unify into "sandbox": the state of the harness, its hosts (open;
	// set one to false to close it) and its part of the managed image (see
	// "#Harness").
	#use: {
		mounts: {
			"/home/agent/.local/share/goose": #state
			"/home/agent/.config/goose":      #config
			...
		}
		...
	}
}
