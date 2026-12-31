# Security policy

## Report a vulnerability

Report a vulnerability privately through
[GitHub Security Advisories](https://github.com/axnic/la-boiste/security/advisories/new). Do not
use a public issue, a discussion or a pull request. The advisory is private between the reporter
and the maintainer. Nothing becomes public before a fix is available and the disclosure is
coordinated.

Give this data:

- The version (`la-boiste --version`) or the commit, the operating system and the processor
  of the Host, and the msb version.
- The steps to reproduce, with the exact command and the `Boistefile.cue`.
- The effect: access to the Host, to a secret, to a service of the Host or of the local network,
  or a path around the network filter.

La boiste has one maintainer. There is no response time guarantee. On a best-effort basis, the
maintainer:

- acknowledges a report within 7 days,
- gives a first assessment (accepted or not, and the severity) within 30 days,
- tells the reporter when a fix is ready, before the disclosure.

## How fixes are announced

A fix comes in a new release. The release notes on the
[Releases page](https://github.com/axnic/la-boiste/releases) name the fix. For a vulnerability,
the maintainer publishes a
[GitHub Security Advisory](https://github.com/axnic/la-boiste/security/advisories) when the
release is out. To get the announcements, watch the releases or the security advisories of the
repository on GitHub.

## Scope

In scope: what goes out of the sandbox MicroVM to the Host, a path around the egress allow list,
a secret value that enters a MicroVM, a file or a log when the documentation says that it does
not, the sockets of the Daemon, the SSH agent, the MCP service and the registry proxy.

Out of scope: the accepted choices and limits in
[Known limits](docs/security/limits.md), and the
vulnerabilities of msb (microsandbox), of the images and of the third-party tools. Report those
to their projects.

## Supported versions

La boiste is before `v1.0`. Fixes land on `main` and ship in the next release. There is no release branch and no
backport to older tags.
`la-boiste --version` shows the release tag of a release binary and `dev` for a local build.

## Verify a release

The Release workflow on GitHub Actions builds each release, never the computer of a
maintainer. It tags the commit, builds the archives with GoReleaser and attaches them to the
[Releases page](https://github.com/axnic/la-boiste/releases). Each release has these files next
to the archives:

- `checksums.txt` and `checksums.txt.sigstore.json`: the SHA256 of each archive, signed keyless
  with [cosign](https://docs.sigstore.dev) (Sigstore). The signature is bound to the identity of
  the Release workflow file on `refs/heads/main`, not to a long-lived key and not to the tag: the
  workflow runs from `main` and checks out the tag that it made.
- `*.sbom.json`: the SBOM of each archive, made by [syft](https://github.com/anchore/syft).
- A [SLSA build provenance](https://slsa.dev) attestation for each archive, stored on GitHub.

```bash
# 0. Download the archive, the checksums and their signature (here: macOS, Apple Silicon)
TAG=$(gh release view -R axnic/la-boiste --json tagName -q .tagName)
gh release download "$TAG" -R axnic/la-boiste -p "la-boiste-$TAG-darwin-arm64.tar.gz" -p 'checksums.txt*'

# 1. A Release workflow of this repository signed the checksums
cosign verify-blob checksums.txt --bundle checksums.txt.sigstore.json \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity 'https://github.com/axnic/la-boiste/.github/workflows/workflow_dispatch.release.yaml@refs/heads/main' \
  --certificate-github-workflow-repository axnic/la-boiste

# 2. The archive agrees with the signed checksums
shasum -a 256 --ignore-missing -c checksums.txt

# 3. That workflow built the archive from this repository (<os>-<arch>: darwin-arm64, linux-arm64 or linux-amd64)
gh attestation verify la-boiste-<tag>-<os>-<arch>.tar.gz -R axnic/la-boiste \
  --signer-workflow axnic/la-boiste/.github/workflows/workflow_dispatch.release.yaml
```

Step 1 needs [cosign](https://docs.sigstore.dev/cosign/system_config/installation/), and step 3
needs the [GitHub CLI](https://cli.github.com) (`gh`). Step 2 alone checks the archive against
`checksums.txt`, but it does not prove who made `checksums.txt`. Step 3 binds the archive to this
repository and to the Release workflow.

Do not use a release that fails one of these steps. Report it as a vulnerability.

## Checks on the repository

These workflows run on GitHub Actions. They come from
[axnic/.github](https://github.com/axnic/.github), and each caller pins them by commit SHA.

- CodeQL static analysis, on each pull request, on each push to `main` and each day.
- [OSV-Scanner](https://google.github.io/osv-scanner/) on the lock files, on each pull request, on each
  push to `main` and each week.
- `govulncheck` on the Go dependencies (`mise run security:audit`), each day.
- [OpenSSF Scorecard](https://scorecard.dev), each week.
- [Renovate](https://docs.renovatebot.com) opens the dependency updates (`renovate.json`).

The Release workflow pins its actions by commit SHA.
