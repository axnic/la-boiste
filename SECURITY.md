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
not, the sockets of the Daemon, the SSH agent, the MCP aggregator and the registry proxy.

Out of scope: the accepted choices and limits in
[About the security model](docs/security-model.md#accepted-choices-and-limits), and the
vulnerabilities of msb (microsandbox), of the images and of the third-party tools. Report those
to their projects.

## Supported versions

La boiste is before `v1.0`. Only `main` gets fixes. There is no release branch and no backport.
`la-boiste --version` shows the release tag of a release binary and `dev` for a local build.

## Verify a release

The Release workflow on GitHub Actions builds each release, never the computer of a
maintainer. It tags the commit, builds the archives with GoReleaser and attaches them to the
[Releases page](https://github.com/axnic/la-boiste/releases). Each release has these files next
to the archives:

- `checksums.txt` and `checksums.txt.sigstore.json`: the SHA256 of each archive, signed keyless
  with [cosign](https://docs.sigstore.dev) (Sigstore). The signature is bound to the identity of
  the workflow, not to a long-lived key.
- `*.sbom.json`: the SBOM of each archive, made by [syft](https://github.com/anchore/syft).
- A [SLSA build provenance](https://slsa.dev) attestation for each archive, stored on GitHub.

```bash
# 1. A Release workflow of this repository signed the checksums
cosign verify-blob checksums.txt --bundle checksums.txt.sigstore.json \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity-regexp '^https://github\.com/axnic/\.github/\.github/workflows/go\.publish\.yaml@(refs/heads/main|[0-9a-f]{40})$' \
  --certificate-github-workflow-repository axnic/la-boiste

# 2. The archive agrees with the signed checksums
shasum -a 256 --ignore-missing -c checksums.txt

# 3. That workflow built the archive from this repository
gh attestation verify la-boiste-<tag>-darwin-arm64.tar.gz -R axnic/la-boiste \
  --signer-workflow axnic/.github/.github/workflows/go.publish.yaml
```

The caller of the Release workflow pins `go.publish.yaml` by its commit SHA. The regular
expression accepts that SHA, or `main`.

Do not use a release that fails one of these steps. Report it as a vulnerability.
