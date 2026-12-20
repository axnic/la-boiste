// Part of the project schema that this experiment uses: the image block.
// A template holds values only, never a secret value.

image: #Image

#Image: {dockerfile!: #Dockerfile} | {managed!: #Managed}

#Dockerfile: {
	path!: string // build context directory, relative to the CUE file
	file:  *"Dockerfile" | string
	args?: [string]: string
}

#Domains: [string]: bool

// A value always comes from somewhere else, never from the file.
#Source: {env!: string} | {command!: [string, ...string]} | {store!: string}
#Secret: {from!: #Source}

_spec: {
	runtimes?: [string]: string // node, go, python → [tools]
	tools?:    [string]: string // claude, kubectl, ripgrep… → [tools]
	packages?: [string]: string // apk → [bootstrap.packages] "apk:…"
	alias?:    [string]: string // → [shell_alias]
	dotfiles?: [string]: {source!: string, mode?: "symlink" | "copy" | "template"} // → [dotfiles]
	shell?: "zsh" | "bash" | "fish"
	env?:   [string]: string // → [env]; written in the image: never a secret
	tasks?: [string]: {run!: string, description?: string} // → [tasks]
	ssh?: knownHosts?: [...string]
	features?: {docker!: {}} | {podman!: {rootless?: bool}} // one engine per image; podman is rootless unless rootless: false
	harness?: [#Harness]: string // agent CLIs, installed outside mise: "latest" or a version
}

// Agent CLIs (harnesses) the image can install: the most used agents that
// Orca runs.
#Harness: "claude" | "codex" | "gemini" | "opencode" | "copilot" | "goose" | "qwen" | "auggie"
#Spec: {_spec}

#Build: { // used during the build only, never copied into the image
	network?: allow: #Domains
	secrets?: [string]: #Secret
}

#Repo: string | {url!: string, ref?: string}

#Managed: #Repo | {
	_spec // no repo: the whole image is described here
	build?: #Build
} | {
	repo!:     #Repo
	override?: #Spec // with a repo: applied over the mise.toml of the repo
	build?:    #Build
}

// Volumes of the sandbox (experiment 08). The key is the absolute path in
// the VM. The program checks the rules of the paths and the names
// (volumes.go): CUE checks the shape only.
volumes?: [=~"^/"]: #Volume

#Size: =~"^[0-9]+[MG]$"
#Volume: {named!: =~"^[a-z0-9][a-z0-9-]*$", kind: *"dir" | "disk", size?: #Size} | {owned!: true, kind: *"dir" | "disk", size?: #Size}

// --- Experiment 09: the rest of the sandbox block, in one template. ---

resources?: {
	cpus?:   int & >=1 & <=8
	memory?: #Size
}

// The VM sees the declared public keys of the host SSH agent only, through
// the filter of experiment 04. Signing uses SSH keys only.
ssh?: agent?: allow!: [string, ...string] // authorized_keys lines

git?: {
	name!:  string
	email!: string
	sign:   *false | true // commit.gpgsign with the first key of ssh.agent.allow
}

// Egress of the VM: the declared domains only (DNS too). Empty: no egress.
network?: allow?: #Domains

// MCP servers: one VM each (experiment 05). The agent reaches them through
// the vsock channel (experiment 04), never through the network.
mcp?: [=~"^[a-z0-9-]+$"]: #MCP

#MCP: {
	image!: {dockerfile!: {inline!: string}}
	port!:  int & >0 & <65536
	path:   *"/mcp" | string
	network?: allow?: #Domains
	secrets?: [string]: {
		from!: {env!: string}
		allow!: [string, ...string] // hosts that get the real value
	}
}

