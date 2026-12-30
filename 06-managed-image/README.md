---
title: POC - Managed image generated from one CUE file
status: fix round done, last run 12 PASS, 0 FAIL
date: 2026-12-20
author: Alexandre
---

# POC - Managed image generated from one CUE file

> [!NOTE] \
> The last run, after a round of fixes, gave 12 PASS and 0 FAIL. The experiment tests one path. The project generates a Dockerfile from CUE and builds it with BuildKit. Then it loads the image in `microsandbox` and starts a sandbox that has all that the CUE declares.
> The design and the tests are in [DESIGN.md](DESIGN.md). The run, the results and the conclusion are in [RESULT.md](RESULT.md).

## 1. Context and goal

The project `la-boiste` starts an agent sandbox (a `microsandbox` micro-VM) from one CUE file. The field `image` of the CUE has two forms:

1. `image: dockerfile: {...}`: a Dockerfile and a build context directory on the host.
2. `image: managed: ...`: the project generates the image. The base is Wolfi (`cgr.dev/chainguard/wolfi-base`, glibc, `apk`).

In the second form, the user describes tools, runtimes, agent CLIs (harnesses), packages, aliases, env vars, tasks, shell, SSH known hosts and dotfiles. The names of the sections are the names of the sections of a `mise` config. The user writes them inline in the CUE, or points to a git repository of dotfiles that holds a `mise.toml`.

The question: from the CUE, can the project generate a Dockerfile and a `mise` override file? Can it build them, load the image and start a sandbox that has everything declared? Can the build have its own network and build secrets that never reach the image? Does a rebuild run only when something changes?

The author has five goals:

1. The host does not need the `mise` CLI. `mise bootstrap --from <url>` is not allowed. The project generates the Dockerfile in Go. `mise` runs only inside the image build.
2. The build uses the BuildKit approach of [experiment 02](../02-build-image/README.md): `buildkitd` in a micro-VM, a Go client, no CLI.
3. The build network is not the sandbox network. It is a deny-by-default list of domains.
4. A build secret is mounted in the `RUN` step that needs it. It is never in the image.
5. A rebuild happens only when the CUE or the repository changes.

> [!NOTE] \
> [Experiment 01](../01-sandbox-vm/README.md) chose `microsandbox`. [Experiment 02](../02-build-image/README.md) chose `buildkit`. [Experiment 04](../04-host-channel/README.md) gave the VM helper, and [experiment 05](../05-mcp-secrets/README.md) copied it. This experiment copies the builder code of experiment 02 in the same way. [Experiment 05](../05-mcp-secrets/README.md) gave the facts on the host rule and on the DNS of a VM.

## 2. Decision recap

The author keeps these choices for the experiment:

