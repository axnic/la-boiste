# Test results and measures of other pages

Sections copied on 2026-12-30 from pages of the documentation of that date.

## Test results: `docs/sandbox/network/strict-mode.md`

Verified 2026-12-23, msb 0.8.5, Apple Silicon Host. The sandbox was built from the working tree, in auto mode, with the rules `github.com:22`, `chat.shazow.net:22`, `towel.blinkenlights.nl:23`, `imap.gmail.com:993` and `time.cloudflare.com:123/udp`, and the 443 rules of GitHub.

| Test | Rule | Strict off (auto) | Strict on |
|---|---|---|---|
| HTTPS `api.github.com` | Yes | HTTP 200 | HTTP 200 |
| HTTPS `example.org` | No | Refused (curl exit 6) | Refused |
| SSH to `chat.shazow.net:22` and `git@github.com:22` | Yes | The server answers and the handshake starts (`Permission denied (publickey)`: the sandbox has no key) | `Connection established`, then `Connection closed by remote host` (`kex_exchange_identification`) |
| PostgreSQL `hh-pgsql-public.ebi.ac.uk:5432` (`SSLRequest`) | Yes (domain rule) | The server answers `N` | The connection is closed |
| SSH to `gitlab.com` | No | `Could not resolve hostname` | Same |
| Telnet `towel.blinkenlights.nl:23` | Yes | The stream arrives | No data |
| Port 80 on the same host | No | No data | No data |
| IMAPS `imap.gmail.com:993` | Yes | Works, with the real certificate of Google | Fails like SSH |
| IMAPS `imap.mail.yahoo.com:993` | No | Refused | Refused |
| NTP `time.cloudflare.com:123/udp` | Yes | Reply of 48 bytes | No reply |
| NTP `time.google.com` | No | Name not resolved | Name not resolved |
| SSH, `allow@104.131.112.139:tcp:22` (IP rule) | Yes | Works | Works |
| NTP, `allow@162.159.200.123:udp:123` (IP rule) | Yes | Works | Works |

The strict-on failure also happens with the bare msb CLI (`msb run <image> --no-net --net-rule "allow@chat.shazow.net:tcp:22"`), so it is a behaviour of msb, not of la boiste. `--no-dns-rebind-protection` changes nothing for it.

Git over SSH: the authentication and the push work with the declared key (see How to sign commits). PostgreSQL (port 5432, `SSLRequest` message to `hh-pgsql-public.ebi.ac.uk`) is verified 2026-12-23, msb 0.8.5: with a domain rule, the server answers `N` with strict off and the connection is closed with strict on. `N` means that this server has no TLS: PostgreSQL with TLS is not known. An IP rule (`193.62.192.243:tcp:5432`) gets the answer with strict on. A full SQL login is not known. Only `#ssh: true` of a forge helper adds port 22 (strict mode off). The helper alone opens HTTPS only. HTTPS with a token is the documented and easiest path for `git`.

## What was tested: `docs/sandbox/how-to-use-a-private-registry.md`

Run on 2026-12-23 (msb 0.8.5), in a MicroVM of a managed image, with the CLI code that writes the files and starts the sandbox. The registries were echo servers that are allowed by `allowOutbound`: `httpbin.org` (the default entry) and `postman-echo.com` (a scoped entry), each with its own token.

- npm 11: `npm config get registry` and `npm config get @echo:registry` gave the two URLs of the `.npmrc`. The variable held `LB_PH_REGISTRY_HTTPBIN_TOKEN`, not the token. `npm view lodash` sent `Authorization: Bearer LB_PH_REGISTRY_HTTPBIN_TOKEN` to `httpbin.org`, and the echo showed `Authorization: Bearer <the real token>`. `npm view @echo/foo` went to `postman-echo.com` with the placeholder of the second token, and not with the first.
- Yarn 4.19: `yarn npm info lodash` read the `.yarnrc.yml` and sent the same header. The echo showed the real token.
- pnpm 12: `pnpm config get registry` gave the URL of the `.npmrc`, and `pnpm add lodash` sent its request to that host. The header of that request was not seen.
- cargo: `cargo search --registry <name>` read the index URL of the `config.toml`.

