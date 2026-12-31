// Schema of a Boistefile.cue file. It is embedded in the CLI: this file is the
// single source of truth.
//
//	cue vet -c internal/config/schema.cue <dir>/Boistefile.cue
//
// Layout, from the top down:
//   - Top level: #Config and its cross-field rules.
//   - Machines: #Sandbox, #MCPServer and what they share.
//   - Images: how an image is chosen or built.
//   - Values and secrets: where a value can come from.
//   - Storage: volumes, files and mount paths.
//   - Network: outbound rules.
//   - Basic types: small regex and range types used everywhere.
//
// Conventions:
//   - "#Name" is a closed definition: an unknown field is an error.
//   - "field!" is required, "field?" is optional, "*x | T" has the default x.
//   - Fields that start with "_" and end with "Error" are cross-field rules.
//     A non-empty list is an error, and the list names the values that break
//     the rule.
//   - Other "_" fields are helpers. They are not part of the file format.
package lb

import (
	"list"
	"strings"
)

#Config

// --- Top level ---------------------------------------------------------------

// The whole file.
#Config: {
	// Version of the format of this file. Without it, the version that the CLI
	// reads.
	schema?: 1

	// Name of the sandbox.
	name!: #Name

	// Outbound rules for every machine of the sandbox. Without any rule,
	// nothing leaves.
	allowOutbound?: #Outbound

	// Volumes that machines can mount. The key is the volume name: it fills the
	// "name" field of the volume.
	volumes: {[#Name]~(N,_): #Volume & {name: N}}

	// The machine where the agent runs.
	sandbox!: #Sandbox

	// What the agent can use from outside of its machine.
	toolset: {
		// Registries that the Host proxy authenticates to. The key is the registry
		// host, with an optional port.
		registries: {[#Registry]: #RegistryAccess}

		// MCP servers that the agent reaches through one URL.
		mcp: {
			// Outbound rules for every MCP server.
			allowOutbound?: #Outbound

			// The key is the name of the server.
			servers: {[#Name]: #MCPServer}
		}
	}

	// --- Rules across fields -------------------------------------------------

	_mounted: list.Concat([
		[for _, m in sandbox.mounts {m}],
		[for _, s in toolset.mcp.servers for _, m in s.mounts {m}],
	])

	// A rule across fields lists what is wrong in a hidden field, then puts an
	// error() in a hidden "_...Error" field, if possible in the object of the
	// user that it is about: "check" shows the message on that object.

	// A mounted volume is declared in "volumes".
	_undeclaredVolume: [for m in _mounted if m.kind != "file" if volumes[m.name] == _|_ {m.name}]
	if len(_undeclaredVolume) > 0 {
		_undeclaredVolumeError: error("a mounted volume must be declared in volumes: \(strings.Join(_undeclaredVolume, ", "))")
	}

	// Two mounts of one disk image corrupt it.
	_diskMountedTwice: [
		for i, a in _mounted if a.kind == "disk"
		for j, b in _mounted if b.kind == "disk" if i < j if a.name == b.name {a.name},
	]
	if len(_diskMountedTwice) > 0 {
		_diskMountedTwiceError: error("a disk volume can be mounted one time only: \(strings.Join(_diskMountedTwice, ", "))")
	}

	// The runtime writes in the home of a declared user (#MountPath has the same
	// paths for "agent").
	if sandbox.user != _|_ {
		_homePaths: [
			for set in [sandbox.mounts, *sandbox.files | {}] for p, _ in set
			if list.Contains([sandbox.user.home, sandbox.user.home + "/.config", sandbox.user.home + "/.config/containers"], p) || strings.HasPrefix(p, sandbox.user.home+"/.config/containers/") {p},
		]
		if len(_homePaths) > 0 {
			_homePathsError: error("the runtime writes to this path of the home, so it cannot be a mount or a file: \(strings.Join(_homePaths, ", "))")
		}
	}

	// A "sendTo" host of a secret is also reachable. The rules add up, from the
	// root to the machine; for one rule, the level nearest to the machine decides.
	_rootAllow: *allowOutbound | {}
	_sandboxSendTo: (#SendTo & {
		secrets: sandbox.secrets
		rules: [_rootAllow, *sandbox.allowOutbound | {}]
	}).missing
	if len(_sandboxSendTo) > 0 {
		sandbox: _sendToError: error(#SendToMessage + strings.Join(_sandboxSendTo, ", "))
	}
	for n, s in toolset.mcp.servers
	let missing = (#SendTo & {
		secrets: s.secrets
		rules: [_rootAllow, *toolset.mcp.allowOutbound | {}, *s.allowOutbound | {}]
	}).missing
	if len(missing) > 0 {
		toolset: mcp: servers: (n): _sendToError: error(#SendToMessage + strings.Join(missing, ", "))
	}

	// Two HTTP servers cannot share a port: the sandbox reaches each one on
	// its port.
	for n, a in toolset.mcp.servers if a.port != _|_
	for m, b in toolset.mcp.servers if b.port != _|_ && m > n
	if a.port == b.port {
		toolset: mcp: servers: (m): _portError: error("port \(b.port) is already the port of the server \(n)")
	}
}

// The message of the "sendTo" rule, before the hosts that no rule opens.
#SendToMessage: "a sendTo host must also be open in allowOutbound: no rule opens "

// Helper for the "sendTo" rule. Give it the secrets and the outbound rule sets
// of one machine (the sets of each level). A rule set to false (deny) or null
// (removed) is not open. "missing" lists the "sendTo" hosts that no rule opens.
#SendTo: {
	secrets: _
	rules: [...{...}]

	// A rule (the same key) is open if the last level that writes it sets it to
	// true; denied if it sets it to false. The nearest level to the machine
	// decides, as in Go (Decode).
	_keys: {for set in rules for r, _ in set if !strings.HasPrefix(r, "@") {(r): _}}
	_last: {for r, _ in _keys {(r): list.Concat([[for set in list.Reverse(rules) if set[r] != _|_ {set[r]}], [null]])[0]}}
	_open: [for r, v in _last if v == true {r}]
	_deny: [for r, v in _last if v == false {r}]

	// The host part of each rule: no port, no "/udp".
	_hosts: [for r in _open {strings.Split(strings.Split(r, "/")[0], ":")[0]}]
	// A deny closes a host for a secret only on 443/tcp (the port of HTTPS).
	_denied: [for r in _deny if !strings.HasSuffix(r, "/udp") && (!strings.Contains(r, ":") || strings.HasSuffix(r, ":443")) {strings.Split(strings.Split(r, "/")[0], ":")[0]}]

	// The profile "public" opens every public name, unless a rule denies it.
	_publicLevels: [for set in list.Reverse(rules) if set["@public"] != _|_ {set["@public"]}]
	_public: list.Concat([_publicLevels, [null]])[0] == true

	// A host is open if a rule has the same host, or a "*.domain" rule covers it,
	// or the profile "public" is on and no deny rule covers it.
	missing: [
		for _, s in secrets for h, _ in s.sendTo
		if len([for a in _hosts if a == h || (strings.HasPrefix(a, "*.") && strings.HasSuffix(h, strings.TrimPrefix(a, "*"))) {a}]) == 0
		if !_public || len([for a in _denied if a == h || (strings.HasPrefix(a, "*.") && strings.HasSuffix(h, strings.TrimPrefix(a, "*"))) {a}]) > 0 {h},
	]
}

// --- Machines ----------------------------------------------------------------

// What the sandbox and the MCP servers have in common.
_workload: {
	// Plain variables of the machine.
	env: #Env

	// Secrets of the machine. A name is in "env" or in "secrets", not in both.
	secrets: #Secrets

	// What is mounted in the machine, by path.
	mounts: #Mounts

	// Outbound rules for this machine only. They add to the rules above it.
	allowOutbound?: #Outbound

	// How the filter treats a rule with a domain. true: a domain rule applies
	// only to a request where the filter can read the name: HTTPS on port 443 and
	// HTTP. A domain rule with another port or with "/udp" then does not work.
	// false: a domain rule applies to the addresses of the domain, for every
	// protocol, and a name that shares an address with it passes too. Default
	// (not set): true, and false only when a rule needs it.
	strict?: bool

	// true: a declared name can have a private address (a server of the local
	// network or of a VPN). Default (false): such a name does not resolve in the
	// machine. A name that no rule declares stays closed.
	allowPrivateDomains?: bool

	_envAndSecret: [for k, _ in env if secrets[k] != _|_ {k}]
	if len(_envAndSecret) > 0 {
		_envAndSecretError: error("a name is in env or in secrets, not in both: \(strings.Join(_envAndSecret, ", "))")
	}
}

// The machine where the agent runs.
#Sandbox: {
	_workload

	// Image of the sandbox: an existing image, or one that the CLI builds.
	image!: #SandboxImage

	// The user that the agent works as: the SSH login, and the owner of the
	// files, the volumes and the processes under its home. The image must have it.
	// Default: "agent", "/home/agent", 1000. The login is then "root" for an
	// existing image.
	user?: #User

	// Default: 2 CPUs and 2G of memory.
	resources: #Caps & {#c: 2, #m: "2G"}

	// SSH host keys to trust, by domain, written in /etc/ssh/ssh_known_hosts at
	// each start. "auto": the CLI reads the key once and records it in
	// Boistefile.lock.
	knownHosts?: {[#Domain]: "auto" | #PublicKey}

	// Files that the CLI writes in the MicroVM at each start, by path.
	files?: {[#MountPath]: #GuestFile}

	// The Host SSH agent signs with this public key only: the private key stays
	// on the Host. Without it, the MicroVM has no agent.
	sshAgent?: {key!: #PublicKey | #FromSource}

	// The container engine that the image holds. The CLI starts it behind the
	// registry proxy of the Host.
	containerEngine?: "docker" | "podman"

	// Shell commands that run as root in the MicroVM at each start, in the
	// order of their names.
	provision?: {[#Name]: #ProvisionStep}

	// What a person has to do: start shows each reminder that is to do, in the
	// order of their names. la boiste runs none of it.
	reminders?: {[#Name]: #Reminder}
}

// A user of the image, not root.
#User: {
	name!: =~"^[a-z_][a-z0-9_-]{0,31}$" & !="root"

	// Absolute, and not in a folder of the system.
	home!: =~"^(/[A-Za-z0-9_-][A-Za-z0-9._-]*)+$" & !~"^/(bin|boot|dev|etc|lib|lib64|proc|run|sbin|sys|tmp|usr)(/|$)"
	uid:   *1000 | int & >=1 & <=2147483647

	// Default: the uid.
	gid: *uid | int & >=1 & <=2147483647
}

// A file of the MicroVM. "content" is the text; "{{name}}" in it is replaced
// by the value "name" of "values", read on the Host at the start. A value has
// no control character, no double quote and no backslash.
#GuestFile: {
	content!: string
	values?: {[#EnvName]: #Value}
	// Four octal digits. Default: 0644.
	mode?: =~"^0[0-7]{3}$"
}

// A shell command of the MicroVM. "optional": a failure is a warning, not an
// error.
#ProvisionStep: {
	run!:     #NonEmpty
	optional: *false | bool
}

#Reminder: {
	// What is to do, in one short line.
	title!: #NonEmpty & strings.MaxRunes(60) & !~"\n"

	// "check": shown while the command fails in the sandbox. "firstStart":
	// shown one time.
	on!: {check!: #NonEmpty} | {firstStart!: true}

	// How to do it: a command to copy, a link.
	message!: #NonEmpty
}

// An MCP server. With "image", it runs in its own MicroVM. Without "image",
// "command" runs on the Host. The daemon carries its bytes and does not read
// them: the agent talks to it as if it ran next to it.
#MCPServer: {
	// The fields of each shape come from a condition, not from a disjunction: an
	// error in a server is then reported once, on its field.

	_workload

	// Image of the server: an existing image, or one that the CLI builds.
	image?: #ServerImage

	// "stdio" (the default): the server talks on its standard input and
	// output. "streamable-http": the server answers HTTP requests on a port.
	transport?: =~"^(stdio|streamable-http)$"

	if transport != _|_ if transport == "streamable-http" {
		// Port of the server: in its MicroVM, or on the Host.
		port!: #Port

		// URL path of the MCP endpoint. Default: "/mcp".
		path: *"/mcp" | =~"^/[^ ]*$"
	}

	if image != _|_ {
		// Replaces the command of the image. The CLI splits it into arguments,
		// with no shell.
		command?: #NonEmpty

		// Default: 1 CPU and 512M of memory.
		resources: #Caps & {#c: 1, #m: "512M"}
	}

	if image == _|_ {
		// Command that the Host runs with /bin/sh, in the folder of the file.
		command!: #NonEmpty

		// A Host server has no machine: no secret, no mount, no network rule.
		// Only "env" applies.
		secrets: [string]:        error(#HostOnlyEnv)
		mounts: [string]:         error(#HostOnlyEnv)
		allowOutbound?:           error(#HostOnlyEnv)
		strict?:                  error(#HostOnlyEnv)
		allowPrivateDomains?:            error(#HostOnlyEnv)
	}
}

// The message for a field that only a server with an "image" can have.
#HostOnlyEnv: "a server with no \"image\" runs on the Host: la boiste cannot apply this field, only \"env\""

// Resources of a machine.
#Caps: {
	// The caller sets "#c" and "#m", the defaults of the machine kind:
	// "#Caps & {#c: 2, #m: "2G"}".

	// Default number of CPUs.
	#c: int

	// Default memory.
	#m: string

	// Number of CPUs, from 1 to 8.
	cpus: *#c | int & >=1 & <=8

	// Memory, like "512M" or "3G".
	memory: *#m | #Size

	// Size of the root disk. Without it, the runtime default. In "build": the
	// size of the build cache, "32G" at least.
	disk?: #Size
}

// --- Images ------------------------------------------------------------------

// The sandbox image is an existing image ("from" is a string: there is nothing
// to build), or a Dockerfile. Only a built image can have a "build" block.
// A library writes the Dockerfile of an image: see the "mise" package.
#SandboxImage: #ServerImage

// An image is an existing image or a Dockerfile.
#ServerImage: {from!: #ImageRef} | {from!: dockerfile!: #Dockerfile, build?: #Build}

// Reference of an existing image, like "alpine:3" or "ghcr.io/org/app:1": the
// grammar of an OCI reference, [host[:port]/]path[:tag][@digest]. Only the form
// is checked, offline: the registry tells whether the image exists. A
// placeholder like "app:<version>" is refused.
#ImageRef: =~#"^([a-zA-Z0-9]([a-zA-Z0-9.-]*[a-zA-Z0-9])?(:[0-9]+)?/)?[a-z0-9]+(([._]|__|-+)[a-z0-9]+)*(/[a-z0-9]+(([._]|__|-+)[a-z0-9]+)*)*(:[A-Za-z0-9_][A-Za-z0-9_.-]{0,127})?(@[A-Za-z][A-Za-z0-9]*([-_+.][A-Za-z][A-Za-z0-9]*)*:[0-9a-fA-F]{32,})?$"#

// A Dockerfile to build, from a file ("path") or written here ("inline").
#Dockerfile: {
	{path!: #NonEmpty} | {inline!: #NonEmpty}

	// Build context directory.
	context?: #NonEmpty

	// Stage of a multi-stage Dockerfile to build.
	target?: #NonEmpty

	// Build arguments, as plain strings.
	args?: {[#EnvName]: string}
}

// How an image is built.
#Build: {
	// Default: 2 CPUs and 4G of memory.
	resources: #Caps & {#c: 2, #m: "4G"}

	// Outbound rules of the build. Without it, the build reaches the whole
	// public Internet.
	allowOutbound?: #BuildOutbound

	// Secrets of the build, by name. The source is "env" only.
	secrets?: {[#EnvName]: {from!: env!: #EnvName}}
}

// --- Values and secrets ------------------------------------------------------

// A value that comes from the Host, never written in the file.
// "command" runs in a shell on the Host. The user approves each new or changed
// command: an approved command is not asked again while its string stays the
// same.
#Source: {env!: #EnvName} | {command!: #NonEmpty} | {file!: #HostPath}

// A value: written in the file, or read from a source on the Host.
#Value: string | #FromSource

// A value read from a source on the Host.
#FromSource: {from!: #Source}

// Plain variables. A value from a source enters the MicroVM and the agent can
// read it.
#Env: {[#EnvName]: #Value}

// msb secrets, by variable name. The MicroVM holds a placeholder. Only the
// hosts in "sendTo" receive the real value, so each one must be open in the
// outbound rules.
#Secrets: {[#EnvName]: #Secret}

// One secret. "sendTo" is a set of domains, not empty.
#Secret: {
	from!:   #Source
	sendTo!: {[#Domain]: true}

	if len(sendTo) == 0 {
		sendTo: error("sendTo needs at least one domain")
	}
}

// Credentials of one registry.
#RegistryAccess: {
	// Login name.
	username!: #NonEmpty

	// Password or token, read from a source on the Host.
	password!: from!: #Source
	// Repositories that accept a push.
	push?: {[#NonEmpty]: true}
}

// --- Storage -----------------------------------------------------------------

// A volume: a shared directory ("dir"), or a disk image ("disk") with a size.
// "name" is filled from the key in "volumes".
#Volume: {
	name!: #Name
	{kind!: "dir"} | {kind!: "disk", size!: #Size}

	// Access mode of the mount.
	mode?: "ro" | "rw"
}

// One file of the Host, mounted in a machine. Read only by default.
#File: {
	kind!: "file"
	path!: #HostPath
	mode:  *"ro" | "rw"
}

// What is mounted, by path in the MicroVM.
#Mounts: {[#MountPath]: #Volume | #File}

// Absolute, with no "..", and not a path that the runtime writes to.
// Each pattern in plain words:
//   - "^/[^ ]*[^/ ]$": starts with "/", no space, does not end with "/".
//   - "(^|/)\.\.?(/|$)": a "." or ".." segment. Rejected.
//   - "^(/etc|/home/agent(/\.config)?)$": these exact paths. Rejected.
//   - the last one: these paths and everything under them. Rejected.
#MountPath: =~"^/[^ ]*[^/ ]$" &
	!~"(^|/)\\.\\.?(/|$)" &
	!~"^(/etc|/home/agent(/\\.config)?)$" &
	!~"^(/etc/docker|/etc/la-boiste|/home/agent/\\.config/containers|/usr/local/share/ca-certificates|/etc/ssl/certs)(/|$)"

// A file of the Host: starts with "~/", "/" or "./", and does not end with "/".
#HostPath: =~"^(~/|/|\\./).*[^/]$"

// --- Network -----------------------------------------------------------------

// The outbound rules of a machine. Each rule: target[:port][/udp]. A value:
// true allows it, false denies it (a deny wins over an allow), null removes the
// rule that a level above or a library set. The key "@public" opens every public
// address, with the names that resolve; "@private" opens the local network. The
// rules refine them, like {"@public": true, "evil.example.org": false}. An IP or CIDR rule without a port opens all ports.
// A domain rule without a port does not turn strict mode off. A set, not a
// list: two sets merge with "&". "null" removes a rule that a library opened
// by default; "false" denies it.
#Outbound: {
	[#Rule | "@public" | "@private"]: bool | null
}

// The rules of a build: no "@public", no "@private" (a build with no rule is open).
#BuildOutbound: {[#Rule]: bool | null}

// A target is a domain (with an optional "*." wildcard), or an IPv4 address with
// an optional prefix length (/0 to /32). The port and "/udp" are optional.
#Rule: =~"^(\(_domain)|\(_ipv4)(/(3[0-2]|[12]?[0-9]))?)(:\(_port))?(/udp)?$"

// Regex pieces for the types below. They are strings, not types.

// One DNS label: lowercase letters, digits and "-", not at the ends.
_label: "[a-z0-9]([a-z0-9-]*[a-z0-9])?"

// A domain with at least two labels and a letter TLD. May start with "*.".
_domain: "(\\*\\.)?(\(_label)\\.)+[a-z]{2,}"

// A number from 0 to 255.
_octet: "(25[0-5]|2[0-4][0-9]|1?[0-9]?[0-9])"

// Four octets with dots.
_ipv4: "(\(_octet)\\.){3}\(_octet)"

// A number from 1 to 65535.
_port: "(6553[0-5]|655[0-2][0-9]|65[0-4][0-9]{2}|6[0-4][0-9]{3}|[1-5][0-9]{4}|[1-9][0-9]{0,3})"

// --- Basic types -------------------------------------------------------------

// Lowercase letters, digits and "-", not at the ends. Like a DNS label.
#Name: =~"^[a-z0-9]([a-z0-9-]*[a-z0-9])?$"

// A string with at least one character.
#NonEmpty: string & !=""

// A size with a unit: "M" (megabytes) or "G" (gigabytes), like "512M".
#Size: =~"^[1-9][0-9]*[MG]$"

// A TCP port, from 1 to 65535.
#Port: int & >0 & <65536

// Name of an environment variable: letters, digits and "_", no leading digit.
#EnvName: =~"^[A-Za-z_][A-Za-z0-9_]*$"

// A domain, like "example.org" or "*.example.org".
#Domain: =~"^\(_domain)$"

// A registry host, like "ghcr.io" or "registry.local:5000".
#Registry: =~"^\(_domain)(:\(_port))?$"

// A public SSH key in the "authorized_keys" format: type, then the key.
#PublicKey: =~"^(ssh-|ecdsa-|sk-)[^ ]+ .+"
