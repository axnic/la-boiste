// Package mise is the managed image: a library that writes the Dockerfile of
// an image, and the build rules and the sandbox fields around it. la-boiste
// does not know what is in the image: it builds a Dockerfile.
//
//	import "la-boiste.dev/boiste/mise"
//
//	sandbox: mise.#Sandbox & {#mise: {shell: "zsh"}}
//
// "mise.#Sandbox" is unified into "sandbox" with the "#use" of the products
// (agentic, lang, scm): it reads the "#mise" field that they all add to, and
// writes the image, the closed network of its build and the sandbox fields
// that the image needs. "#Image" is the function that it calls: its "out" is
// the result.
package mise

import (
	"list"
	"strings"
)

// Shapes of the values that go into the Dockerfile. The Dockerfile text is
// made from these values: a value with another shape is refused.
#noControl: #"^[^\x00-\x1f\x7f]*$"#
#url:       #"^[A-Za-z0-9@:/._~+-]+$"#
#ref:       #"^[A-Za-z0-9._/-]+$"#
// "R" and "R-dev" are the only names with a capital letter that the library uses.
#package:   #"^([a-z0-9][a-z0-9._+-]*|R|R-dev)$"#
#domain:    #"^[A-Za-z0-9.*-]+$"#
#quoteFree: #"^[^"\\\x00-\x1f\x7f]*$"#
#brace:     #"\{\{"#
#envName:   #"^[A-Za-z_][A-Za-z0-9_]*$"#

// shell: the single quoted form of a string.
#sq: {
	in:  string
	out: "'" + strings.Replace(in, "'", #"'\''"#, -1) + "'"
}

// toml: the double quoted form of a string. The value has no control
// character: the escapes are \ and ".
#tq: {
	in:  string
	out: "\"" + strings.Replace(strings.Replace(in, "\\", "\\\\", -1), "\"", "\\\"", -1) + "\""
}

