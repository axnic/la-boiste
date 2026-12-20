// Part of the project schema that this experiment uses: the image block.
// A template holds values only, never a secret value.
// The values that go into the Dockerfile have a strict form: a line break
// or a space there would add a Dockerfile instruction (injection).

image: #Image

#Image: {dockerfile!: #Dockerfile} | {managed!: #Managed}

#Dockerfile: {
	path!: string // build context directory, relative to the CUE file
	file:  *"Dockerfile" | string
	args?: [string]: string
}

#Domains: [string]: bool

#NoNL:    =~"^[^\n\r]*$"
#Version: "latest" | =~"^v?[0-9][0-9A-Za-z.+-]*$"
#URL:     =~"^(https?|git|ssh)://[^\\s#'\"]+$"
#Ref:     =~"^[A-Za-z0-9._/-]+$"
#EnvName: =~"^[A-Za-z_][A-Za-z0-9_]*$"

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
	ssh?: knownHosts?: [...#NoNL]
	features?: {docker?: {}, podman?: {}, builder?: "buildkit" | "buildah"} // experiment 07
	harness?: [#Harness]: #Version // agent CLIs, installed outside mise: "latest" or a version
}

// Agent CLIs (harnesses) the image can install: the most used agents that
// Orca runs.
#Harness: "claude" | "codex" | "gemini" | "opencode" | "copilot" | "goose" | "qwen" | "auggie"
#Spec: {_spec}

#Build: { // used during the build only, never copied into the image
	network?: allow: #Domains
	secrets?: [#EnvName]: #Secret
}

#Repo: #URL | {url!: #URL, ref?: #Ref}

#Managed: #Repo | {
	_spec // no repo: the whole image is described here
	build?: #Build
} | {
	repo!:     #Repo
	override?: #Spec // with a repo: applied over the mise.toml of the repo
	build?:    #Build
}
