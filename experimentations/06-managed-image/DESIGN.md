# POC - Design and test protocols of the managed image

This document gives the design, the tests and the steps of each experimentation. It gives the final design, as the code has it. It gives no result and no measure. The goal, the limits of the tests, the way to rerun and the glossary are in [README.md](README.md). The run, the results, the conclusion and the changes from the first design are in [RESULT.md](RESULT.md).

## 1. Question

From one CUE file, can the project generate a Dockerfile and a `mise` override file? Can it build them with the BuildKit approach of experiment 02, load the image in `microsandbox` and start a sandbox that has everything declared? Can the build have a separate network and build secrets that never reach the image? Does a rebuild run only when something changes?

The reason for the experimentation is in [README.md](README.md#1-context-and-goal).

## 2. Requirements and approach

The requirements of the author:

1. The CUE schema accepts the valid forms and refuses the wrong ones (T1).
2. The generator is Go code, runs on the host with no `mise`, and gives the same output for the same CUE. It refuses `features` (T2).
3. The form `image: dockerfile` and the form `managed` give a sandbox that has what is declared (T3 to T6).
4. A rebuild runs only the steps that changed (T7).
5. The build network is deny by default (T8). The sandbox does not use it (T10).
6. A build secret is not in the image (T9).
7. The agent CLIs (harnesses) of a closed catalog install outside `mise` and answer `--version` (T11).
8. The results hold no real secret (T12).

The approach:

- A Go generator reads the CUE and writes a build context directory: `Dockerfile`, `lb.toml` and the inline dotfile sources.
- The build uses the builder code of experiment 02: `buildkitd` in a micro-VM and a Go client. This code is copied into `internal/builder/`. No CLI is called.
- `msb load` puts the image in `microsandbox`. A sandbox VM starts from it.
- A fake dotfiles repository on the host gives the repository form.
- The program checks the sandbox through commands that run in it, as the user `agent`, in `zsh -i`.

## 3. CUE schema

The field `image` has two forms.

```cue
image: dockerfile: {
	path!: string                       // the build context directory on the host
	file:  *"Dockerfile" | string
	args?: [string]: string
}
image: managed: #Managed
```

The managed block:

```cue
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
// Agent CLIs (harnesses) that the image can install.
#Harness: "claude" | "codex" | "gemini" | "opencode" | "copilot" | "goose" | "qwen" | "auggie"
#Spec: {_spec}
#Build: { // used during the build only, never copied into the image
	network?: allow: #Domains
	secrets?: [#EnvName]: #Secret // e.g. GITHUB_TOKEN for mise, token of a private repo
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
```

The value shapes:

```cue
#NoNL:    =~"^[^\n\r]*$"
#Version: "latest" | =~"^v?[0-9][0-9A-Za-z.+-]*$"
#URL:     =~"^(https?|git|ssh)://[^\\s#'\"]+$"
#Ref:     =~"^[A-Za-z0-9._/-]+$"
#EnvName: =~"^[A-Za-z_][A-Za-z0-9_]*$"
```

Rules:

- A string is the short form of a repository: `managed: "<url>"`.
- With no repository, the spec fields are at the level of `managed`. With a repository, they go under `override`.
- `repo!` is required in the third branch. This keeps the disjunction unambiguous.
- `harness` is in the shared block, so it works inline and in `override`. `#Harness` is a closed catalog of 8 agent CLIs. CUE refuses a name outside the catalog. The value is `latest` or a version.
- The shared block is a regular struct `_spec` that is embedded. `#Spec` wraps it for `override`. A definition cannot be embedded with a field next to it, and `(A | B) & #build` refuses every field because definitions are closed.
- The repository must hold a root `mise.toml` or `config.toml`. A field `config` (path of the config in the repository) is a proposal, not implemented ([README.md](README.md#3-scope-and-limits-of-the-tests)).
- A value that goes into the `Dockerfile` has a strict shape, because a line break or a space there adds a `Dockerfile` instruction (injection). The shapes are: harness versions `#Version`, secret ids `#EnvName` (they are env var names), `#Repo` url `#URL` and ref `#Ref`, and each known host `#NoNL`. The generator repeats these checks in Go (`checkValues`), so it also refuses a value when the schema is bypassed.
- Any `features` field is refused with `experiment 07`, also an empty `features: {}`.
- The `#Secret` type is the one of the project schema. It holds a source, never a value. `#Domains` is a map of domain to `true`, as in experiment 05.

The loader uses `cuelang.org/go` and embeds the schema file `internal/spec/schema.cue`. A bare `{}` is refused (incomplete).

Schema gaps (known, not fixed):

- A managed block with only `build` (no other field, no `repo`) is refused: the CUE disjunction `#Managed` is then ambiguous. The spec of T8 adds `shell: "zsh"` to work around it. A managed block that has only `build` is a valid wish, so this is a gap of the schema. The `build.secrets` entries are `#Secret` values: `from` is an `env`, a `command` or a `store` source. The harness build supports the `env` source only. A `command` or `store` source gives a clear error.

## 4. Pieces

### 4.1 Generator

The generator is in `internal/gen`. It has no dependency on `mise`. It reads the CUE (the schema is embedded) and writes the build context.

| Output | Content |
|---|---|
| `Dockerfile` | The steps of [section 4.2](#42-dockerfile-order). |
| `lb.toml` | The override in TOML: the sections `[tools]`, `[env]`, `[shell_alias]`, `[tasks]`, `[dotfiles]` and `[bootstrap.packages]`, from the spec. It has no harness: `mise` does not manage them. |
| `lb-dots/` | The inline dotfile sources of the spec, copied from the path (relative to the CUE file) of each `source`. |

Rules:

- The output is deterministic. Keys are sorted. The same CUE, with the keys in another order, gives the same bytes.
- `runtimes` and `tools` both go to `[tools]`. They are two fields in the CUE only.
- `packages` entries become `"apk:<name>"` in `[bootstrap.packages]`.
- The `plan` prints the `Dockerfile` and `lb.toml`. It also lists the build domains of the harnesses. It never prints a secret value. A `build.secrets` entry shows the secret name and the source only (for example `build secret: LB_TOKEN from env LB_MI_T2…`).
- A `features` field is refused with the text `experiment 07`.
- `Generate` checks the shape of the values that go into the `Dockerfile` (`checkValues`, section 3).
- The default shell is `zsh`. The default dotfile mode is `copy`.

### 4.2 Dockerfile order

One step for each part, so that the cache works for each part. The harness steps are the exception: they are last and few ([section 4.8](#48-harnesses)).

1. `FROM cgr.dev/chainguard/wolfi-base:latest`. The tag is not pinned by digest: BuildKit resolves it at each build. A pin is a next step.
2. `apk add --no-cache git bash libstdc++` and the shell (`zsh` or `fish`). The prebuilt `node` binary needs `libstdc++`, and `npm` needs `bash`.
3. The `mise` binary: `ADD --checksum=sha256:<hash> --chmod=755 <release URL> /usr/local/bin/mise`. The release is `mise-v2026.12.6-linux-arm64` (glibc) from the `jdx/mise` releases. BuildKit checks the hash.
4. The user `agent`, with the chosen shell, and the directory `~agent/.config/mise`.
5. A system-wide activation of `mise` for the chosen shell: zsh in `/etc/zsh/zshrc` and `/etc/zshrc`, bash in `/etc/profile.d/mise.sh` and `/etc/bash/bashrc`, fish in `/etc/fish/conf.d/mise.fish`. A `.zshrc` from the dotfiles then does not remove it.
6. `ENV MISE_ENV=lb MISE_YES=1`.
7. The repository, if any: `ADD --chown=agent:agent <url>#<ref> ~agent/.config/mise`, then a `RUN` that renames `mise.toml` to `config.toml` there if `config.toml` does not exist. The repository files are in the `mise` config dir because the relative `source` paths of `[dotfiles]` resolve from the directory of the config file. BuildKit resolves the ref to a commit, so a new commit invalidates the cache. The default ref is `main`.
8. `COPY lb.toml` to `~agent/.config/mise/config.lb.toml`. With inline dotfiles, `COPY lb-dots` to `~agent/.config/mise/lb-dots`.
9. As root: `mise bootstrap packages apply --yes`, with `HOME=/home/agent` and the data, cache and state dirs in `/tmp`. The same `RUN` removes them. It runs `apk add` for the `"apk:<name>"` entries, reads the config of `agent` and writes no root file in the home.
10. As `agent`: `mise install`. Build secrets are mounted here with `RUN --mount=type=secret,id=NAME,env=NAME`.
11. As `agent`: `mise dotfiles apply --yes`.
12. As root: the SSH known hosts, written to `/etc/ssh/ssh_known_hosts`.
13. The harnesses, last, in one layer ([section 4.8](#48-harnesses)). The last `USER` is `root`.

The checks of the tests run as `agent` with `su agent -c 'zsh -i -c ...'`.

### 4.3 Fake dotfiles repository

The program makes a bare git repository in the tmp dir. It runs `git update-server-info` and serves the directory over plain HTTP (dumb protocol) on a port of the host. BuildKit fetches it with `ADD git` (the builder VM has `git`). It first tries a shallow fetch, and fetches the whole repository when the dumb protocol refuses it. The build VM reaches it as `host.microsandbox.internal`, with a rule `{action: "allow", destination: "host", protocols: ["tcp"], ports: [port]}` (the facts of [experiment 05](../05-mcp-secrets/DESIGN.md#42-fake-upstream)).

The `mise.toml` of the repository:

| Section | Content |
|---|---|
| `[settings]` | `experimental = true` |
| `[tools]` | `jq` 1.7.1, `ripgrep` 14.1.1 |
| `[env]` | `FROM_REPO` |
| `[shell_alias]` | `ll` |
| `[bootstrap.packages]` | `"apk:file"` |
| `[dotfiles]` | `~/.gitconfig`, mode `copy` |
| `[tasks.hello]` | A task that prints a marker |

The program can add a commit to the repository (T7).

The program does not apply these sections of a repository: `[bootstrap.user]`, `[bootstrap.ssh]`, `[bootstrap.files]`, `[bootstrap.repos]`, the bootstrap task, hooks, services, `systemd` and macOS.

### 4.4 Build network

The `buildkitd` VM has deny-by-default egress. The program adds no `AllowDNS` rule. With such a rule, the DNS proxy resolves and forwards every name ([experiment 05](../05-mcp-secrets/DESIGN.md#42-fake-upstream), T8). Without it, only the names of the domain rules resolve.

The function `network` in `managedimage/common.go` gives the build network of one spec. It takes it from the CUE only. A Dockerfile that is not generated (T3) uses the base list only. The domain rules are:

- A fixed base list of 11 entries (`baseDomains`): `cgr.dev`, `.r2.cloudflarestorage.com` (a domain suffix rule: the Chainguard registry redirects the blobs to `<random>.r2.cloudflarestorage.com`), `apk.cgr.dev` (the Wolfi packages of `wolfi-base`), `github.com`, `objects.githubusercontent.com`, `release-assets.githubusercontent.com`, `api.github.com`, `raw.githubusercontent.com`, `nodejs.org`, `mise-versions.jdx.dev` and `mise.jdx.dev`. `mise` reads the GitHub releases through `mise-versions.jdx.dev`, then through `api.github.com`.
- The domains of `build.network.allow` of the spec. The code has no other hard-coded allow.
- The domains of the harnesses of the spec ([section 4.8](#48-harnesses)). A spec with no harness adds none. There is no list for the whole catalog.
- The `host` rule of the fake repository, only when the spec has a repository.
- `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org`, for the builder VM itself (`apk add buildkit`). The builder code adds them to every network.

The list is a result of the run, and not every entry is proven necessary. When a tool fails, the first refused domain is the one to add.

### 4.5 Build secrets

The program gives each `build.secrets` entry to BuildKit as a session secret (`secretsprovider` of the Go client). The `Dockerfile` mounts it only in the `RUN` that needs it. The value is read from the host environment. The test uses a marked fake value `lbsec-...`.

### 4.5.1 Build log

Before each build, the `build` helper writes the files of the build context to the test log: the `Dockerfile`, and `lb.toml` when it exists. This covers T3, T8 and the probe steps that T9 appends.

The log is masked. The function `mask` replaces each test value of the run by `<name>`. The values are the secrets, the planted controls and the secret hash that T9 writes into its `Dockerfile`. The controls and the hash are not in the log. `mask` also replaces the host paths that hold the user name: the temp dir (in its resolved form too) becomes `$TMPDIR`, and the home paths become `~`. T12 scans `results/` and checks it.

### 4.6 Load and start

`msb load -i <tar> -t <ref>` loads the image (the helper of experiment 02). The program removes the builder VM before the load: every test loads the image after its last build. The managed disk of the builder is a sparse file that only grows on the host. `msb load` needs free space to write the EROFS layers. The program removes the image archive right after the load. The sandbox VM then starts with the network of the sandbox, not the build network.

The builder VM has a managed root disk of 16 GiB (`ms.RootDisk.Managed(16384)`): with the default disk, `claude` (162 MB download) fails with `No space left on device`. The disk is a sparse file that only grows on the host. So each test removes the builder VM at its end and starts a cold builder. T7 keeps its cache, because its four builds are in one test.

### 4.7 Test spec of the run

The specs of the tests use these items. Runtime: `node` 24. Tools: `jq` 1.7.1 and `ripgrep` 14.1.1. Harness: `claude` at `latest`. `apk` packages: `tree` and `curl` (`curl` is for the probes of T10). Shell: `zsh`. `jq` 1.6 has no `linux/arm64` binary in `aqua`, so the tests override `ripgrep`, not `jq`.

### 4.8 Harnesses

The field `harness` installs agent CLIs. `mise` does not install them (decision of the author). The catalog has 8 CLIs, from the biggest agents that the Orca app supports. `cursor` is not in the catalog: the IDE installs its own CLI. Each CLI has one of two install methods.

| Method | Harnesses | Install |
|---|---|---|
| npm | `claude` (`@anthropic-ai/claude-code`), `codex` (`@openai/codex`), `gemini` (`@google/gemini-cli`), `opencode` (`opencode-ai`), `copilot` (`@github/copilot`), `qwen` (`@qwen-code/qwen-code`), `auggie` (`@augmentcode/auggie`) | `nodejs-24` and `npm` from `apk`. One `npm install -g` for all packages, with no `--prefix`. The global prefix of npm on Wolfi is `/usr/local`: the packages are in `/usr/local/lib/node_modules` and the commands in `/usr/local/bin`. |
| Release binary | `goose` | A tarball from the GitHub releases (`latest`, or `v<version>`). The installer of the project (`download_cli.sh`) puts it in `$GOOSE_BIN_DIR`, which is `$HOME/.local/bin` by default. The root `RUN` extracts it to `/home/agent/.local/bin` and does `chown` of `~agent/.local` to `agent`. |

Rules:

- Each harness is where its own install method puts it. The npm packages are root owned in `/usr/local`: the agent cannot change them. `goose` is in the home of the agent: the agent can change it.
- npm 12 blocks install scripts by default. The generator allows them with `--allow-scripts=` for the harness packages only. `claude` and `opencode` fetch their native binary in a postinstall script. The scripts of the dependencies (`node-pty`, `keytar`, `koffi`) stay blocked. All CLIs still answer `--version`.
- The `ENV` of the image adds `/home/agent/.local/bin` to `PATH`. `/usr/local/bin` is already in the `PATH` of Wolfi. It sets `NPM_CONFIG_UPDATE_NOTIFIER=false` and `DISABLE_AUTOUPDATER=1`: the image is immutable, so auto-update is off.
- Each harness declares its build domains. npm uses `registry.npmjs.org`, and `claude` also uses `storage.googleapis.com`. `goose` uses `github.com` and the release-asset hosts. The `plan` lists the domains of the harnesses of the spec. The build network has the domains of the harnesses of the spec only ([section 4.4](#44-build-network)).
- The harness steps are the last steps of the `Dockerfile`, after the known hosts, in one layer: one `RUN` as root does `apk`, `npm` and `goose`. The BuildKit of the builder uses the native snapshotter (overlay is not available in the micro-VM). It copies the full parent for each step. Big layers last cause no copy for the later steps. One layer for each harness, placed early, filled the builder disk ([RESULT.md](RESULT.md#2-trial-runs-and-deviations-from-the-design), item 16).
- Limit: no layer cache for each harness. A change of one harness version installs all of them again.

## 5. Technical constraints and known limits

- Wolfi has no `mise` package. The image pins the release binary ([section 4.2](#42-dockerfile-order), step 3).
- `wolfi-base` has no `wget` and no `nslookup`. The probes use `curl`: exit 0 means reached, exit 6 means name not resolved.
- A file in `~/.config/mise/conf.d/` has a lower precedence than `~/.config/mise/config.toml`: it cannot override the repository. `~/.config/mise/config.lb.toml` with `MISE_ENV=lb` has a higher precedence. The override values win, and the repository values that are not overridden stay.
- `mise bootstrap packages apply` is a sub-command for the packages only. It is not `mise bootstrap --from`.
- `mise trust`, `mise dotfiles apply`, `mise install`, `mise run`, `mise env` and `mise shell-alias` work as a non-root user, with no `systemd`.
- `env` values are written in the image. A secret never goes in `env`.
- A build secret that a tool prints in its own log can reach the build log. T9 checks the log.
- `ADD git` and the tag of the base image make the build depend on run-time values: the commit of the repository and the digest of the tag. The plan prints the repository and the ref.
- The behavior was measured on `arm64` in a `microsandbox` VM from `wolfi-base` before this design.
- The native snapshotter of BuildKit copies the full parent for each step ([section 4.8](#48-harnesses)). A step that adds a lot of data makes every later step more costly.
- An `ADD` of a URL or git source has two BuildKit vertices with the same name: the source check (always run) and the copy. T7 counts a step as cached when one of its vertices is cached.

## 6. Test scenarios

| ID | Name | Domain | Test | Expected result |
|---|---|---|---|---|
| T1 | cue-schema | cue | Valid and invalid CUE cases, with a value that would add a `Dockerfile` instruction. No VM. | Each valid case loads. Each invalid case is refused. |
| T2 | generate-stable | generator | The same CUE twice, and with the keys in another order. The plan. A CUE with `features`. | The `Dockerfile` and `lb.toml` are byte-identical. The plan names the secret and its source, and holds no value. `features` is refused with `experiment 07`. |
| T3 | dockerfile-context | image | `image: dockerfile` with a context directory (a `COPY` and a `RUN`). Build, load, start. | The copied file is in the sandbox. |
| T4 | managed-inline | image | A full spec with no repository. Build, load, start. | Every item of the spec is present in `zsh -i` as `agent`. Size and build time recorded. |
| T5 | managed-repo | image | The short form `managed: "<url of fake repo>"`. | Tools, env, alias, `apk` package, dotfile and task of the repository are present. |
| T6 | override | image | A repository and an override (a `ripgrep` version, an env var, an alias). | The override wins. The other repository values stay. |
| T7 | rebuild-cache | cache | The same CUE and commit. A new commit. A changed override tool. | Every step is cached (the `FROM` step is left out) and the digest is the same. Only the steps from the repository step are rebuilt, with a new digest. Only the steps from `COPY lb.toml` are rebuilt, with a new digest. |
| T8 | build-network | network | The build network of `t08_build_network.cue`. A `RUN` to a domain of its `build.network.allow`. A `RUN` to an undeclared domain, and a DNS query for it. A public IP. | The undeclared domain fails. The DNS gives no answer. The declared domain works. |
| T9 | build-secret | secret | A build secret, read in its `RUN`. A scan of the image, of the log and of the sandbox. | The secret is readable in its `RUN`. The control is found in a layer blob first. The value is not in any layer, the config, the history, the build log or the sandbox. |
| T10 | run-network | network | The sandbox reaches a build-only domain. | The sandbox cannot resolve it (`curl` exit 6). |
| T11 | harness | image | A spec with the 8 harnesses at `latest`. Build, load, start. `<bin> --version` for each. `mise ls`. | Each CLI answers. `mise ls` works and lists a witness tool, and does not list the harnesses. `claude` is in `/usr/local/bin`. |
| T12 | no-leak-in-results | leak | A scan of `results/` for the test values of the run, any control value and the host paths. | None is found. |

## 7. Protocols

The protocols follow the order of the IDs. Each step name is in backticks and equals the step name in the code. A control is a case that must succeed, or a planted value that a scan must find. All test values are random in each run and start with `lbsec-`. Each protocol ends with the cleanup of [section 9.2](#92-fixtures).

The checks in the sandbox run as `agent` in `zsh -i`, through `msb exec`. The checks are:

- The runtime or the tool answers `--version`.
- The alias is active (`alias ll`).
- The env var is set.
- The `apk` package is in the path (`tree`).
- The dotfile exists with the right content.
- The task runs (`mise run <task>`).
- The shell of `agent` is `zsh`.
- The known host is in `/etc/ssh/ssh_known_hosts`.

### 7.1 T1 - cue-schema

No VM.

1. `valid-cases-load`: load the valid cases. Control. Each case must pass the schema. The cases are:
   - The short form with a URL string.
   - The short form with `{url, ref}`.
   - A managed block with no repository.
   - A repository and an override.
   - `build` with `network` and `secrets`.
   - An `image: dockerfile` with `path`.
2. `override-without-repo-refused`: `override` with no `repo`.
3. `spec-next-to-repo-refused`: spec fields next to `repo`. The `repo` is a valid URL, so the refusal has the right cause.
4. `injection-refused`: a harness version with a line break and an instruction (`1.0\nRUN id`).
5. `typo-refused`: an unknown key.
6. `clear-secret-refused`: a secret value in clear in `build.secrets`.
7. `network-outside-build-refused`: `network` outside `build`.
8. `bad-shell-refused`: `shell: "tcsh"`.
9. `task-without-run-refused`: a task with no `run`.
10. `empty-refused`: `managed: {}`.

PASS if step 1 passes and steps 2 to 10 are refused.

The unit test `TestInjection` covers the other shapes ([section 7.11](#711-t11---harness)).

### 7.2 T2 - generate-stable

No VM.

1. `generate-twice`: generate the context twice from the same CUE. The `Dockerfile` and `lb.toml` are byte-identical.
2. `generate-reordered`: generate from a CUE with the same data and the keys in another order. The output is byte-identical to step 1.
3. `control-change-differs`: change one tool version. The output differs. This proves that the comparison can fail.
4. `plan-names-secret`: set a `build.secrets` entry from a host variable. Print the plan. The step fails if the plan does not name the secret and its source (`build secret: LB_TOKEN from env <variable>`).
5. `features-refused`: a CUE with `features: docker: {}` is refused. The message holds `experiment 07`.

PASS if steps 1, 2, 4 and 5 hold and step 3 differs.

### 7.3 T3 - dockerfile-context

1. `write-context`: write a context directory with a file and a Dockerfile (`COPY` of the file, `RUN` that writes a marker).
2. `build-load`: build with the builder, load the image.
3. `start`: start the sandbox.
4. `file-present`: the copied file and the marker are in the sandbox with the right content.

PASS if step 4 holds.

### 7.4 T4 - managed-inline

1. `generate`: generate the context from the full spec ([section 4.7](#47-test-spec-of-the-run), with an alias, an env var, a task, a known host and an inline dotfile).
2. `build-load`: build, load. Record the build time and the image size (measures `build-seconds` and `image-bytes`).
3. `start`: start the sandbox.
4. `check-<item>`: one step for each item: `runtime-node`, `tool-jq`, `tool-ripgrep`, `harness-claude`, `package-tree`, `alias`, `env`, `task`, `shell-zsh`, `known-host`, `dotfile`. A step runs the check of [section 7](#7-protocols).
5. `control-missing-fails`: the check of an item that is not in the spec (for example `kubectl`) fails. This proves that a check can fail.

PASS if every check of step 4 holds and step 5 fails.

### 7.5 T5 - managed-repo

1. `start-repo`: make the fake repository ([section 4.3](#43-fake-dotfiles-repository)). Start its server.
2. `generate`: generate the context from `managed: "<url>"`.
3. `build-load-start`: build, load, start.
4. `check-<item>`: `tool-jq`, `tool-ripgrep`, `env-from-repo`, `alias-ll`, `package-file`, `dotfile-gitconfig`, `task-hello`.

PASS if every check of step 4 holds.

### 7.6 T6 - override

1. `start-repo`: as T5.
2. `generate`: a repository and an override: the version of `ripgrep` (14.1.0, older than the 14.1.1 of the repository), the env var `EDITOR` and the alias `ll`. The repository sets other values for these two.
3. `build-load-start`: build, load, start.
4. `override-wins`: the `ripgrep` version, `EDITOR` and `ll` have the override values.
5. `repo-values-stay`: `jq` and `FROM_REPO` are still present.

PASS if steps 4 and 5 hold.

### 7.7 T7 - rebuild-cache

The step of each rebuild reads the cache state of every `RUN`, `COPY` and `ADD` step from BuildKit (cached or run).

1. `first-build`: build the CUE of T6. Every step runs.
2. `rebuild-same`: build the same CUE and the same commit. Every step is cached, and the image digest is the same as in step 1. The step fails if the digest differs. The `FROM` step is left out: the tag is not pinned, so BuildKit resolves it again. The build sets `SOURCE_DATE_EPOCH=0`, and the same digest comes from the cached layers.
3. `rebuild-new-commit`: add a commit to the fake repository and build. The steps before the repository step are cached. The repository step and the steps after it run. The step fails if the digest is the same as in the build before (step 2).
4. `rebuild-new-override`: change the version of the override tool (`ripgrep` 14.0.3) and build. The steps before `COPY lb.toml` are cached. The steps from `COPY lb.toml` on run. The step fails if the digest is the same as in the build before (step 3).
5. `control-step-count`: the numbers of cached steps and of run steps in steps 2 to 4 are recorded and are not all equal. This proves that the measure can change.

PASS if steps 2 to 4 give the expected cache states and digests.

### 7.8 T8 - build-network

1. `start-builder`: read `managedimage/t08_build_network.cue`. It declares `example.com` in `build.network.allow`. Check that `example.com` is not in the base list, or the step fails: the declared probe would not prove the spec allow. Start the `buildkitd` VM with the build network of [section 4.4](#44-build-network) for this spec, and build the probe image.
2. `declared-domain-works`: a `RUN` that fetches the declared domain (`example.com`) with `curl` works (exit 0). Control. Only the spec makes it work. The probe image installs `curl`.
3. `undeclared-domain-fails`: a `RUN` that fetches an undeclared public domain (`example.org`) fails (exit 6, name not resolved).
4. `dns-undeclared-no-answer`: the same `RUN` shows that the DNS gives no answer for the undeclared name.
5. `direct-ip-fails`: a `RUN` that fetches a public IP address (`1.1.1.1`) fails.
6. `base-list-record`: record the base list and the allow of the spec (measure `base-domains`). When a step of a build fails on a domain, the first refused domain is the one to add.

PASS if step 2 works and steps 3 to 5 fail. Step 6 is a record.

### 7.9 T9 - build-secret

1. `generate`: the CUE has `build.secrets` with one secret. The host variable holds a random `lbsec-` value.
2. `build-with-secret`: a `RUN` with `--mount=type=secret,id=NAME,env=NAME` compares the SHA-256 of the value with the expected hash and prints `match`. The value is not printed.
3. `secret-readable-in-run`: the log holds `match`. Control.
4. `scan-layers`: save the image tar. Scan every blob (layers and image config) for the value and its base64 form. A planted control `lbsec-control-...` in a file of a layer must be found first, in a layer blob. The step fails if the control is found in the config blob only: the scan of the layers is then not proven. The config holds the history, which keeps the `RUN` commands, so this scan covers the history.
5. `scan-history`: scan the build log for the value. The builder keeps only the last `builder.LogTail` bytes (6000) of the log. The step fails if the log reached that size, because the scan is then not complete.
6. `scan-sandbox`: start the sandbox. Scan its files and its environment for the value.

The test records the secret value, the planted control and the secret hash as test values. The log masks them ([section 4.5.1](#451-build-log)).

PASS if step 3 holds, the scan finds the control in a layer blob, the log is not truncated, and no scan finds the value.

### 7.10 T10 - run-network

1. `start-sandbox`: build the spec of T4 and start the sandbox with the network of the sandbox. The network is the policy of the test, and allows `example.com` only.
2. `control-sandbox-domain`: a request to a domain of the sandbox network works.
3. `build-domain-refused`: a request to `apk.cgr.dev` (build only) fails, and the `curl` exit code must be 6 (name not resolved). Another exit code fails the step. The image has `curl` from the `packages` of the spec.

PASS if step 2 works and step 3 fails with exit 6.

The test writes the network policy of the sandbox itself (deny by default, allow `example.com`). The test proves that `microsandbox` applies a policy. It does not prove that the project splits the two networks.

### 7.11 T11 - harness

1. `generate`: generate the context from `managedimage/t11_harness.cue`: the 8 harnesses at `latest`, and the tool `jq` 1.7.1 as witness.
2. `build-load-start`: build, load, start. Record the build time and the image size (measures `build-seconds` and `image-bytes`).
3. `check-<name>`: one step for each harness of the catalog. It runs `<bin> --version` as `agent`. The step fails on a non-zero exit or an empty output. The log has the version line.
4. `not-managed-by-mise`: `mise ls` must exit 0 and list `jq`, the witness tool of `t11_harness.cue` (control: a `mise ls` that lists nothing cannot pass). `mise ls` does not list any harness, and the harnesses resolve to `/usr/local/bin/claude`, `/usr/local/bin/codex` and `/home/agent/.local/bin/goose`.

PASS if every check of step 3 and step 4 hold.

The unit tests in `internal/gen` check the generator with no VM. `TestHarness` has these cases:

- An npm harness gives `package@version`.
- `goose` at `latest` gives the `latest` URL.
- `lb.toml` has no harness.
- A name outside the catalog is a refusal. The test uses `cursor`.

`TestInjection` checks the shape rules of [section 3](#3-cue-schema):

- The schema refuses six malicious values:
  - A harness version with a line break.
  - A harness version with `&& id`.
  - A repository URL with a line break.
  - A ref with a space.
  - A secret id `A,env=B`.
  - A known host with a line break.
- Three valid values load (control): harness versions `latest`, `v1.64.0` and `0.179.0-alpha.1`, a ref `v1.2/x`, and a secret id `GITHUB_TOKEN`.
- Five values that bypass the schema are refused by `Generate`: a harness version, a URL, a ref, a secret id and a known host.

### 7.12 T12 - no-leak-in-results

This test runs last. It stops the shared fixtures.

1. `scan-finds-control`: write a planted value `lbsec-control-<16 hex digits>` in a temporary file in `results/managedimage/`. The scan by value and the scan by pattern must both find it. If not, the scan is not valid. Then the test removes the file.
2. `scan-results`: scan all files in `results/managedimage/` for:
   - Every test value of the run (the secrets, the planted controls and the secret hash) and the base64 form of each.
   - Any control value, found by pattern: the prefix `lbsec-control-` followed by 16 hex digits. The bare prefix is not a value. It is in the text of the test itself, so a scan for it matches the description of T12 in its own log.
   - The host paths that hold the user name: `$HOME`, the home of the user account if it is different, `$TMPDIR` and its resolved form.

   No file must hold one. The step fails if the run recorded no value.

PASS if step 1 finds the control and step 2 finds nothing.

## 8. Code layout

The programs use the experiment SDK in [../00-experimentations-sdk/](../00-experimentations-sdk/README.md). The Go module is `la-boiste/experimentations/managedimage`.

```text
06-managed-image/
├── managedimage/      the experiment program (main.go), and for each test one Go file and its CUE spec (`tNN_name.cue`, embedded)
├── internal/
│   ├── spec/          the CUE loader and the embedded schema.cue
│   ├── gen/           the generator: Dockerfile, lb.toml, lb-dots/, plan, harness catalog
│   ├── builder/       the BuildKit builder (copy of experiment 02)
│   ├── repo/          the fake dotfiles repository and its HTTP server
│   └── vm/            microsandbox helper (copy of experiment 05)
├── testdata/          the build context of T3 (`ctx/`) and the dotfile source (`files/vimrc`)
├── .mise/tasks/cleanup
├── mise.toml          Go version and tasks
├── DESIGN.md          this file: design and test protocols
├── README.md          goal, limits of the tests, rerun, glossary
├── RESULT.md          run, results, conclusion
└── results/           files of the run
```

## 9. Result rules and fixtures

### 9.1 Result rules

The states and the rules of [experiment 03](../03-registry-proxy/DESIGN.md#111-result-rules) apply. The SDK gives the statuses: see the [SDK README](../00-experimentations-sdk/README.md#statuses). An experimentation takes the worst status of its steps. T4, T7 and T11 record measures. T8 step 6 is a record.

Rules of this series:

1. A check that cannot detect a failure is not a check. A control is a case that must succeed, or a planted value that a scan must find.
2. A scan of an image looks for a planted control first.
3. A secret value or a planted control does not go to a log or a result file. T12 checks this.
4. The test values are random in each run and start with `lbsec-`.
5. A refusal counts only if a real peer cannot answer.
6. Remove what the experimentation creates, also after an error.

### 9.2 Fixtures

| Item | Content |
|---|---|
| Builder VM | `buildkitd` in a micro-VM, with the build network of [section 4.4](#44-build-network) and a 16 GiB disk. Name prefix `lb-mi-`. Removed before each load and at the end of each test. |
| Sandbox VM | Started from the loaded image, with the network of the sandbox. Name prefix `lb-mi-`. |
| Fake repository | [Section 4.3](#43-fake-dotfiles-repository). A bare repository and a plain HTTP server on the host. |
| Specs | The CUE spec of each test is a file `tNN_name.cue` next to its Go test in `managedimage/`, embedded with `go:embed`. It has the content of [section 4.7](#47-test-spec-of-the-run). T1 keeps short cases in its Go table. `t08_build_network.cue` has the build network of T8 (`example.com`). `t11_harness.cue` has the 8 harnesses and the witness tool `jq`. |
| Secret values | One random `lbsec-` value for each build secret, set in the host environment. Every test value is recorded: the log masks it and T12 looks for it. |
| Planted controls | Random `lbsec-control-` values for the scans. |
| Cleanup | Remove the VMs `lb-mi-*`, stop the fake repository server, remove the image archives and the loaded test images `lb-mi-*`. Remove the tmp dirs `$TMPDIR/lb-mi-*`. Do this also after an error. |
