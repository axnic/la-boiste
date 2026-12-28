# Code layout

> **In short.** `cmd/la-boiste` calls `internal/cli`, which only parses and prints. `environment` holds the use cases, `config` loads the Boistefile, `diagnostic` and `plan` compute, `render` formats. `runtime/msb` is the only door to the microsandbox SDK. The Daemon (`runtime/daemon`) runs the services of `toolset/*` and `runtime/sshagent`. Imports go from the CLI down to the runtime, never up. [Where do I add...?](#where-do-i-add) gives the place of each kind of change.

This document explains how the Go code is split into packages, and where to put a change. It is for contributors. The source of truth for the role of each package is its `// Package` comment: run `go doc ./internal/<package>`.

For the runtime components (CLI, Daemon, MicroVM), see [About the components and how they communicate](architecture.md).

## Packages

Each package has one role. The column "Must not" gives what the package never does. The column "Imported by" lists the packages that import it in non-test code.

| Path | Role | Must not | Imported by |
|------|------|----------|-------------|
| `cmd/la-boiste` | The `main` of the CLI: sets the version and the tag of the documentation links (`diagnostic.DocsRef`), then calls `cli.Main` with the arguments and the standard streams. | Hold anything else. | none |
| `internal/cli` | The CLI: parses the command line, asks the user, shows the results. One file for each command. | Hold logic. `environment`, `diagnostic` and `approval` do the work. | `cmd/la-boiste` |
| `internal/cli/onboarding` | The questions of `la-boiste onboarding`, for an AI agent: one file for each step (`step-NN-<key>.go`), then the text of the end. It takes what it does on the Host from `cli` (`onboarding.Host`). | Parse the command line, or import `cli`. | `cli` |
| `internal/approval` | Decides what the user must validate before a command changes a sandbox, and keeps the approved commands. | Print or ask: the caller asks the user. It is the only code that runs a command of the configuration. | `cli` |
| `cmd/lbguest` | The guest program: relays connections of the MicroVM to a vsock port of the Host. | Serve a protocol. It copies bytes. | none (copied into the MicroVM) |
| `internal/config` | Loads and validates `Boistefile.cue`, reads the values of its sources. | Start anything, or run a command of the configuration by itself. The caller gives a `Runner`. | `cli`, `onboarding`, `scaffold`, `approval`, `diagnostic`, `environment`, `image`, `plan`, `render`, `daemon`, `sandbox`, `sshagent`, `mcp`, `registry` |
| `internal/config/scaffold` | Writes the text of a first `Boistefile.cue`, for `init` and `onboarding`. It writes any product of the CUE library, and finds a product by its name, with `config.Library`. | Read the Host or write files. | `cli`, `onboarding` |
| `internal/config/lockfile` | Reads and writes `Boistefile.lock` (the resolved host keys). | Do more than read and write the file. | `diagnostic`, `environment`, `plan` |
| `internal/diagnostic` | Finds what is wrong in a configuration (`check`) or on the Host (`doctor`), before anything starts. Returns typed checks. | Show the checks, run a command in a MicroVM, or use the network. | `cli`, `onboarding`, `render`, `cmd/la-boiste` |
| `internal/plan` | Computes what `start` will do: the entries of the configuration, compared with the last start, and the diagram. Returns typed values. | Format text, or hold a secret value in a printable form. | `approval`, `cli`, `environment`, `render` |
| `internal/render` | Turns typed data into text, colour, JSON and diagrams. Asks the questions to the user in a terminal: `NewQuestion` shows the choices and reads the answer, so both always agree. | Be imported by the logic packages. Data goes in, text comes out. | `cli`, `onboarding`, `approval` |
| `internal/environment` | The package holds the sandboxes of the user. The use cases of one sandbox: load, start, stop, rebuild, build, remove, status, host keys, plan, daemon. Also finds the volumes and images left on the Host. | Print. | `cli`, `onboarding`, `render`, `approval` |
| `internal/image` | Builds the images of a sandbox and hands them to `msb`. | Import the microsandbox SDK. | `environment`, `mcp` |
| `internal/runtime/daemon` | The process that keeps the MicroVM of one sandbox running: holds the lock, starts the services, runs the stop sequence. | Own the MicroVM itself, or import a service. | `environment` |
| `internal/runtime/sandbox` | The MicroVM of a sandbox (create, take back, stop, remove, status) and the `Guest` that the services use. | Keep the MicroVM alive, or handle a signal. | `environment`, `daemon`, `image`, `mcp`, `registry`, `sshagent` |
| `internal/runtime/msb` | The only door to the microsandbox SDK. Maps the SDK to plain types. | Know the configuration of la boiste. | `cli`, `environment`, `image`, `sandbox`, `mcp` |
| `internal/sh` | Quotes a value as one word for the POSIX shell. | Run a command. | `cli`, `onboarding`, `config`, `sandbox` |
| `internal/runtime/guestproto` | The names of the commands of `lbguest`, shared by the Host and the guest. | Hold logic. | `sandbox`, `cmd/lbguest` |
| `internal/runtime/state` | The state directory of one sandbox and the lock of its Daemon. | Read the configuration. | `cli`, `approval`, `daemon`, `environment`, `image`, `render`, `sandbox`, `sshagent`, `mcp`, `registry` |
| `internal/runtime/sshagent` | The SSH agent that shows only the declared keys, and its Daemon service. | Allow `Add`, `Remove`, `Lock` or `Unlock`. | `environment` |
| `internal/toolset/mcp` | The MCP service: the Host servers and the MicroVMs of the MCP servers. It carries bytes and does not speak MCP. | Import `daemon`. | `environment` |
| `internal/toolset/registry` | The registry proxy service of the Daemon. | Import `daemon`. | `environment` |
| `internal/toolset/registry/proxy` | The HTTPS forward proxy of one MicroVM that serves only the registry API. | Let the MicroVM hold a registry credential. | `registry` |
| `internal/telemetry` | Sets up OpenTelemetry for the CLI and the Daemon. Off until an OTLP endpoint is set. | Import another package of la boiste. | `cli`, `image`, `msb`, `proxy` |
| `internal/testutil/fakeserver`, `fakeup`, `testup` | Fakes for the tests: an MCP server, an OCI registry, an upstream that records requests. | Be used by product code. | tests only |

## Dependency direction

The list below comes from `go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./...`. It covers non-test imports.

- `cmd/la-boiste` imports only `cli` and `diagnostic`. It is the top of the tree: no package imports it.
- `cli` imports `onboarding`, `approval`, `environment`, `diagnostic`, `plan`, `render`, `config`, `scaffold`, `msb`, `state`, `sh` and `telemetry`. Only `cmd/la-boiste` imports it.
- `onboarding` imports `scaffold`, `config`, `environment`, `diagnostic`, `render` and `sh`. Only `cli` imports it.
- `environment` imports `config`, `lockfile`, `image`, `plan`, `daemon`, `msb`, `sandbox`, `sshagent`, `state`, `mcp` and `registry`. It does not import `diagnostic` or `render`: the CLI calls them.
- `diagnostic` and `plan` import only `config` and `lockfile`.
- `render` imports `config`, `diagnostic`, `environment`, `plan` and `state`. Only `cli` and `approval` import `render`.
- `render` is the only package that formats output for the terminal. `cli` also tests if stdin is a terminal, to decide whether to ask the user.
- `internal/runtime/msb` is the only package that imports the microsandbox SDK. Its only import of la boiste is `telemetry`.
- The services (`mcp`, `registry`, `sshagent`) do not import `internal/runtime/daemon`. They meet the Daemon through the `daemon.Service` interface. The `Provisioner` of `sandbox` is not a service: it is the setup step, a `daemon.Setup` that runs after the services. Only `environment` imports `daemon`.
- `lockfile`, `state`, `guestproto`, `sh` and `telemetry` import no other package of la boiste. `msb` and `proxy` import only `telemetry`, `config` imports only `sh`, and `scaffold` imports only `config`.

If you add an import that breaks one of these rules, you change the design. Discuss it first.

## Where do I add...?

### A CLI command

Add a file in `internal/cli`, named after the command (`stop.go`, `plan.go`). The file holds:

- `newXxxCmd(a *app) *cobra.Command`, which declares the command. Add it to `newRoot` in `root.go`: the order of `newRoot` is the order of the help. Set `GroupID` to the group of the help (`env`, `inspect`, `use` or `host`).
- If the command has flags, a struct `xxxOptions` that holds them. Bind each flag to a field. A flag with a fixed list of values is a `choice` (`flags.go`).
- The function that does the work: a `run` method of the options, or a function `runXxx`.

A command on one sandbox calls `a.environment(args, load)` at the start of its `RunE`. It finds the sandbox from the name (the first argument, unless it starts with `-`), `--config` or the folder, and returns the other arguments. `load` says if a name loads the recorded file (`fromFile`) or the frozen copy of the last start (`fromFrozen`). A command that validates changes also goes into `validating` in `allow.go`, so that it takes `--allow-<id>`. Put the logic in `internal/environment`, not in the command. Show the result with `internal/render`.

### A diagnostic check

A check of the Host goes in `internal/diagnostic/doctor.go`: add it to the list in `Doctor`, with a `Fix` for each problem.

For a check of the configuration, add a function that returns a `diagnostic.Check` in `internal/diagnostic/semantic.go`, then add it to the list in `Semantic`. The order of that list is the order of the report. A check returns typed data. It does not print. Add the view in `internal/render/check.go` only if the check needs a new kind of line.

### A kind of change in the plan

The plan is built in `internal/plan/plan.go`. A `Change` groups the new, changed and gone `Entry` values of one `Section`. To add a section, add a `Section` constant and produce its entries where the other sections are produced. Then add the text in `internal/render/plan_text.go` (`ChangeSummary`) and, if the diagram shows it, in `internal/plan/diagram.go`. The approval ID of a change hashes `Change.Canonical`: a new field of `Entry` or `Value` must go into it, and a change of that form asks the user again for every change already approved. Keep `plan` free of formatted text. A value that comes from the Host is a source, never its value. A literal value of `env` is plain text in the file, so it shows. The text of a content field is `Entry.Content`: the render shows it in one place (`internal/render/plan_content.go`, the same one as the Dockerfile). It is the text as written, never a resolved one, and it is not a part of the approval ID (its hash in `Value` is). What the plan hides (the values of a file, the SSH agent key) is `ValueLiteral`.

### A service run by the Daemon

Implement the `daemon.Service` interface (`internal/runtime/daemon/service.go`) in a package under `internal/toolset/` or `internal/runtime/`. Do not import `daemon`. The interface has four methods:

- `Name()` names the service in logs and errors.
- `Start(ctx)` opens the Host sockets in the state directory (mode 0600) and returns their routes.
- `Provision(ctx, guest, restart)` makes the service work in the MicroVM. It must be idempotent: the Daemon calls it again after each failure and each restart of the MicroVM.
- `Close()` closes the sockets. It never stops the MicroVM.

To show a detail in `status`, also implement `daemon.Reporter` (`internal/runtime/daemon/control.go`): `Report()` returns a `state.Health`. It must not block.

Then add the service to the list in `services` in `internal/environment/daemon.go`, under the condition that needs it, and add its name to `serviceNames` in the same file.

### A rendered view

Add a function in `internal/render` that takes typed data (from `plan`, `diagnostic` or `environment`) and writes to a `Terminal` or an `io.Writer`. Existing examples: `Check` in `check.go`, `Status` and `List` in `environment.go`, `PlanText` in `plan_text.go`. A view does not compute: if you need a new value, compute it in the package that owns the data and return it typed.

## Host and guest contract

The Host talks to the MicroVM with one guest program, `lbguest`, a static binary. The contract is in the package documentation of `cmd/lbguest` (run `go doc ./cmd/lbguest`). The names of its commands are in `internal/runtime/guestproto`. In short:

- The Host side is `internal/runtime/sandbox`. `Guest.InstallBinary` copies the binary to `/opt/lb/lbguest`.
- `lbguest relay-tcp ADDRESS PORT` and `lbguest relay-unix ADDRESS PORT` listen on `ADDRESS` in the MicroVM. For each connection, they open a connection to vsock `PORT` of the Host and copy the bytes in both directions.
- `Guest.RelayTCP` and `Guest.RelayUnix` start one `lbguest` process for each vsock port.
- The Host finds a running relay by its exact command line. Do not change the format of the arguments.
- To change a command name, change `guestproto`. Both sides then use the same name.

## Lint and layout rules

Run these before you commit:

```sh
mise run lint
mise run ci
```

`mise run lint` runs `rtunk check .` (see [CONTRIBUTING](../CONTRIBUTING.md#lint)), then `golangci-lint` 2.16.0 with the file `.golangci.yml`, then `go vet` with and without the tags `vm` and `e2e`. `mise run ci` builds, runs the unit tests and checks the coverage floor. The rules of `.golangci.yml`:

- Defect linters (for example `errcheck`, `staticcheck`, `noctx`, `funlen`, `gocyclo`) apply to product code. Test files and `internal/testutil` have only the layout linters, and a few more exclusions for `testutil`.
- The layout linters `wsl_v5` and `nlreturn` apply everywhere, tests included. They require blank lines between logical blocks. Fix them with `mise exec -- golangci-lint run --fix ./...`.
- `gci` keeps the imports in three groups: standard library, third party, then this module (`la-boiste/...`).
- `gofumpt` is off. It reads the module path `la-boiste` (no dot) as standard library and merges the import groups.
- A function has at most 80 lines and 50 statements, and a complexity of at most 15.

Tests tagged `vm` need real MicroVMs. `go test ./...` does not run them. Run them on a Host with `msb`:

- `mise run test:vm`: the Host services in a MicroVM (signing, volumes, images, engine, stop sequence).
- `mise run test:mcp-vm`: the MCP servers on real MicroVMs.
- `mise run test:e2e`: the `la-boiste` binary as a user runs it (`internal/e2e`, tag `e2e`): refusal of `start` without `--allow-<id>`, start, status, ssh, rebuild, stop and remove, and a sandbox with MCP servers in a MicroVM and on the Host. Then it runs `test:vm`.

## Tooling and release

The contribution steps are in [CONTRIBUTING](../CONTRIBUTING.md). This section gives the files of the tooling.

- `.mise.toml` declares the tools and the tasks. `mise.lock` pins the tool versions. The CI installs them with `--locked`. `mise tasks` lists the tasks.
- The `ci:*` tasks are the steps of the CI: `ci:lint`, `ci:build`, `ci:test`, `ci:coverage` and `ci:commitlint`. `mise run ci` runs `ci:lint`, `ci:build`, `ci:test` and `ci:coverage` in this order. `security:audit` runs `govulncheck`.
- `ci:coverage` fails when the total statement coverage is below the floor in `.mise.toml` (60%).
- `.rtunk/rtunk.yaml` configures rtunk (`mise run lint`). `.golangci.yml` configures `golangci-lint`, which `ci:lint` runs.
- `.github/workflows/` holds the callers of the reusable workflows of [axnic/.github](https://github.com/axnic/.github). Terraform in that repository generates them. Do not edit them by hand.
- The CI runs the unit tests only. The CI runners have no msb, so the tests with the tags `vm` and `e2e` do not run there. Run them on a Host with msb before a release.
- `.goreleaser.yml` builds the release for `darwin/arm64`, `linux/arm64` and `linux/amd64`. The `before` hooks build `lbguest-arm64.bin` and `lbguest-amd64.bin`. The build uses cgo, and zig cross-builds it on any OS. For `darwin/arm64`, `build/zcc` is zig cc with the text stubs of `build/macos-stubs`, so no Apple SDK is necessary. `build/gen-macos-stubs.py` makes the stubs again after a Go update. For Linux, zig cc targets glibc 2.28, the glibc that the msb library needs. Each release has the archives, `checksums.txt` signed by cosign (keyless), an SBOM made by syft, and a SLSA build provenance. [SECURITY](../SECURITY.md#verify-a-release) shows how to verify them.

To make a release, run the Release workflow on `main` (Actions, Release, Run workflow). It runs `mise run ci`, pushes the tag, makes a draft release with the notes, and then builds the archive with GoReleaser. Review the draft release, then publish it.

To test the release build on any Host, run `goreleaser release --snapshot --clean --skip=sign` (through `mise exec --`). The archives go into `dist/`, which git ignores.