// The managed image. The fields are the inputs; "out" is the result.
//
// Every input is present: a set is empty and an optional value is null when the
// user gives nothing. A conflict between two values (like two versions of one
// tool) then stays an error of "out", where an absent optional field would hide
// it.
#Image: {
	// The agents to install, by name, with their install data: "npm" are the
	// packages of the npm global prefix, "cmds" are other shell commands, run
	// after npm. The "#use" of an agentic product writes its own entry.
	harness:         {[string]: {npm: *[] | [...=~#url], cmds: *[] | [...=~#noControl]}}
	shell:           *"zsh" | "bash" | "fish"
	// The preset "container.docker" or "container.podman" writes it.
	containerEngine: *null | "docker" | "podman"
	tools: [=~#noControl]:   =~#noControl
	packages: [=~#package]:  true
	aliases: [=~#noControl]: =~#noControl
	dotfiles: *null | {
		repository!: =~"^(https://|git@|ssh://)" & =~#url
		// Default: "main". No default value here: a default would add a field to
		// the struct of the user, and "#mise" of a sandbox is closed.
		ref?: =~#ref
	}

	// A message in a new terminal, when a tool or an agent CLI has an update.
	motd: *true | bool

	// A prompt that tells who and where you are ("user@host folder $"), as a
	// system file that the dotfiles of the user can override.
	prompt: *true | bool

	// The git identity of the agent: a system gitconfig, written at each
	// start. "sign": the public key that signs the commits, written here or
	// read from a source of the Host. The private key stays on the Host.
	git: *null | {
		name!:  =~#quoteFree & !~#brace
		email!: =~#quoteFree & !~#brace
		sign?:  null | (=~#quoteFree) | {from!: {env!: string} | {command!: string} | {file!: string}}
	}

	// SSH host keys to trust, by domain: "auto" or "type key". The CLI resolves
	// "auto" with the lock file.
	knownHosts: {[=~#domain]: =~#noControl}

	// The npm registry that installs the harnesses (an https URL), instead of
	// the public one: the build then reaches its host and not registry.npmjs.org.
	npmRegistry: *null | (=~#url & =~"^https://")

	// More hosts for the build, like the ones of a tool that mise installs from
	// another source. The hosts that the content needs are already in the build.
	// A rule set to false denies the host: the build fails at this host.
	buildOutbound: {[string]: bool | null}

	// The secrets of the build, by name: the same field as "image.build.secrets".
	// They are mounted as environment variables in the "mise install" step.
	buildSecrets: {[=~#envName]: from!: env!: =~#envName}

	// The result, to embed in "sandbox": the image (a Dockerfile written
	// inline, with the generated files as BuildKit heredocs), the closed network
	// of its build, and what the sandbox needs from the Host at each start.
	//
	// Its structs are open: "#Sandbox" unifies it with the schema, which adds
	// defaults ("mode" of a file, "resources" of a build).
	out: {
		image: {
			from: dockerfile: {inline: strings.Join(_lines, "\n") + "\n", ...}
			build: {
				allowOutbound: {_outbound, ...}
				if len(buildSecrets) > 0 {secrets: {buildSecrets, ...}}
				...
			}
			...
		}
		if containerEngine != null {
			"containerEngine": containerEngine
			provision:         {for n, p in engine[containerEngine].sandbox.provision {(n): {run: p.run, ...}}, ...}
		}
		if len(knownHosts) > 0 {"knownHosts": {knownHosts, ...}}

		// The system git configuration. "{{key}}" is the signing key: the CLI
		// reads it on the Host at the start.
		if git != null {
			let signKey = git.sign
			let sign = git.sign != _|_ && (git.sign & null) == _|_
			files: {
				"/etc/gitconfig": {
					content: strings.Join(list.Concat([
						["[init]", "\tdefaultBranch = main", "[user]", "\tname = \"\(git.name)\"", "\temail = \"\(git.email)\""],
						[if sign {"\tsigningkey = \"key::{{key}}\""}],
						[if sign {"[gpg]"}], [if sign {"\tformat = ssh"}],
						[if sign {"[commit]"}], [if sign {"\tgpgsign = true"}],
					]), "\n") + "\n"
					if sign {values: key: signKey}
					...
				}, ...
			}
			if sign {sshAgent: {key: signKey, ...}}
		}

		// The dotfiles bring the tools and the aliases.
		if dotfiles != null && len(tools) > 0 {
			_toolsError: error("dotfiles and tools cannot be set together: the tools come from the mise configuration of the dotfiles")
		}
		if dotfiles != null && len(aliases) > 0 {
			_aliasesError: error("dotfiles and aliases cannot be set together: the aliases come from the mise configuration of the dotfiles")
		}
		...
	}

	// The "host:port" of an https URL: port 443 when there is none.
	_hostPort: {[string]: string}
	_hostPort: {
		if npmRegistry != null {
			let hp = strings.Split(strings.Split(npmRegistry, "/")[2], "@")
			(npmRegistry): [if strings.Contains(hp[len(hp)-1], ":") {hp[len(hp)-1]}, hp[len(hp)-1] + ":443"][0]
		}
	}

	_login:      shell
	_harness:    harness
	_tools:      tools
	_aliases:    aliases
	_hosts:      knownHosts
	_secrets:    list.SortStrings([for s, _ in buildSecrets {s}])
	_hasInstall: len(tools) > 0 || dotfiles != null

	_names: list.SortStrings([for k, _ in _harness {k}])
	_npm:   list.FlattenN([for n in _names {_harness[n].npm}], 1)
	_cmds:  list.FlattenN([for n in _names {_harness[n].cmds}], 1)

	// The user reads this text in "la-boiste plan": each part has a title, and a
	// list has one item on each line, so that a change is one line of the diff.
	_lines: list.FlattenN([
		_miseStages,
		["", "", "# ---- The image: Wolfi, pinned by digest ----", "FROM \(#base)", "COPY --from=mise /mise /usr/local/bin/mise"],
		_system,
		_dotfiles,
		_miseLayer,
		_harnessStep,
		_engine,
		_prompt,
		_motd,
		// The mise shims come last in the build: the harness steps must use
		// the npm of apk, not the node of mise.
		["", "# The tools of mise come first in the PATH.", "ENV PATH=\(#home)/.local/share/mise/shims:$PATH"],
	], 1)

	// The mise binary, for the architecture of the build (BuildKit sets
	// TARGETARCH): one stage for each pinned release, and BuildKit builds the
	// one that the last FROM names. No architecture is known here.
	_miseStages: list.FlattenN([
		[
			"# Generated by la-boiste (the CUE library \"mise\").",
			"# Do not edit it: change \"#mise\" in the Boistefile.",
			"",
			"ARG TARGETARCH",
			"",
			"# ---- mise: the pinned release, one stage for each architecture ----",
		],
		for a in list.SortStrings([for a, _ in #release {a}]) {
			["FROM scratch AS mise-\(a)", (_wrap & {verb: "ADD", in: ["--checksum=sha256:\(#release[a].sha256)", "--chmod=755", #release[a].url, "/mise"]}).out, ""]
		},
		["FROM mise-${TARGETARCH} AS mise"],
	], 1)

	_more: list.Concat([[if _login != "bash" {_login}], list.SortStrings([for k, _ in packages {k}])])

	// The packages, the agent user and its shell.
	_system: [
		"",
		"# Base packages. bash and libstdc++: Node.js and npm need them.",
		(_apk & {in: ["git", "bash", "libstdc++", "openssh-client", "curl", "ca-certificates"]}).out,
		// Apart from the base: a new package does not install the base again.
		if len(_more) > 0 {"\n# The shell, and \"packages\" of #mise.\n" + (_apk & {in: _more}).out},
		"",
		"# The user of the agents.",
		(_run & {
			in: [
				"adduser -D -u 1000 -s /bin/\(_login) agent",
				"mkdir -p \(#miseDir) /etc/la-boiste",
				"chown -R agent:agent \(#home)/.config",
			]
		}).out,
		"",
		"# Every \(_login) finds the tools of mise, whatever the dotfiles say.",
		(_run & {in: #activation[_login]}).out,
		(_wrap & {verb: "ENV", in: ["MISE_ENV=lb", "MISE_YES=1", "PATH=\(#home)/.local/bin:$PATH", "NPM_CONFIG_UPDATE_NOTIFIER=false", "DISABLE_AUTOUPDATER=1"]}).out,
		"",
		"# An interactive sh hands over to \(_login): msb starts /bin/sh.",
		// msb ssh starts /bin/sh with no SHELL. SHELL says which shell the agent
		// uses, and an interactive sh (it reads $ENV) hands over to it.
		// A command run by ssh is still `sh -c`, not the login shell.
		#"RUN printf '%s\n' \#((#sq & {in: "case $- in *i*) [ -x /bin/\(_login) ] && exec /bin/\(_login) -l;; esac"}).out) > /etc/la-boiste/shrc"#,
		"ENV SHELL=/bin/\(_login) ENV=/etc/la-boiste/shrc",
	]

	// The dotfiles go into the mise folder. BuildKit takes an https URL as a
	// git source when it ends with ".git".
	_dotfiles: [
		if dotfiles != null {"\n# ---- Dotfiles: the configuration of mise ----"},
		if dotfiles != null {
			let url = [if strings.HasPrefix(dotfiles.repository, "https://") && !strings.HasSuffix(dotfiles.repository, ".git") {dotfiles.repository + ".git"}, dotfiles.repository][0]
			"ADD --chown=agent:agent \(url)#\([if dotfiles.ref != _|_ {dotfiles.ref}, "main"][0]) \(#miseDir)"
		},
		if dotfiles != null {
			"RUN cd \(#miseDir) && if [ ! -f config.toml ] && [ -f mise.toml ]; then mv mise.toml config.toml; fi"
		},
	]

	// The mise configuration, the tools and the dotfiles, as the agent user.
	_miseLayer: list.FlattenN([
		["", "# ---- Tools: \"tools\" and \"aliases\" of #mise ----", "COPY --chown=agent:agent <<'LB_TOML' \(#miseDir)/config.lb.toml"],
		_toml,
		["LB_TOML", "", "USER agent", "WORKDIR \(#home)"],
		[if _hasInstall {"RUN " + strings.Join([for s in _secrets {"--mount=type=secret,id=\(s),env=\(s) "}], "") + "mise install"}],
		[if dotfiles != null {"RUN mise dotfiles apply --yes"}],
		["USER root"],
	], 1)

	// The lb.toml of the mise layer.
	_toml: list.FlattenN([
		[
			"# Generated by la-boiste. Override layer: MISE_ENV=lb.",
			"[settings]",
			"experimental = true",
		],
		(_table & {#t: "tools", #v: _tools}).out,
		(_table & {#t: "shell_alias", #v: _aliases}).out,
	], 1)

	// The harnesses last: they are the largest layers, and a change of an
	// earlier step builds them again.
	// One RUN as root for apk, npm and the other commands.
	_harnessStep: [
		if len(_names) > 0 {
			let npmInstall = [
				if len(_npm) > 0 {
					// npm 12 blocks install scripts by default; allow only the
					// harness packages (claude and opencode fetch their native
					// binary there).
					strings.Join(list.Concat([
						["npm install -g --no-fund --no-audit --cache /tmp/lb-npm" + [if npmRegistry != null {" --registry=\((#sq & {in: npmRegistry}).out)"}, ""][0]],
						["--allow-scripts=\(strings.Join(_npm, ","))"],
						_npm,
					]), " \\\n        ")
				},
				if len(_npm) > 0 {"rm -rf /tmp/lb-npm"},
			]
			let apk = "apk add --no-cache curl bzip2" + [if len(_npm) > 0 {" nodejs-24 npm"}, ""][0]
			"\n# ---- Agents, from npm and other sources ----\n" + (_run & {in: list.Concat([[apk], npmInstall, _cmds])}).out
		},
	]

	_engine: list.FlattenN([
		[if containerEngine == "docker" {
			// dockerd and containerd run as root; the agent uses the socket
			// through the docker group (equal to root in the VM).
			"\n# ---- Container engine: docker ----\n" + (_run & {
				in: [
					"apk add --no-cache \(engine.docker.pkgs)",
					"(addgroup -S docker 2>/dev/null || true)",
					"addgroup agent docker",
				]
			}).out
		}],
		if containerEngine == "podman" {
			list.FlattenN([
				["", "# ---- Container engine: podman, rootless ----"],
				// Wrappers first in PATH: podman 6 and buildah 1.43 do not apply
				// [containers] http_proxy = false to builds, so a RUN step gets
				// the proxy token; the wrappers add --http-proxy=false.
				for t in ["buildah", "podman"] {
					["COPY --chmod=755 <<'LB_WRAP' /usr/local/bin/\(t)", engine.podman.wrappers[t], "LB_WRAP"]
				},
				// Podman runs as the agent: one subordinate id range. newuidmap
				// and newgidmap get setuid root: their file capabilities do not
				// reach the sandbox.
				[(_run & {
					in: [
						"apk add --no-cache \(engine.podman.pkgs) \(engine.podman.rootlessPkgs)",
						"chmod u+s /usr/bin/newuidmap /usr/bin/newgidmap",
						"echo agent:100000:65536 > /etc/subuid",
						"echo agent:100000:65536 > /etc/subgid",
						"mkdir -p /etc/containers",
						#"printf '%s\n' \#((#sq & {in: engine.podman.registries}).out) > /etc/containers/registries.conf"#,
					]
				}).out],
			], 1)
		},
	], 1)

	// The prompt of the shell, before the login message.
	_prompt: list.FlattenN([
		if prompt {
			[
				"", "# ---- The prompt (\"prompt\" of #mise) ----",
				"COPY --chmod=644 <<'LB_PROMPT' \(#prompt.file[_login])", #prompt.script[_login], "LB_PROMPT",
				if _login != "fish" {(_run & {in: [#prompt.hook[_login]]}).out},
			]
		},
	], 1)

	// The login message, last: to turn it off builds no other step again.
	_motd: list.FlattenN([
		if motd && (_hasInstall || len(_npm) > 0) {
			let m = #motd & {hasTools: _hasInstall, npm: _npm, registry: npmRegistry}
			[
				"", "# ---- The message of the updates (\"motd\" of #mise) ----",
				"COPY --chmod=755 <<'LB_MOTD' /etc/la-boiste/motd", m.script, "LB_MOTD",
				(_run & {in: ["install -d -o agent -g agent /var/cache/la-boiste", m.hook[_login]]}).out,
			]
		},
	], 1)

	// Every host of the library is "*true | bool | null": a user rule set to false (in
	// "buildOutbound" or in "image.build.allowOutbound") denies it, and the build
	// then fails at that host. null (in "image.build.allowOutbound") removes it. That is the choice of the user.
	_outbound: {
		for h, _ in #buildHosts.base {(h): *true | bool | null}
		if _hasInstall {for h, _ in #buildHosts.tools {(h): *true | bool | null}}
		if len(_npm) > 0 && npmRegistry == null {for h, _ in #buildHosts.npm {(h): *true | bool | null}}
		if len(_npm) > 0 && npmRegistry != null {(_hostPort[npmRegistry]): *true | bool | null}
		for h, on in buildOutbound {(h): on}

		// A dotfiles repository over https: its host.
		if dotfiles != null if strings.HasPrefix(dotfiles.repository, "https://") {
			let h = strings.Split(strings.Split(dotfiles.repository, "/")[2], "@")
			let hp = h[len(h)-1]
			([if strings.Contains(hp, ":") {hp}, hp + ":443"][0]): *true | bool | null
		}
	}
}

// The sandbox of a managed image. Unify it into "sandbox" with the "#use" of the
// products. Every conjunct adds to "#mise" (the inputs of "#Image"): CUE merges
// them, so a conflict (two versions of a tool) is an error, and the image is
// written from the whole.
//
//	sandbox: mise.#Sandbox & agentic.claude.#use & {#mise: {shell: "zsh"}}
//
// It is open ("..."): the root schema still refuses an unknown field.
#Sandbox: {
	#mise:  {...}
	_image: #Image & #mise
	_image.out

	// The user of the managed image is fixed: the products write in this home.
	user?: {name: "agent", home: #home, uid: 1000, gid: 1000}
	...
}

// _wrap: an instruction with one argument on each line.
_wrap: {
	verb: string
	in:   [...string]
	out:  verb + " " + strings.Join(in, " \\\n    ")
}

// _run: a RUN step with one command on each line.
_run: {
	in:  [...string]
	out: "RUN " + strings.Join(in, " \\\n && ")
}

// _apk: the install of packages, one on each line. The option comes last: each
// package then ends with the same "\", so that one more package changes one line.
_apk: {
	in:  [...string]
	out: "RUN apk add \\\n    " + strings.Join(in, " \\\n    ") + " \\\n    --no-cache"
}

// _table: the lines of a TOML table from a map, with a blank line before.
_table: {
	#t: string
	#v: [string]: string
	out: [
		if len(#v) > 0 {""},
		if len(#v) > 0 {"[\(#t)]"},
		for k in list.SortStrings([for k, _ in #v {k}]) if len(#v) > 0 {
			"\((#tq & {in: k}).out) = \((#tq & {in: #v[k]}).out)"
		},
	]
}