- The host runs no `mise`. The generator is Go code. Its output is a build context directory.
- `features` (Docker, Podman, builders inside the sandbox) is out of scope. It is the subject of experiment 07. The schema keeps the field. The generator refuses it with the text `experiment 07`.
- The user dotfiles repository is a fake repository on the host. The experiment does not fetch a real repository.
- The tools of the run: runtime `node` 24, tools `jq` and `ripgrep`, the `apk` package `tree`, shell `zsh`.
- The agent CLIs (harnesses) are not installed with `mise`. This is a decision of the author. The field `harness` is a closed catalog of 8 CLIs: `claude`, `codex`, `gemini`, `opencode`, `copilot`, `goose`, `qwen` and `auggie`. They are the biggest agents that the Orca app supports. `cursor` is not in the catalog: the IDE installs its own CLI. Each harness is where its own install method puts it. The install methods are in [DESIGN.md](DESIGN.md#48-harnesses).
- The sandbox runs on `microsandbox`, Apple Silicon (`arm64`), as in the earlier experiments.

Validation table. The tests are in [DESIGN.md](DESIGN.md#6-test-scenarios). The measures are in [RESULT.md](RESULT.md).

| Requirement of the author | Tests | Status |
|---|---|---|
| The CUE schema accepts the valid forms and refuses the wrong ones, also a value that would add a `Dockerfile` instruction | T1 | PASS |
| The generator is deterministic, names the secret and its source in the plan (never the value) and refuses `features` | T2 | PASS |
| The form `image: dockerfile` builds and starts | T3 | PASS |
| The form `managed` with no repository gives a complete sandbox | T4 | PASS |
| The form `managed` with a repository (short form) gives a complete sandbox | T5 | PASS |
| An override wins over the repository and keeps the other values | T6 | PASS |
| A rebuild runs only the steps that changed | T7 | PASS |
| The build network is a deny-by-default list | T8 | PASS |
| A build secret is not in the image | T9 | PASS |
| The sandbox has the sandbox network, not the build network | T10 | PASS |
| The agent CLIs of the catalog are installed outside `mise` and answer `--version` | T11 | PASS |
| No real secret in the results | T12 | PASS |

T1 to T12 passed in the last run.

## 3. Scope and limits of the tests

- The experiment does not apply the sections `[bootstrap.user]`, `[bootstrap.ssh]`, `[bootstrap.files]` and `[bootstrap.repos]` of a repository. It does not run the bootstrap task and the hooks. It does not use services, `systemd` or macOS sections. The shell and the known hosts come from the CUE only.
- The Docker, Podman and builder `features` are not tested (experiment 07).
- Harness updates by the CLI itself are off (`DISABLE_AUTOUPDATER=1`): the image is immutable.
- Wolfi has no `mise` package. The image installs the official release binary of `mise`, with a pinned version and a pinned SHA-256. A new version needs a new pin.
- The base image `wolfi-base:latest` is not pinned by digest. BuildKit resolves the tag at each build.
- The repository layout is not fixed in the field. Real repositories use two layouts:
  - A project config at the root (`mise.toml`).
  - A global config (`config.toml` or `config/config.toml`).
  Several repositories also use a bootstrap task (a script), which this design does not run. Only a root `mise.toml` or `config.toml` works. A field `config` in `#Repo` (a path to the config in the repository) is a proposal that the author must still approve. It is not implemented.
- The domain list of the build network is a result of the run. It is not a proven minimum.
- A real private repository (a clone through the SSH agent of the host), and a real token, are not tested. The test secret is a marked fake value (`lbsec-`).
- The build runs on `arm64` only.
- The result is for one Mac and for the versions in [RESULT.md](RESULT.md#1-context-of-the-run).
- The host disk is a limit for the series. The builder VM has a sparse 16 GiB disk that only grows on the host. The series needs about 12 GB free.
- The harness versions are `latest` in the tests. A new release changes the result.
- There is no layer cache for each harness. All harnesses are in one layer. A change of one harness version installs all of them again.
- The harness test checks only `--version`. It does not log in and does not start an agent session.
- The final `USER` of the image is `root` (a product choice, not changed).
- `goose` is downloaded with no checksum: the `latest` release has no stable checksum.
- The base image `wolfi-base`, the BuildKit version in the builder VM (`apk`) and `nodejs-24` are not pinned.
- The network policy of the sandbox in T10 is written by the test itself. T10 proves that `msb` applies a policy. It does not prove a split of the two networks by the product.
- The `bash` and `fish` shells, and the dotfile modes `symlink` and `template`, are not tested.
- T8 has no probe of a plain `http://` request to an IP address.
- The harness build supports the secret source `env` only. The sources `command` and `store` are not supported.

Examples of `mise` dotfiles repositories. They show the layouts above. The experiment does not use them.

| Repository | Layout |
|---|---|
| `github.com/fcatuhe/estive` | Root `mise.toml` with `[settings]` (`experimental`), `[dotfiles]` (symlink for each file) and `[tasks.bootstrap]`. |
| `github.com/azade-c/dotfiles` | Root `mise.toml` with `[dotfiles]` and `[tasks]`. |
| `github.com/pfrybar/mise-dotfiles` | `config.toml` (global layout) with `[tools]`, `[bootstrap.repos]`, `[dotfiles."~"]` (copy, with `dot_prefix`) and `[tasks.bootstrap]`. |
| `github.com/eloraju/mise-dotfiles` | `config/config.toml` with `[tools]` (also `claude-code`), `[hooks]`, `[bootstrap.packages]` (generic and filtered by OS) and `[dotfiles]` (track mode). |

## 4. Rerun

### 4.1 Requirements

- A Mac Apple Silicon (`aarch64`).
- `mise`, which installs Go from `mise.toml`. This is for the experiment code only. The generator does not call `mise`.
- `microsandbox` 0.8.5, with `msb` in the path (the version of [experiment 05](../05-mcp-secrets/README.md)).
- About 12 GB of free disk on the host.
- `git` on the host, to make the fake repository.
- Access to `cgr.dev` and to the other build domains of [DESIGN.md](DESIGN.md#44-build-network). The first run pulls the Wolfi image and the tools.

### 4.2 Run

The code is a Go module with the program directory `managedimage/`. The `mise` tasks are in `mise.toml` of this directory. Run them from this directory. The first time, run `mise trust` on the `mise.toml` files.

| Task | Effect |
|---|---|
| `mise run` | Runs the `managedimage` series, then `cleanup`. |
| `mise run cleanup` | Removes the VMs `lb-mi-*`, the loaded images `lb-mi-*` and the files `$TMPDIR/lb-mi-*`. |
| `mise run lint` | Runs `gofmt`, `go vet` and the unit tests. No VM. |
| `mise run test` | Runs only the unit tests. No VM, no network. |

The results go to `results/managedimage/`. The flags, the result files, the statuses and the exit codes are in the [SDK README](../00-experimentations-sdk/README.md).

Run one experiment program at a time. The VM names are fixed (`lb-mi-*`). The secret values are random in each run. The results must not contain them (T12).

### 4.3 Clean up

The program removes what it creates, also after a failed test. All temporary files are under `$TMPDIR/lb-mi-*`. After a crash or Ctrl+C, run this task:

```text
mise run cleanup
```

It touches only the names of this series.

Manual way:

```text
msb ls                                  # sandboxes: look for names that start with lb-mi-
msb rm -f <name> [<name>...]            # stop and remove a sandbox
```

### 4.4 Troubleshooting

| Problem | Cause | Action |
|---|---|---|
| A VM `lb-mi-*` already exists | An earlier run stopped before its clean-up. | Run `mise run cleanup`. |
| A build step fails with a network error | The domain of the step is not in the build network list. | Read the first refused domain in the log. Add it to `build.network.allow`, or to the base list. |
| The build cannot reach the fake repository | The `host` rule or the port is missing. | See [DESIGN.md](DESIGN.md#43-fake-dotfiles-repository). |
| `No space left on device` in a build or in `msb load` | The host disk is full. The builder VM has a sparse disk of 16 GiB that grows on the host. | Free the disk. Run `mise run cleanup`. `msb` can keep files in its cache tmp dir after a failed load. |
| `input/output error` in BuildKit, or the host has almost no free disk | The builder disk grew too much. | Free the disk. See [RESULT.md](RESULT.md#2-trial-runs-and-deviations-from-the-design), items 16 and 17. |
| A bind mount is refused | The host path goes through a symlink (`/var` is a link to `/private/var` on macOS). | The program resolves the path. |

## Appendix A. Glossary

| Term | Meaning |
|---|---|
| micro-VM, VM | A light virtual machine that runs a Linux guest. |
| host | The machine of the user. |
| managed image | An image that the project generates from the CUE. |
| generator | The Go code that writes the build context from the CUE. |
| build context | The directory with the `Dockerfile`, `lb.toml` and the inline dotfile sources. |
| override | The part of the CUE that is applied over the `mise.toml` of a repository. In the build, it is the file `lb.toml`. |
| spec | The shared block of fields: runtimes, tools, harness, packages, alias, dotfiles, shell, env, tasks, ssh, features. |
| dotfiles repository | A git repository with a `mise.toml` and the dotfile sources. |
| build network | The network of the `buildkitd` VM. Deny by default. |
| build secret | A secret that BuildKit mounts in one `RUN` step. It is not in the image. |
| plan | The text that the generator prints: the `Dockerfile` and `lb.toml`, with no secret value. |
| harness | An agent CLI (for example `claude`) from the closed catalog of the field `harness`. It is not installed with `mise`. |
| control | A case that must succeed, or a planted value that a scan must find. It proves that a check can fail. |

## Appendix B. References

- [DESIGN.md](DESIGN.md): requirements, schema, generator, tests and protocols.
- [RESULT.md](RESULT.md): run, results and conclusion.
- [Experiment SDK](../00-experimentations-sdk/README.md): flags, result files, statuses and exit codes.
- [Experiment 02](../02-build-image/DESIGN.md): the builders and the `buildkit` approach.
- [Experiment 05](../05-mcp-secrets/DESIGN.md): the host rule, the DNS of a VM and the result rules.
- mise: https://mise.jdx.dev
- BuildKit: https://github.com/moby/buildkit
- Wolfi: https://github.com/wolfi-dev
- CUE Go API: https://pkg.go.dev/cuelang.org/go/cue
