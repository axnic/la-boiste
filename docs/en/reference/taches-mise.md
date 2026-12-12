# Reference: mise tasks

This page describes the mise tasks: those in `.mise.toml` (quality and build) and those in `.mise/tasks/` (host). For each one, what it reads, writes and assumes.

mise is the tool that installs the repository's tools and runs its tasks (`mise run <task>`). The tasks prepare the host and build the project. Everything else goes through the `boiste` command ([user CLI](cli-utilisateur.md)).

Related pages: [environment variables](variables-d-environnement.md), [files read and written](fichiers-d-etat.md), [first start](../tutorial/premier-demarrage.md), [update the *boiste*](../how-to/mettre-a-jour.md), [dotfiles](../how-to/dotfiles.md).

## Inventory

| Task                                            | Role                                                                         |
| ----------------------------------------------- | ---------------------------------------------------------------------------- |
| [`build`](#build)                               | Builds `bin/boiste` and `bin/boiste-agent`.                                  |
| [`test`](#test)                                 | `go vet` and unit tests.                                                     |
| [`lint`](#lint)                                 | Fails if a Go file is not formatted (`gofmt`). `lint:fix` rewrites it.       |
| [`test:integration`](#testintegration-teste2e)  | Go integration tests (Docker required).                                      |
| [`test:e2e`](#testintegration-teste2e)          | End-to-end suite (Docker required).                                          |
| [`security:audit`](#security)                   | `govulncheck` (network required), after `security:secrets`.                  |
| [`security:secrets`](#security)                 | `gitleaks` on the git history, results redacted.                             |
| [`upgrade`](#upgrade)                           | `build`, then `boiste up --upgrade`.                                         |
| [`install`](#install)                           | Prepares the host (calls five tasks, then `git:identity` and `image:build`). |
| [`setup:dirs`](#setupdirs)                      | State directories and an empty `mcp.json`.                                   |
| [`grpc:ca`](#grpcca)                            | gRPC link CA.                                                                |
| [`ssh:ca`](#sshca)                              | Host SSH CA.                                                                 |
| [`ssh:certificate:renew`](#sshcertificaterenew) | User SSH key and certificate.                                                |
| [`ssh:config`](#sshconfig)                      | ssh block `boiste` and `boiste-direct`.                                      |
| [`git:identity`](#gitidentity)                  | agent-sandbox git identity, in `.env`.                                       |
| [`image:build`](#imagebuild)                    | Builds the stack images (`docker compose build`), vMCP included.             |
| [`uninstall`](#uninstall)                       | Removes the stack, the state, the config and the ssh block.                  |
| [`dotfiles:set`](#dotfilesset)                  | Registers the dotfiles repository and rebuilds the image.                    |
| [`dotfiles:unset`](#dotfilesunset)              | Removes the dotfiles repository and rebuilds the image.                      |

The tools pinned in `[tools]`: `go`, `node` and `npm:@commitlint/cli` (`ci:commitlint`), `gitleaks` (`security:secrets`), `bats` (e2e suite) and `step` (smallstep, for `grpc:ca`). `mise install` installs them.

In this page, `<state>` is `BOISTE_STATE`, otherwise `$XDG_STATE_HOME/boiste`, otherwise `~/.local/state/boiste`. `<config>` is `$XDG_CONFIG_HOME/boiste`, otherwise `~/.config/boiste`.

## build

Builds the Go packages, then `bin/boiste` (`./cmd/boiste`) and `bin/boiste-agent` (`./cmd/boiste-agent`), with `-trimpath`. Must run before everything else: `bin/boiste` is the program the ssh `ProxyCommand` runs. Safe to run again.

## test

`go vet ./... && go test ./...`.

## lint

`lint` runs `gofmt -l` on `cmd`, `internal`, `pkg` and `tests`: it fails and lists the badly formatted files. `lint:fix` runs `gofmt -w` on the same directories. `ci:lint` is the same check as `lint`.

## `test:integration`, `test:e2e`

| Task               | Command                           | Prerequisites                                                                                                                     |
| ------------------ | --------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| `test:integration` | `go test -tags integration ./...` | Docker                                                                                                                            |
| `test:e2e`         | `tests/e2e/run.sh`                | Docker. The suite uses its own compose project, ssh port and directories, next to a real installation. See `tests/e2e/README.md`. |

## security

`security:secrets` runs `gitleaks git --redact` on the history. `security:audit` runs `govulncheck` (network), after `security:secrets`.

## upgrade

Depends on `build`, then runs `<repository>/bin/boiste up --upgrade`: the images are rebuilt with `--pull` and the services are recreated. No `git pull`. Without `--force`, `up` is refused while an ssh session is open.

## install

Single entry point to prepare the host. Each task it calls is safe to run again.

| When                   | Tasks                                                                    |
| ---------------------- | ------------------------------------------------------------------------ |
| Before (dependencies)  | `setup:dirs`, `grpc:ca`, `ssh:ca`, `ssh:certificate:renew`, `ssh:config` |
| After (`depends_post`) | `git:identity`, then `image:build`                                       |

Ordering constraints: `ssh:certificate:renew` depends on `ssh:ca`. `git:identity` runs after the other tasks because it may ask questions, then `image:build` runs last (`depends_post`). The script sets no other order among the tasks of the first row.

`install` builds the images (`image:build`) but calls neither `build` nor `up`. Its last message is: `Installation done. Next: mise run build, then bin/boiste up`.

## `image:build`

Depends on `git:identity`, so that `.env` is up to date. Runs `docker compose build`: all the stack images are built, the vMCP one included. `mcp add` validates `vmcp.yaml` with this image, so `mcp add` works after `install`, before the first `up`.

## uninstall

Asks you to type `yes`. Without that answer, the task stops ("Cancelled."). It then removes the containers, the volumes and the local images (`docker compose down --volumes --remove-orphans --rmi local`), the state, the config and `~/.ssh/config.d/boiste`. The repository and `.env` stay. It refuses a suspicious state or config path.

## `setup:dirs`

| Reads                                                                    | Writes                                                                      |
| ------------------------------------------------------------------------ | --------------------------------------------------------------------------- |
| `BOISTE_STATE`, `XDG_STATE_HOME`, `BOISTE_MCP_CONFIG`, `XDG_CONFIG_HOME` | `<state>/share/` (0755), `<state>/vmcp/` (0700), `<config>/mcp.json` (0600) |

`mcp.json` is created with `{"mcpServers": {}}` only if it is missing. An existing file is not touched.

## `grpc:ca`

Creates the gRPC link CA with `step certificate create "boiste gRPC CA" ... --profile root-ca --no-password --insecure --not-after 87600h` (10 years).

| Writes                                | Mode           |
| ------------------------------------- | -------------- |
| `<state>/run/` and `<state>/run/pki/` | 0700           |
| `<state>/run/pki/ca.crt`              | `step` default |
| `<state>/run/pki/ca.key`              | 0600           |

If `ca.key` already exists, the task does nothing: it prints `gRPC CA already present`. Prerequisite: the `step` tool.

## `ssh:ca`

Creates the host SSH CA.

| Writes                                                                   | Mode |
| ------------------------------------------------------------------------ | ---- |
| `<state>/secrets/` and `<state>/ssh/`                                    | 0700 |
| `<state>/secrets/ssh-ca` (ed25519 key, no password, comment `boiste-ca`) | 0600 |
| `<state>/ssh/ca.pub`                                                     | 0644 |

An existing CA is kept. `ca.pub` is recomputed only if it is missing. The private key never leaves the host.

## `ssh:certificate:renew`

Depends on `ssh:ca`. Creates the user key `<state>/ssh/boiste` (ed25519, no password) if it is missing, then keeps it.

The certificate `<state>/ssh/boiste-cert.pub` is signed only if it is missing or has less than 30 days left. Otherwise the task prints `SSH certificate still valid until <date>: nothing to do`.

Signing: `ssh-keygen -s <state>/secrets/ssh-ca -I boiste-user -n agent -V +365d -O clear -O permit-pty -O permit-agent-forwarding -O permit-port-forwarding`. The certificate lasts 365 days, its principal is `agent`, and it carries no other option.

`boiste ssh` refuses a certificate that has less than 30 days left: running this task again fixes the error.

## `ssh:config`

Writes `~/.ssh/config.d/boiste` (0644), overwriting it on every run, with no `.bak` copy. Content: see [fichiers-d-etat.md](fichiers-d-etat.md#ssh-block). The port is `BOISTE_SSH_PORT`, otherwise `2222`. The `ProxyCommand` points to `<repository>/bin/boiste`.

Then the task looks at `~/.ssh/config`. If it contains no `Include ...config.d...` line, it adds `Include config.d/*` at the top of the file (or creates the file with mode 0600). The rest of the file is not modified. If `bin/boiste` does not exist, a warning on stderr says so: run `mise run build`.

## `git:identity`

Writes the agent-sandbox git identity into `<repository>/.env` (0600).

| `.env` key        | Default offered on a terminal                                                                                                          |
| ----------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `GIT_USER_NAME`   | `git config user.name`                                                                                                                 |
| `GIT_USER_EMAIL`  | `git config user.email`                                                                                                                |
| `GIT_SIGNING_KEY` | `git config user.signingkey` without the `key::` prefix. For a `.pub` file path, the content of the file. A private key is never read. |
| `GIT_PUSH_KEY`    | empty: ssh takes the keys of the forwarded agent                                                                                       |

On a terminal, the task asks four questions, the default value in square brackets. The Enter key keeps the default. No UI tool is used: a plain prompt, which erases nothing above it. Without a terminal, it takes the environment variables `GIT_USER_NAME`, `GIT_USER_EMAIL`, `GIT_SIGNING_KEY` and `GIT_PUSH_KEY`.

Rules:

- an empty value does not touch the existing line;
- a value with a quote `"` is refused (code 1);
- the other lines of `.env` are kept;
- if the name or the email is missing, a warning says that commits will have no author.

## `dotfiles:set`

`mise run dotfiles:set <url>`.

1. Refuses a URL that contains a space or a quote, without writing anything.
2. Writes `DOTFILES_REPO="<url>"` into `<repository>/.env` (0600), replacing the old line.
3. Runs `docker compose -f <repository>/compose.yaml build agent-sandbox` with `DOTFILES_STAMP` set to the current time. The image imports the repository at build time (`mise bootstrap --from`, `[dotfiles]` table only).

The task does not recreate the container. You then need `boiste up`. A private repository over ssh needs an active SSH agent on the host during the build, and its host must be listed in `GIT_KNOWN_HOSTS`. A failed import makes the build fail.

## `dotfiles:unset`

Removes the `DOTFILES_REPO` line from `.env`, then rebuilds the image the same way, without a repository.

## Variables read

`BOISTE_STATE`, `XDG_STATE_HOME`, `BOISTE_MCP_CONFIG`, `XDG_CONFIG_HOME`, `BOISTE_SSH_PORT`, `GIT_USER_NAME`, `GIT_USER_EMAIL`, `GIT_SIGNING_KEY`, `GIT_PUSH_KEY`, `HOME`. Details: [variables-d-environnement.md](variables-d-environnement.md).
