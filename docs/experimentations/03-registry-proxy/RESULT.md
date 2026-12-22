---
titre: POC - Results of the registry proxy in Go
statut: one run done, 13 PASS, 0 FAIL
date: 2026-12-18
auteur: Alexandre
---

# POC - Results of the registry proxy in Go

> [!SUCCESS] \
> One run gave 13 PASS, 0 FAIL, 0 PARTIAL and 0 SKIP.
> A micro-VM with no registry credential ran `docker`, `podman` and `buildah` pull and push through the proxy.
> The run used fakes and a local `registry:3`, not real registries. See [section 6](#6-limits-of-this-run) and [section 8](#8-conclusion).
> The goal and the limits of the tests are in [README.md](README.md). The tests are in [DESIGN.md](DESIGN.md).

## 1. Context of the run

One run, on one Mac Apple Silicon. The files in `results/proxy/` are the source of all numbers. The results have no statistics.

| Item | Value |
|---|---|
| Date | 2026-12-18 |
| Host | Mac Apple Silicon (aarch64), macOS Darwin 27.2.0 |
| Runs | 1 (92 s for the 13 experimentations) |
| Go | 1.27.5 |
| `go-containerregistry` | v0.22.1 |
| `cue` | `cuelang.org/go` v0.18.1 |
| `microsandbox` | 0.8.5 (CLI `msb` and Go SDK) |
| `docker` | 29.10.2 (image `docker:29.10.2-dind`, in the micro-VM) |
| `podman` | 6.2.1 (image `quay.io/podman/stable`, in the micro-VM) |
| `buildah` | 1.46.1 (image `quay.io/buildah/stable`, in the micro-VM) |

## 2. Counts

13 PASS, 0 PARTIAL, 0 SKIP, 0 FAIL. There is no T11. The result scan is T14.

## 3. Status of each experimentation

For T9 and T10, PASS means that the test saw the expected behavior ([result rules](DESIGN.md#111-result-rules)).

| ID | Name | Domain | Status | Duration (ms) |
|---|---|---|---|---:|
| T1 | config-parse | template | PASS | 605 |
| T2 | anonymous-pull | pull | PASS | 5503 |
| T3 | private-registry | pull | PASS | 17532 |
| T4 | push | push | PASS | 1142 |
| T5 | isolation | isolation | PASS | 3097 |
| T6 | no-leak | secrets | PASS | 1319 |
| T7 | cli-auth | auth | PASS | 14489 |
| T8 | footprint | footprint | PASS | 3132 |
| T9 | secrets-only | secrets | PASS | 1173 |
| T10 | mtls-proxy | auth | PASS | 3754 |
| T12 | podman | clients | PASS | 12558 |
| T13 | buildah | clients | PASS | 27735 |
| T14 | result-leaks | secrets | PASS | 10 |

## 4. Key measures

| Measure (T8, unless stated) | Value |
|---|---:|
| T2: `docker pull alpine:3.21` in the VM (ms) | 1513 |
| Standalone binary / stripped (MiB) | 23.8 / 16.2 |
| Go packages / not from the standard library / modules | 379 / 161 / 19 |
| Same, `internal/proxy` only | 224 / 21 / 7 |
| Idle RSS of the standalone proxy, empty template (MiB) | 17.4 |

## 5. What the results show

- A VM whose only egress is the proxy pulls `alpine` with the digest of Docker Hub, also for `linux/amd64` (T2).
- `docker pull registry.example.com/team/app:v1` works with no `docker login`. The registry password was not found in the scanned VM directories (T3).
- `team/*`, an exact name and `*` allow the push. Other pushes and `DELETE` are refused with no write to the upstream (T4).
- The VM cannot connect to Docker Hub or to a host port that has no rule (T5).
- No registry secret was found in the VM, the client errors, the headers and bodies of all proxy responses, or the proxy log. Each scan of T6 found its planted control. T7 found no command token there either.
- After a token expires, the command runs again once, for pull and for push, also in the middle of a layer upload (T7).
- `podman` 6.2.1 pulls with and without a configured registry, and pushes inside the glob. A push outside the glob and a pull with no proxy token (407) fail (T12).
- `buildah` 1.46.1 pulls, builds `FROM` a private image with a `RUN` step, and pushes inside the glob. A push outside the glob and a pull with no proxy token (407) fail. The proxy token is not in the config, history or layers of the pushed image (T13).
- With `http_proxy = false`, `podman run`, `podman build`, `buildah build` and `buildah run` got no proxy variable and no token (T12, T13). `docker run` and `docker build` got none with the proxy in `daemon.json` only (T2). Each test has a positive control that sees the token. The setup is in [DESIGN.md](DESIGN.md#42-vm-client-setup).
- In T13, `wget` and `apk` in a `RUN` step to hosts that are not registries failed, with and without the proxy variables. With the variables, `apk` reached the proxy and failed on the certificate, because `RUN` has no proxy CA.
- T9: `microsandbox` secrets with no proxy keep the long password out of the VM. But with a Bearer registry, the VM got a token with push scope and pushed.
- T10: **an earlier claim about mTLS was false.** With `dockerd` 29.10.2 and the containerd image store, `dockerd` presents a client certificate to an `https://` proxy in these cases:
  - A certificate in `/etc/docker/certs.d/_default/` is presented for any registry, Docker Hub included.
  - A certificate in `certs.d/<registry>/` is presented for that registry only.
  - A certificate in `certs.d/<proxy address>/` is not presented.
  - The private key of a client certificate would live in the VM, as the token does.
  - The author keeps the token and does not use mTLS: see [DESIGN.md](DESIGN.md#8-alternatives-considered).
- No registry secret and no proxy token was found in the result files (T14).

## 6. Limits of this run

- One run, no statistics.
- The registries are fakes (`internal/fakeup`) and one local `registry:3`. The only real registry is Docker Hub, anonymous. The limits of the tests by design, T9 and T10 included, are in [README.md](README.md#3-scope-and-limits-of-the-tests). Other known gaps (real registries and an upload with an expired token, the IPv6-only host, the flaky `RUN` step, the unit tests) are in [DESIGN.md](DESIGN.md#7-lifetimes-caches-and-timeouts).
- No test waits for the life of the CA or of the VM ([lifetimes](DESIGN.md#72-certificate-vm-and-proxy)).

## 7. Security and operation limits

Security:

- "No other path to registries" is true only with a deny-by-default VM network. A VM with general internet access can go around the proxy.
- The VM trusts the CA of the proxy. Thus the proxy can read the registry traffic of the VM. This is interception by design. The VM uses the proxy for all the HTTPS traffic of `dockerd`, `podman` or `buildah`.
- A local process that has the proxy token can use the proxy.
- A process in the VM that can use `dockerd`, `podman` or `buildah`, or read the proxy token, can push to the permitted repositories. A VM can overwrite existing tags.
- A VM can pull all that a credential can read.
- Do not run a template from an untrusted source. It can send an `env` or `fnox` secret to a URL of its choice. Only `ghcr` and `gcr` restrict the URL.
- A registry selects its Bearer token server. That server receives the credential.
- A redirect or a token server on a private or `http` host is not supported: see the [request rules](DESIGN.md#51-one-request).

Operation: these limits are in [DESIGN.md](DESIGN.md#7-lifetimes-caches-and-timeouts). They are the full upload session table, the wait while a command renews a credential, the missing timeouts and connection limit, the missing supervisor, and the 365-day life of the CA.

## 8. Conclusion

In this run, all 13 experimentations passed. The tests showed that:

- A VM with no registry credential pulls with `docker`, `podman` and `buildah`, and pushes only inside the globs, through the proxy.
- No registry secret and no proxy token was found where the tests looked.
- The credentials from `fnox`, `gh` and `gcloud` (fakes) are renewed after a 401.
- The proxy is small: a standalone binary of 23.8 MiB (16.2 MiB stripped), with 17.4 MiB idle RSS.
- `microsandbox` secrets alone cannot enforce a push rule (T9).

The data does not cover real registries, Linux, `skopeo`, `containerd` or `buildkit` as clients ([README.md](README.md#3-scope-and-limits-of-the-tests)). One run on one Mac is not a measured proof. The choices kept for the next steps are in [README.md](README.md#2-decision-recap).
