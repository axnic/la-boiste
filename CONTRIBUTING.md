# Contributing to la boiste

This file gives the path from a fresh clone to an accepted change: the development environment,
the tests and the lint that each change must pass, the commit conventions, and how to open a pull
request.

All participation in this project is governed by [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## Development environment

La boiste is designed for a UNIX Host (macOS or Linux). It is tested on macOS on Apple Silicon
only. Linux is not known to work (see [Compatibility](README.md#compatibility)). The build uses cgo, so it
needs a C compiler. The VM tests also need msb 0.8.5 and an SSH client.

```bash
git clone https://github.com/axnic/la-boiste.git
cd la-boiste
mise trust      # if mise asks about the .mise.toml of this repository
mise install    # installs the tools that .mise.toml declares, at the versions of mise.lock
mise run build  # lbguest (linux/arm64, linux/amd64), then bin/la-boiste
```

`mise install` installs Go, rtunk, Node with commitlint and `pele`, govulncheck, and the release
tools (goreleaser, cosign, syft). `mise.lock` pins their versions.

`mise run build` cross-compiles the guest program `cmd/lbguest` (linux, static) into
`internal/runtime/sandbox/lbguest/lbguest-arm64.bin` and `lbguest-amd64.bin`. The guest has the
architecture of the Host, so the CLI uses the file of its own architecture. Then it builds
`bin/la-boiste`, which embeds the files. A plain `go build ./cmd/la-boiste` works too, but without
the file of the Host architecture the binary cannot start a sandbox: it stops with
`no lbguest binary (run: mise run build)`.

## Mise tasks

CI does not call a tool directly: the central workflows run the tasks of [`.mise.toml`](.mise.toml).
A green local run is what a pull request goes through. `mise tasks` lists all the tasks.

| Task                      | What it does                                                                   |
| ------------------------- | ------------------------------------------------------------------------------ |
| `mise run build`          | Builds the two `lbguest` files, then `bin/la-boiste`                           |
| `mise run test`           | Unit tests (`go test ./...`), no MicroVM                                       |
| `mise run test:vm`        | The Host services in a real MicroVM, then `examples/host-engine/acceptance.sh` |
| `mise run test:mcp-vm`    | The MCP servers on real MicroVMs                                               |
| `mise run test:e2e`       | The CLI against a real MicroVM, as a user runs it, then `test:vm`              |
| `mise run lint`           | `rtunk check .` on every file, then `ci:lint`                                  |
| `mise run lint:fix`       | `rtunk check --fix .`                                                          |
| `mise run ci:lint`        | `golangci-lint`, then `go vet` with and without the tags `vm` and `e2e`        |
| `mise run ci:build`       | Same as `build`                                                                |
| `mise run ci:test`        | `go test -race` with a coverage profile (`coverage.txt`)                       |
| `mise run ci:coverage`    | Fails under the coverage floor, from the `coverage.txt` of `ci:test`           |
| `mise run ci:commitlint`  | Checks the commit messages (`-- --from <sha> --to <sha>`)                      |
| `mise run security:audit` | `govulncheck ./...`                                                            |
| `mise run ci`             | `ci:lint`, `ci:build`, `ci:test`, `ci:coverage`: the gate before a release     |

The `experimentations:*` tasks and the default task (`mise run`) run the experiments of
[docs/experimentations](docs/experimentations). Each series has its own `mise.toml`.

## Tests

Run these before you open a pull request:

```bash
mise run ci
mise run lint
```

The VM tests need real MicroVMs. `go test ./...` and CI do not run them: the CI runners have no
msb. Run them on a Host with msb when the change touches a MicroVM, the Daemon, a service of the
Daemon or the CLI flow:

```bash
mise run test:e2e      # also runs test:vm
mise run test:mcp-vm
```

Each new feature and each bug fix adds or changes the automated tests of that behavior in the
same pull request. A fix starts with a test that fails without it. Some tests compare output with
golden files in `testdata/`: read the test to know how to update them.

## Lint

`mise run lint` runs two steps:

1. `rtunk check .`: [rtunk](https://github.com/axnic/rtunk) with
   [`.rtunk/rtunk.yaml`](.rtunk/rtunk.yaml). It runs `markdownlint`, `yamllint`, `taplo`,
   `git-diff-check` and the security scanners (`osv-scanner`, `grype`, `checkov`, `trufflehog`).
   The first run downloads them.
2. `ci:lint`: `golangci-lint` 2.16.0 with [`.golangci.yml`](.golangci.yml), then `go vet`. rtunk
   does not run `golangci-lint`: its Go runtime turns off cgo, and the microsandbox SDK needs cgo
   to type-check. The rules of `.golangci.yml` are in
   [Code layout](docs/code-layout.md#lint-and-layout-rules).

`rtunk fmt <path>` runs the formatters (`gofmt`, `prettier`). `prettier` does not format the
Markdown of `docs/` and `examples/`: their tables stay compact.

## Where to add a change

[Code layout](docs/code-layout.md) gives the role of each package, the rules of the dependency
direction, and where to add a CLI command, a diagnostic check, a kind of change in the plan, a
service of the Daemon or a rendered view.

## Documentation

- The documents in [docs/](docs) follow [Diátaxis](https://diataxis.fr): a tutorial, a how-to
  guide, a reference or an explanation. One fact has one place.
- The text is in Simplified Technical English (ASD-STE100): short sentences, one instruction in
  each sentence, the active voice, and the same word for the same thing. The words are in the
  [Glossary](docs/glossary.md).
- A change to a command, a flag or a key of `Boistefile.cue` changes its document in the same
  pull request.
- A document states facts. The verification status of each statement is in
  [Verification status](docs/verification.md): update it when you verify or change a statement.

## Commit conventions

Each commit follows [gitsym](https://github.com/axnic/gitsym): `type[scope]: Subject`.

- The type is a symbol: `+` Add, `-` Remove, `~` Improve, `!` Fix, `=` Refactor, `^` Bump, `>`
  Move, `<` Revert, `@` Docs, `$` Security, `?` Experiment, `*` Wildcard. `+!`, `~!` and `-!`
  mark a breaking change.
- The scope is mandatory, in brackets. The list is in [`.commitlintrc.js`](.commitlintrc.js).
- The subject is imperative, in sentence case, with no full stop. The header has at most 100
  characters.
- The body starts with a capital letter. Its lines have at most 80 characters. A blank line comes
  before the footer.

`mise run ci:commitlint -- --from origin/main --to HEAD` checks your commits.

A commit made with an AI assistant has an `Assisted-by: <tool>` trailer. It does not have a
`Co-Authored-By:` trailer for the tool: a tool is not a co-author. commitlint does not check the
trailers. The review does.

Each commit is signed (`git commit -S`, with GPG or SSH). Do not add `--signoff` for an AI
assistant.

## Continuous integration and releases

The CI workflows are reusable workflows of [axnic/.github](https://github.com/axnic/.github). The
callers in [`.github/workflows/`](.github/workflows) are generated by Terraform and are named
`<triggers>.<action>.yaml`. Do not edit them here.

| Action      | Runs                                                                      |
| ----------- | ------------------------------------------------------------------------- |
| `qa`        | `ci:lint`, rtunk and the commit messages                                  |
| `test`      | `ci:build`, `ci:test` and `ci:coverage` when Go files change              |
| `osv`       | OSV-Scanner on the lockfiles                                              |
| `scan`      | CodeQL                                                                    |
| `audit`     | `security:audit`, every day                                               |
| `scorecard` | OpenSSF Scorecard, every week                                             |
| `review`    | AI review of a pull request (PR-Agent). Its answers do not block a merge. |
| `welcome`   | A comment on the first pull request of an external contributor            |
| `release`   | The release, run manually                                                 |

To make a release, run Actions, Release, Run workflow on `main`. Give `bump` (`auto`, `patch`,
`minor` or `major`), or `manual` with an exact `version` (for example `0.1.0` or `0.1.0-rc.1`).
The workflow runs `mise run ci`, pushes the tag and makes a draft release with its notes. Then
GoReleaser builds the `darwin/arm64`, `linux/arm64` and `linux/amd64` archives from
[`.goreleaser.yml`](.goreleaser.yml), with the checksums signed by cosign, an SBOM and a SLSA
build provenance. The maintainer reviews the draft and publishes it. The build runs on Linux: zig
cross-builds the cgo part (see [Code layout](docs/code-layout.md#tooling-and-release)).
[SECURITY.md](SECURITY.md#verify-a-release) shows how to verify a release.

## Submit a change

1. Fork the repository and make a branch from `main`.
2. Make the change and its tests. Run the commands of [Tests](#tests) while you work.
3. Commit with the conventions above.
4. Open a pull request against `main` with the template
   ([`.github/PULL_REQUEST_TEMPLATE.md`](.github/PULL_REQUEST_TEMPLATE.md)).
5. CI runs the lint, the commit check, the build and the tests on the pull request.

## License

When you contribute, you agree that your contribution is published under the
[MIT license](LICENSE).
