# Platforms

This document lists the Host platforms, the versions and the resources of la boiste. It also lists the known limits. The verification status of each item is in [Verification status](verification.md). The terms are in the [Glossary](glossary.md).

## Host

La boiste is designed for a UNIX Host: macOS or Linux. Only one platform is tested: macOS on Apple Silicon, with msb 0.8.5, on one machine. Linux is not tested.

| Platform | Designed for | Tested | Known gaps |
|---|---|---|---|
| macOS, Apple Silicon (arm64) | Yes | Yes. One machine, msb 0.8.5. | None known. |
| Linux, arm64 | Yes. msb needs KVM. | No | No release archive: build from source. |
| Linux, x86_64 | No | No | The guest files are for arm64 only: `lbguest`, the mise binary of the managed image and the goose harness. No release archive. |
| macOS, Intel (x86_64) | No | No | The msb Go SDK has no library for `darwin/amd64`, so the CLI cannot start msb. |
| Windows | No | No | The CLI uses UNIX process calls. |

| Item | Value |
|---|---|
| Root access on the Host | Not necessary |
| System service | None. The Daemon is not a `launchd` or `systemd` service. |
| Release archive | `darwin/arm64` only. On another Host, build from source (see [CONTRIBUTING](../CONTRIBUTING.md)). |

## Required software on the Host

| Software | Version | Use |
|---|---|---|
| msb (microsandbox) | 0.8.5 | Makes the MicroVMs. The CLI uses its Go SDK 0.8.5. |
| SSH client | An SSH client | Connects to the sandbox. |

This page owns the version of msb. La boiste is built and tested with msb 0.8.5 only. `la-boiste check` shows the version of `msb` on the Host, but it does not compare it with 0.8.5: another version passes the check. The behavior with another version is not known. The install steps are in the [README](../README.md#install).

## Sandbox

| Item | Value |
|---|---|
| Architecture of the guest | arm64. A custom image must be for `arm64` too. |
| Base image | Wolfi (`cgr.dev/chainguard/wolfi-base`), not pinned. See [Sandbox reference](sandbox/reference.md#image). |
| Agent user | `agent` |
| Final user of the image | `root` |
| Tools manager in the image | mise |
| Image builder | BuildKit, in a builder MicroVM |

## Agent CLIs

The image can contain the agent CLIs of a closed catalog of eight CLIs. The catalog and the install paths are in [Sandbox reference](sandbox/reference.md).

## ADE

| ADE | Status |
|---|---|
| Orca, server part and `orca` CLI, over SSH | Supported. The Orca server starts over `ssh -F <state directory>/ssh_config`. |
| Orca desktop application: adding the host in the interface | No `orca` CLI command adds an SSH target. Add the host in the interface. |
| Other ADEs | Unknown |

## Resources

| MicroVM | Default CPUs | Default memory |
|---|---:|---:|
| Sandbox | 2 | 2G |
| MCP server | 1 | 512M |
| Builder | 2 | 4G |

The root disk size is optional.

The measures (memory, disk, image sizes and durations) are in [Sandbox reference](sandbox/reference.md#measures). They are approximate. A full Host disk makes builds fail with errors that do not name the disk.

## Internet access of the Host for the first build

This section is a requirement on the network of the Host. A firewall or a proxy between the Host and the Internet must let the builder MicroVM reach the build domains.

With no `build.allowOutbound`, the build reaches the whole public Internet. With a list, the list is the whole list. La boiste adds no base list: the user writes each build domain. For a closed build of a managed image, the helper `boiste.mise` gives the domains in groups (see [Build hosts](boiste-library.md#build-hosts-mise)). These are the domains of a managed image with a harness from npm and the tools of `mise.tools`:

```text
cgr.dev
apk.cgr.dev
9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com
github.com
release-assets.githubusercontent.com
registry.npmjs.org
mise-versions.jdx.dev
nodejs.org
tuf-repo-cdn.sigstore.dev
```

The builder MicroVM also needs `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org`: it adds them to each closed build network itself. `9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com` is the Cloudflare R2 host of Chainguard: `cgr.dev` and `apk.cgr.dev` redirect the image layers and the apk files to it. Do not use `*.r2.cloudflarestorage.com`: any R2 account matches it, so a build step can send data to the R2 bucket of an attacker.

## Known limits

This is the full list of the known limits. Other pages give only the limits of their topic.

| Item | Limit |
|---|---|
| Git over SSH | Not verified. The egress filter works on HTTP and TLS. It can block SSH to a forge. |
| Agent sign-in | Not verified. The Claude domains come from the documentation of Claude Code. The sign-in token is in the volume of the agent: see [Secrets reference](sandbox/secrets.md#sign-in-of-an-agent-cli). |
| Linux state directory | `XDG_RUNTIME_DIR` is often a `tmpfs` that the system clears at logout. See [Daemon reference](daemon/reference.md#state-directory). |
| Versions of the agent CLIs and of the base image | Not pinned. See [Sandbox reference](sandbox/reference.md#image). |
| Secret placeholders | A placeholder works in HTTP headers only. A use that is not HTTP, for example `git` over SSH or a signature, cannot work with a placeholder. |
| TLS interception | On port 443 only. The behavior of a domain rule with another TLS port is not known. |
| Rules that are not domain names | The behavior of wildcard, CIDR, private address, UDP and SSH rules is not known. |
| A domain that resolves to a private address | The behavior is not known. `plan` cannot mark it. |
| A `sendTo` host that is a local HTTPS endpoint | Not possible. msb needs port 443 and the CLI has no option for an upstream CA. |
| Change of the egress allow list | msb applies the list only when it creates the sandbox. `la-boiste start` creates a new sandbox, with no image build (see [Change of the configuration](cli/commands.md#change-of-the-configuration)). Verified by unit tests only, not on a MicroVM. |
| Snapshots | La boiste has no snapshot command. |
| A client that pins a certificate | The TLS interception of msb can break it. |
| Two sandboxes on one `disk` volume | Not supported. This can corrupt the volume. |

## See also

- [About the technical choices](technical-choices.md)
- [Your first sandbox with Claude Code](getting-started.md)
- [Sandbox reference](sandbox/reference.md)
- [Verification status](verification.md)