Not known: the header that pnpm and cargo send with a token, Bun (not installed in the test), a registry that wants a scheme other than `Bearer` (msb replaced the placeholder in a `Bearer` header), a real private registry, and the variables of pip, uv and Go inside a MicroVM.

## Tested: `docs/library/mise.md`

Tested on a real MicroVM (msb 0.8.5, 2026-12-23): a managed image built with BuildKit on a closed build network (Node.js with mise, the `claude` harness, a Git identity, Podman) from this library. In the started sandbox, these worked: the tools and the shell activation (the mise shim for `node`, `claude`, the Podman wrapper, `NODE_EXTRA_CA_CERTS`), `/etc/gitconfig` with the signing key, `/etc/ssh/ssh_known_hosts`, the step `podman-prepare` (tmpfs on the storage of containers) and `podman --version`. A Java image with Maven: `mvn dependency:get` failed before the step `java-ca` and worked after it, and the step is idempotent (run twice). 24 golden Dockerfiles check the output of the library (`internal/config/testdata/mise-golden`).

Not run: the Docker variant on a real build, the signing test `TestVMSigning` (it needs the `lbguest` binary), and the registry proxy wiring end to end after this change.

The Dockerfile of the library is the same for `mise.#Sandbox` and for `mise.#Image`: the 24 golden files did not change when `mise.#Sandbox` was added. The build and the start of a sandbox through `mise.#Sandbox` and the `#use` of products: see Verification.

```cue
import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "build"
volumes: claude: {kind: "dir"}
sandbox: mise.#Sandbox &
	(agentic.claude & {#state: volumes.claude}).#use &
{
	#mise: tools: node: "22"
	#mise: packages: libatomic: true
}
```

## Measures: `docs/sandbox/ref/resources.md`

With msb 0.8.5 and the default resources (2 CPUs, 2G).

| Measure | Value |
|---|---:|
| Start, no engine, from the command to `ready` | 0.5 s |
| Start, with `docker` | 1.7 s |
| First SSH command | about 0.2 s |
| Stop, no engine | 0.4 s |
| Stop, with `docker`, no agent process | 1.4 s |
| Memory used in the sandbox at idle, no engine | 35 MiB |
| Memory used in the sandbox at idle, with `docker` | 116 MiB |
| Resident memory of the MicroVM process on the Host at idle, no engine | about 180 MiB |
| Resident memory of the MicroVM process on the Host at idle, with `docker` | about 670 MiB |
| Image build, `claude` only | 67 s |
| Image build, 8 agent CLIs | 129 s |
| Rebuild of a stale image, with the layers in cache | 14 s |
| `disk` volume of 4 GiB on the Host, after the pull of `alpine` | about 12 MB allocated |

- The build times depend on the layers that the builder already holds.
- The disks of the builder grow on the Host: see Builder.

## Image sizes: `docs/sandbox/ref/image.md`

| Image | Archive size |
|---|---:|
| With `claude` and `node` | 418.8 MiB |
| With the 8 agent CLIs | 958.0 MiB |
| With `docker` and no agent CLI | 225.5 MiB |
| With `podman` and no agent CLI | 173.0 MiB |

To build a custom image, see Building your own sandbox image.

## Measured times: `docs/daemon/reference.md`

With msb 0.8.5 and the default resources.

| Event | Time |
|---|---:|
| Start with `docker` (the Daemon starts the engine) | 1.6 s |
| Start with no engine | 0.4 s to 0.6 s |
| `ready` again after a manual `msb stop`, with `docker` | 3.8 s |
| `ready` again after a manual `msb stop`, with no engine | 0.6 s |
| Stop, no engine | 0.4 s |
| Stop with `docker`, no agent process running | 1.4 s |
| Stop with a process that ignores TERM | about 34 s |
