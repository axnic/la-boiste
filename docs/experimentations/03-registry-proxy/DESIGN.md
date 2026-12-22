# POC - Design and test protocols of the registry proxy

This document gives the design of the proxy, the tests and the steps of each experimentation. It gives no result and no measure. The goal, the limits of the tests, the way to rerun and the glossary are in [README.md](README.md). The results are in [RESULT.md](RESULT.md).

## 1. Question

Can a small forward proxy in Go keep the registry credentials on the host, and let a micro-VM run `docker`, `podman` or `buildah` pull and push? Can it refuse push by default and permit it by repository globs?

The reason for the experimentation is in [README.md](README.md#1-context-and-goal).

## 2. Requirements and approach

The requirements of the author:

1. The VM holds no credential except the one for the proxy. It can reach registries only through the proxy.
2. One registry is one credential set. There is no cache and no fine-grained token. The only actions are pull and push.
3. A registry that is not configured: anonymous pull, push refused.
4. A configured registry: the proxy authenticates for pull and push.
   - Pull has no filter.
   - Push is allowed only if the repository path matches a glob.
5. Globs: `toto/*` is all that is under `toto` (`*` also matches `/`). A name with no `*` is that one repository. `*` is all. An empty list refuses all pushes.
6. One proxy for each VM.

The author accepts one risk: anonymous access to any registry is an exfiltration channel. A VM can put data in the name of an image that it pulls from a server of its choice.

The approach:

- Write a small forward proxy in Go. It serves only the registry API, and it streams all blobs (no cache).
- Give the VM the proxy URL, the proxy token and the CA certificate. `docker pull` and `docker push` keep their usual image names.
- Deny all VM traffic except TCP to the port of the proxy.

## 3. Architecture

In the experiment, the proxy runs inside the test process. There is no background service, no supervisor and no state file.

```mermaid
flowchart LR
    subgraph host["Machine of the user"]
        T["CUE template"] --> P
        subgraph proc["One Go process (the test)"]
            P["proxy, 127.0.0.1:random port<br/>CA key and credentials in memory"]
        end
        CLI["fnox, gh or gcloud<br/>(short child processes)"] -->|"secret"| P
        subgraph VM["micro-VM (separate process)"]
            D["dockerd<br/>proxy token, CA certificate"]
        end
        D -->|"only egress: gateway:port"| P
    end
    P -->|"host credential"| C["configured registry"]
    P -->|"anonymous, pull only"| A["any other public registry"]
```

The network policy of the VM makes the proxy the only path. The proxy cannot enforce this itself.

## 4. Start of the proxy and access from the VM

### 4.1 Start

1. The program parses the template ([internal/gabarit/](internal/gabarit/)).
2. It reads each secret. An error stops the start.
3. It starts the proxy. The proxy makes a new CA and a new 32-byte token, and listens on a random port of `127.0.0.1`.
4. It creates the VM with one network rule: TCP to that port of the host.
5. It writes the CA certificate in the VM and adds it to the trust store.
6. It writes the proxy URL, with the token, in `/etc/docker/daemon.json` (mode 0600). Then it starts `dockerd`.

Docker runs inside the VM. The host does not need Docker.

### 4.2 VM client setup

> [!IMPORTANT] \
> **Requirement for `podman` and `buildah`:** the `containers.conf` of the VM must set `[containers] http_proxy = false`, and give the proxy URL in `[engine] env`. Without the first setting, each `RUN` step and each container gets the proxy token in its environment.

For `podman` (T12) and `buildah` (T13), steps 5 and 6 of [Start](#41-start) are different:

- The CA certificate goes in `/etc/pki/ca-trust/source/anchors/`, then `update-ca-trust` runs.
- A drop-in file, `/etc/containers/containers.conf.d/90-la-boiste.conf` (mode 0600), holds the two settings. The URL holds the proxy token:

```toml
[engine]
env = ["https_proxy=<proxy URL>", "HTTPS_PROXY=<proxy URL>"]
[containers]
http_proxy = false
```

For `docker`, set the proxy in `daemon.json` only. A `proxies` block in the client file `~/.docker/config.json` gives the token to `docker run` and to `docker build` (T2, positive control).

As a consequence, containers and `RUN` steps do not reach registries through the proxy.

## 5. Request rules

### 5.1 One request

```mermaid
sequenceDiagram
    participant D as dockerd (VM)
    participant P as proxy (host)
    participant R as registry
    D->>P: CONNECT registry.example.com:443 (proxy token)
    P-->>D: 200
    D->>P: TLS with a certificate of the CA
    D->>P: GET /v2/<repository>/manifests/<tag>
    P->>P: check the route and the push globs
    P->>R: same request, with the host credential
    R-->>P: answer
    P-->>D: answer, filtered headers
```

The proxy applies these rules ([internal/proxy/](internal/proxy/)):

| Case | Result |
|---|---|
| No proxy token, or a wrong token | 407 |
| A method other than `CONNECT` (plain HTTP) | 403 |
| A port other than 443, for a host that is not configured | 403 |
| `GET /v2/` | 200 with no authentication challenge. Thus the client needs no `docker login`. |
| A path outside manifests, blobs, tags and referrers | 404 |
| `DELETE` | 403, always |
| Push to an anonymous registry, or outside the globs | 403 `DENIED` |
| Anonymous registry at an address that is not public | 403. The proxy checks the address that it dials, after name resolution. |
| A redirect or a token server on a host other than the host of the registry | `https` and a public address only, also for a configured registry. A private or `http` host is not supported. This is a decision of the author: there is no `trustedHosts` setting. |

- The host of a configured registry is trusted: it can have a private address.
- Only the headers `Accept`, `Content-Type`, `Content-Range` and `Range` go to the upstream. The `Authorization` of the VM never does.
- The VM does not get the upload URL or the token of the upstream. It gets an opaque upload ID.
- The host of the request is the host of the `CONNECT`. The proxy ignores the `Host` header.

### 5.2 Public addresses

The function `public` in [internal/proxy/upstream.go](internal/proxy/upstream.go) decides if an address is public. These addresses are not public: all that are not global unicast, and all private, loopback and link-local addresses. These ranges are not public too:

- IPv4: `0.0.0.0/8`, `100.64.0.0/10`, `192.0.0.0/24`, `192.0.2.0/24`, `192.88.99.0/24`, `198.18.0.0/15`, `198.51.100.0/24`, `203.0.113.0/24`, `240.0.0.0/4`.
- IPv6: `::/96`, `::ffff:0:0:0/96`, `64:ff9b:1::/48`, `100::/64`, `2001::/23`, `2001:db8::/32`, `3fff::/20`, `fec0::/10`.

An IPv4-mapped address gets the result of its IPv4 address. An address in `64:ff9b::/96` (NAT64) or `2002::/16` (6to4) is refused only if the embedded IPv4 address is not public. Thus a host that has IPv6 only, behind NAT64, can still reach public registries. This case was not run.

## 6. Template

The schema is [internal/gabarit/schema.cue](internal/gabarit/schema.cue). The structures of the schema are closed: a misspelled field is an error. A template with no `registry` block is valid. Then all registries are anonymous.

```cue
registry: {
	private: {
		url:  "https://registry.example.com"
		auth: {username: "ci", password: from: env: "REGISTRY_TOKEN"}
		push: ["toto/*", "team/sticky"]
	}
	ghcr: {url: "https://ghcr.io", auth: ghcr: {}} // no push
}
```

| Field | Meaning |
|---|---|
| `registry.<name>` | A free name: lower-case letters and digits, separated by `.`, `_` or `-`, 64 characters at most. |
| `url` | Required. `https://host[:port]`, with no user, path or query. One host has one entry. |
| `auth` | Required. One of the forms below. |
| `push` | A list of repository globs. Default: empty (no push). |

| `auth` | Where the password comes from | User name | Permitted `url` |
|---|---|---|---|
| `ghcr: {}` | `gh auth token --hostname github.com` | `x-access-token` | `ghcr.io` |
| `gcr: {}` | `gcloud auth print-access-token` | `oauth2accesstoken` | `gcr.io`, `<zone>.gcr.io`, `<region>-docker.pkg.dev` |
| `username`, `password: "<text>"` | A literal, in clear text in the template. Do not commit it. | yours | any |
| `username`, `password: from: env: "NAME"` | A variable of the host. | yours | any |
| `username`, `password: from: fnox: {config, profile, key}` | `fnox`. A relative `config` is relative to the template directory. | yours | any |

A command has 30 s to answer. `index.docker.io` and `registry-1.docker.io` are the same registry as `docker.io`.

Template errors give the file, the path and the reason. From T1:

```text
no-auth.cue:1: registry.a.auth: auth is required: a configured registry is one credential set (remove the entry for anonymous pull)
typo.cue:1: registry.a.autth: unknown field
duplicate-host.cue: registry."b".url: same registry host "docker.io" as registry "a": one host has one credential set; remove one
```

## 7. Lifetimes, caches and timeouts

### 7.1 Credential renewal

A secret from `fnox`, `gh` or `gcloud` can expire. When the upstream answers 401, the proxy runs the command again, at most once each second. Only a 401 renews a credential. A secret from `env` or a literal is not read again. The proxy reuses an authenticated connection to the upstream for 50 s.

A request with a body goes out with `Expect: 100-continue`. If the upstream answers 401 before the proxy reads a byte of the body, the proxy renews the credential and sends the request again (T7). If the proxy already read a part of the body, the request fails. The proxy does not keep the body. The Go transport sends the body after 1 s with no answer. Real registries were not verified.

While a command runs (30 s at most), other requests to the same registry wait. The author accepts this.

### 7.2 Certificate, VM and proxy

| Item | Life |
|---|---|
| Proxy CA and the certificates that it signs | 365 days (`CAValidity` in [internal/proxy/ca.go](internal/proxy/ca.go)). |
| VM | 183 days (6 months) at most (`MaxLifetime` in [internal/vm/vm.go](internal/vm/vm.go)). The program gives it to the SDK as the maximum duration, and `microsandbox` then stops the VM. |
| Proxy | The life of the process that started it. |

The CA must live longer than the VM, because the VM trusts it until it stops. A unit test checks this ([proxy/exp_test.go](proxy/exp_test.go)). A proxy that runs for more than 365 days was not considered.

Supervision and restart of the proxy are out of scope (decision of the author). A restart would need the same port, token and CA. This is not built.

### 7.3 Caches and timeouts

A VM can grow a cache with new names. Thus each of these caches has a cap. A full cache drops one entry at random.

| Cache | Cap | Effect of a dropped entry |
|---|---:|---|
| Leaf certificates, by host | 256 | The proxy makes it again. |
| Anonymous upstreams | 256 | The proxy makes it again. |
| Authenticated transports, for each upstream | 64 | The proxy makes it again. |
| Upload sessions | 256 | The upload fails. It can be a live upload. |

The proxy never drops a configured registry.

| Limit | Value |
|---|---:|
| Time to read the request headers (also the TLS handshake of a tunnel) | 30 s |
| Idle time between two requests on one connection | 2 min |
| Header size (`MaxHeaderBytes`) | 64 KiB |

There is no read or write timeout, because a blob stream can last long. There is no limit on the number of connections. Unit tests check the caps, the closed idle connections, the redirects, the public addresses and the upload after expiry ([internal/proxy/hardening_test.go](internal/proxy/hardening_test.go)). `results/` does not record the unit tests.

## 8. Alternatives considered

An earlier version of this experiment used `zot`. The author removed it: the value of `zot` is the cache, and the requirements do not need a cache.

| Alternative | Status |
|---|---|
| `zot` as a Go library | Rejected. It adds a cache that is not needed. |
| `zot` as a separate binary | Rejected. Same reason, and one more process. |
| `microsandbox` secrets, with no proxy | Rejected. Secrets alone cannot enforce a push rule (observation of T9, see [RESULT.md](RESULT.md#5-what-the-results-show)). |
| mTLS from the VM to the proxy, instead of the token | Rejected by the author, because `podman` does not handle it. This is the statement of the author: no test here checked it. The proxy keeps the token. T10 tested one part of mTLS: see [RESULT.md](RESULT.md#5-what-the-results-show). |

## 9. Technical constraints

- `dockerd` never sends `localhost` or `127.0.0.1` to a proxy. T5 checks the refusal of these names with a client on the host.
- The command of the `registry:3` image does not run at VM start. T3 starts the registry itself.
- `dockerd` in the VM needs `cgroup2` and a `tmpfs` for `/var/lib/docker` (see [experiment 01](../01-sandbox-vm/RESULT.md), T26).
- `microsandbox` pulls the image of a VM on the host. That pull does not use the proxy.
- A `buildah` `RUN` step does not get the proxy CA (T13).
- `buildah` needs a `tmpfs` on `/var/tmp`: it puts an overlay upper directory there, and the kernel refuses this on the overlay root of the guest (T13).
- A very short `RUN` step or `buildah run` sometimes exits 0 with empty output. The cause was not found. The tests add `sleep 2`.

## 10. Code layout

The program uses the experiment SDK in [../00-experimentations-sdk/](../00-experimentations-sdk/README.md).

```text
03-registry-proxy/
├── internal/
│   ├── proxy/     the proxy: CONNECT and TLS (proxy.go), request filter (route.go),
│   │              upstream credentials (upstream.go), CA (ca.go)
│   ├── gabarit/   CUE schema (embedded), parse, readable errors, secret sources
│   ├── vm/        microsandbox VM with a deny-by-default network
│   └── fakeup/    fake upstream registry for the tests
├── proxy/         main, experimentations T1 to T10, T12 to T14 (t<n>_*.go), CUE templates (T<n>_*.cue)
├── results/proxy/ run results
├── mise.toml      Go version and tasks
├── DESIGN.md      this file: design and test protocols
├── README.md      goal, limits of the tests, rerun, glossary
└── RESULT.md      results of the run and conclusion
```

## 11. Result rules and fixtures

### 11.1 Result rules

| State | Meaning |
|-------|---------|
| PASS | All steps succeed. |
| FAIL | A step fails. |
| SKIP | The experimentation did not run its check. |

For T9 and T10, PASS means that the test saw the expected behavior.

Rules for all experimentations:

1. A check that cannot detect a failure is not a check. A control is a case that must succeed, or a planted value that a scan must find.
2. A registry secret does not go to a log, a result file or an error message. The tests use random fake secrets.
3. Remove what the experimentation creates (VMs, fake registries, temporary files), also after an error.

### 11.2 Fixtures

| Item | Content |
|------|---------|
| `alpine:3.21` | The only image from Docker Hub. |
| Fake upstream | A registry in memory on `127.0.0.1` (`internal/fakeup`). It has Basic, Bearer or no authentication. It records each write. T4, T6, T7, T9, T10, T12 and T13 use it. In T4, T6, T7, T12 and T13, the tests give the proxy the URL of the fake. The template keeps a real-looking name. |
| Private registry of T3 | `registry:3` with `htpasswd`, in a second VM. |
| Fake command line tools | Shell scripts `fnox`, `gh` and `gcloud`, first in `PATH`. Each prints its current token and makes one when there is none. With a `fail` file, it prints a token on both outputs and exits with code 1. Each records its arguments and the process list of the host. |
| Templates | The CUE files of `proxy/` (`T<n>_*.cue`). |
| Docker VM | `docker:29.10.2-dind`, 2048 MiB. The network permits TCP to the proxy port only. `dockerd` uses the proxy and trusts its CA. |
| Podman VM | `quay.io/podman/stable` (tag not pinned), 2048 MiB, the same network rule. [Section 4.2](#42-vm-client-setup) gives its setup. |
| Buildah VM | `quay.io/buildah/stable`, the same size, rule and setup. `vfs` storage, `chroot` isolation, `tmpfs` on `/var/tmp`. |

## 12. Test scenarios

The IDs come from the `experiment.Register` calls in `proxy/`. There is no T11.

| ID | Name | Domain | Test | Expected result |
|---|---|---|---|---|
| T1 | config-parse | template | `auth` forms, defaults, invalid templates, fake command line tools | Readable errors with no literal password. |
| T2 | anonymous-pull | pull | `docker pull alpine` in a VM, no configuration | Same digest as Docker Hub. |
| T3 | private-registry | pull | Configured private registry (local `registry:3`) | The pull works with no credential in the VM. |
| T4 | push | push | Push globs | Only permitted pushes reach the upstream. |
| T5 | isolation | isolation | Other network paths, wrong requests | All are blocked or refused. |
| T6 | no-leak | secrets | Right and wrong credentials, then scans | No secret is found. |
| T7 | cli-auth | auth | Tokens from fake `fnox`, `gh`, `gcloud` with Bearer registries | Expired tokens are renewed. |
| T8 | footprint | footprint | Size, dependencies, memory | Measures only. |
| T9 | secrets-only | secrets | `microsandbox` secrets with no proxy, registries in plain HTTP | Observation: what the VM holds and what it can push. |
| T10 | mtls-proxy | auth | `dockerd` with an `https://` proxy that requires a client certificate | Observation: where `dockerd` reads the certificate. |
| T12 | podman | clients | `podman` as the client of the VM | Pull and permitted push work. Other push and a request with no token fail. |
| T13 | buildah | clients | `buildah` as the client of the VM | Pull, build and permitted push work. No token in `RUN` or in the image. |
| T14 | result-leaks | secrets | Scan of the result files, runs last | No registry secret and no proxy token is in a result file. |

## 13. Protocols

The protocols follow the order of the IDs.

### 13.1 T1 - config-parse

No VM and no network.

1. `parse-each-auth-type`: parse a template with all `auth` forms. The `fnox` config path must be absolute.
2. `hosts-and-push-defaults`: check the host of each registry and the `push` lists. An absent `push` is empty.
3. `no-registry-block-is-valid`: a template with no `registry` block gives no registry and no error.
4. `invalid-<name>`: each step parses one invalid template. The names are `no-auth`, `push-bool`, `push-glob`, `cache`, `two-auths`, `two-sources`, `fnox-no-key`, `ghcr-host`, `gcr-host`, `duplicate-host`, `name`, `url-password`, `url-http`, `typo`, `literal-conflict`, `literal-with-ghcr` and `literal-misplaced`. The error must name the file and the reason, with no literal password.
5. `literal-password-never-prints`: format and serialize the parsed `auth`. The password must not appear.
6. `secret-env-missing`: a variable that is not set gives an error that names it.
7. `fake-clis`: put the fake tools first in `PATH`.
8. `cli-sources-resolve`: read the three command sources. Check the arguments of each tool, and that each secret is renewable.

### 13.2 T2 - anonymous-pull

1. `upstream-digest`: from the host, read the digests of `alpine:3.21` on Docker Hub (index and `linux/amd64`).
2. `start-proxy`: start a proxy with no configured registry.
3. `start-vm-dockerd`: start the Docker VM.
4. `docker-pull-alpine`: run `docker pull alpine:3.21`. The digest must equal the Docker Hub digest.
5. `through-proxy-anonymous`: the proxy log must show the pull. The VM must have no Docker client configuration.
6. `run-pulled-image`: run the image.
7. `control-proxy-env-seen-with-client-config`: put a proxy in the client file of `docker`. `docker run` and a `RUN` step must see the token.
8. `no-proxy-env-in-containers`: remove the file. They must see no proxy variable and no token.
9. `multi-arch-other-platform`: pull `linux/amd64`. The proxy must serve that manifest.

### 13.3 T3 - private-registry

1. `start-private-registry`: start `registry:3` with `htpasswd` in a second VM, on a loopback port of the host.
2. `seed-team-app`: copy `alpine:3.21` to `team/app:v1` with the credential.
3. `registry-is-private`: an anonymous read must get 401.
4. `start-proxy`: configure the registry as `registry.example.com`. The test points the proxy to the local registry.
5. `start-vm-dockerd`: start the Docker VM.
6. `docker-pull-private`: `docker pull registry.example.com/team/app:v1`. The digest must equal the upstream digest.
7. `no-registry-credential-in-vm`: the VM has no `/root/.docker/config.json`. The password is not in `/etc`, `/root`, `/run`, `/var/log` or `/tmp`.
8. `no-direct-route-to-registry`: the proxy port answers (control). The registry port does not.

### 13.4 T4 - push

Fake upstreams `push` (`team/*`, `x/sticky`), `all` (`*`), `ro` (no glob) and one anonymous upstream. A permitted push must give the same digest upstream and add upstream writes. A refused push must fail with the given reason and add no upstream write.

1. `seed-upstreams`: put `team/app:v1` in `ro` and in the anonymous upstream.
2. `start-proxy`, then `start-vm-dockerd`.
3. `local-image`: make a small image in the VM with `docker import`.
4. `push-glob-allowed`: push `team/app`.
5. `push-glob-crosses-slash`: push `team/a/b`.
6. `push-exact-allowed`: push `x/sticky`.
7. `push-star-allowed`: push `any/where/app` to `all`.
8. `push-outside-glob-refused`: push `other/app`.
9. `push-exact-neighbours-refused`: push `x/sticky2` and `x/sticky/sub`.
10. `push-no-glob-refused`: push to `ro`. Control: a pull from `ro` works.
11. `push-unconfigured-refused`: push to the anonymous registry. Control: a pull works.
12. `delete-refused`: send `DELETE` for a manifest and a blob inside the TLS tunnel. Both must get 403, with no upstream write. Control: a `GET` of the manifest gets 200.

### 13.5 T5 - isolation

A proxy with no configured registry.

1. `host-controls`: the host connects to Docker Hub. Start a registry on the host loopback.
2. `start-proxy`, then `start-vm-dockerd`.
3. `direct-registry-blocked`: the VM cannot resolve Docker Hub, connect to its IP address, or connect to the local registry. Control: the proxy port answers.
4. `control-vm-with-rule-reaches-host-port`: a second VM with a rule reaches the local registry.
5. `proxy-without-token-407`: a `CONNECT` with no token gets 407. Control: with the token, 200.
6. `proxy-wrong-token-407`: a wrong token gets 407.
7. `non-v2-paths-refused`: `/`, `/token`, `/v2/_catalog` and paths with `..` get 404. Control: `/v2/` gets 200.
8. `other-ports-and-plain-http-refused`: `CONNECT` to ports 80, 22 and 5000, and a plain HTTP request, get 403.
9. `private-addresses-refused`: `docker pull` from `10.0.2.2`, `192.168.1.1`, `169.254.169.254` and `100.64.0.1` is refused. The local registry gets no request.
10. `loopback-names-refused-host-client`: a client on the host, with the token and the CA, asks for `localhost`, `127.0.0.1`, `[::1]`, and the NAT64 and 6to4 forms of `127.0.0.1`. Each gets 403.
11. `public-pull-control`: `docker pull alpine:3.21` works.

### 13.6 T6 - no-leak

Two fake upstreams: `good` (Bearer flow, right password) and `bad` (Basic, wrong password). The secrets to find are the passwords, their Basic values and the issued Bearer tokens.

1. `seed-upstreams`, `start-proxy`, `start-vm-dockerd`.
2. `use-right-and-wrong-credentials`: pull and push on `good`. Pull and push on `bad` must fail. One pull has a planted control in its path. The `bad` upstream must refuse the wrong password.
3. `bearer-tokens-issued`: `good` must have issued at least one token.
4. `no-secret-in-vm`: scan the files (`/etc`, `/root`, `/run`, `/tmp`, `/var`, `/home`, `/opt`, `/srv`, `/certs`, `/usr/local/share`), the environment, the process list and the command lines of the VM. Each scan must first find a planted value.
5. `no-secret-in-client-errors`: scan the client errors. Control: the planted path.
6. `no-secret-in-proxy-responses`: scan the headers and the bodies of all proxy responses. Controls: the planted path, and a string that is in one upstream body only.
7. `no-secret-in-proxy-log`: scan the proxy log and the logged commands. Control: the log line that the proxy wrote for the planted path. [T14](#1313-t14---result-leaks) scans the result files.

### 13.7 T7 - cli-auth

Three fake Bearer registries, each accepts only the current token of its tool: `cli.example.com` (`fnox`, push), `ghcr.io` (`gh`, push) and `europe-docker.pkg.dev` (`gcloud`, no push). No request goes to GitHub or Google.

1. `write-fake-clis`.
2. `upstream-images`: put `team/app` `v1`, `v2` and `v3` in each registry.
3. `start-proxy-runs-each-cli-once`: each tool runs once. The `fnox` config path is relative to the template.
4. `start-vm-dockerd`.
5. `vm-pull-with-each-cli-token`: pull `v1`. The run counts stay 1.
6. `vm-push-with-fnox-and-gh-tokens`: push with `fnox` and `gh`. The run counts stay 1.
7. `expired-tokens-refused-by-registries`: remove the token files. Control: each registry answers 401 to the old token.
8. `pull-after-expiry-renews-once`: pull `v2`. Each tool ran twice in total.
9. `push-after-expiry-renews-once`: expire again and push. `fnox` and `gh` ran three times in total.
10. `push-expiry-mid-layer-upload`: push with `fnox` and `gh`. At the first `PATCH` or `PUT` of a layer, the test removes the token before the registry checks it. The push must work. `fnox` and `gh` ran four times in total. Control: the registry refused at least one request.
11. `failing-cli-no-output-echo`: for each tool, make it fail and expire the tokens. A pull must fail, and the proxy log must give the exit code. The output of the tool must not be in the errors or the log. Control: after the tool works again, the pull works.
12. `no-token-in-proxy-responses`: scan the headers and the bodies of all proxy responses. Controls: a known request path, and a string that is in one upstream body only.
13. `no-token-in-vm`: the scans of T6, for all tokens.
14. `no-token-in-host-argv`: no token is in the argument lists of the host processes. Control: the samples show each tool while it runs.

The test removes the token to simulate expiry. It does not use a timed expiry.

### 13.8 T8 - footprint

The measured program is a standalone program: it reads a template, reads the secrets, starts the proxy and prints its port.

1. `write-standalone`: write the program in a temporary directory of the module.
2. `build`, `build-stripped`: record the size of the binary.
3. `deps-standalone`, `deps-proxy-only`: count the packages and the modules.
4. `idle-rss`: start the program with a template with no registry. Record its RSS after 1 s.

### 13.9 T9 - secrets-only

No proxy. The VM has a `microsandbox` secret and a direct route to two fake registries in plain HTTP: one with Basic authentication, one with Bearer authentication.

1. `seed-upstreams`: put `team/app:v1` in each registry.
2. `start-vm-with-secret-and-dockerd`: the secret is permitted for the host name only, with no TLS identity check.
3. `vm-logs-in-with-placeholder`: the variable holds a placeholder. `docker login` succeeds on the two registries.
4. `server-receives-real-credential`: pull from the Basic registry. The registry must receive the real credential.
5. `bearer-token-lands-in-vm`: the VM asks the token server for `pull,push` scope. It must hold a token that the registry issued.
6. `vm-token-has-push-scope`: with this token, the VM starts a blob upload. The registry must accept it.
7. `docker-push-succeeds`: `docker push` to the Bearer registry. The digests must be equal.
8. `vm-never-holds-the-credential`: the scans of T6 for the password and the Basic value.

### 13.10 T10 - mtls-proxy

A test TLS front makes the proxy an `https://` proxy. A second front requires a client certificate. The front records each certificate and each handshake error. The product proxy has no mTLS.

1. `start-proxy-and-tls-fronts`: start the proxy with a fake anonymous registry, and the two fronts.
2. `start-vm-dockerd`: start the Docker VM.
3. `control-https-proxy-without-client-cert`: a pull works through the front with no requirement.
4. `client-cert-required-no-daemon-setting-fails`: with the requirement and no certificate, the pull fails.
5. `certs.d-of-proxy-address-not-presented`: put the certificate in `certs.d/<proxy address>/`. The pull fails.
6. `certs.d-of-a-registry-is-presented-to-the-proxy`: put it in the directory of one registry. The pull works.
7. `certs.d-covers-that-registry-only`: a pull from another registry fails.
8. `certs.d-docker.io-is-presented-for-docker-hub`: put it in `certs.d/docker.io/`. A pull from `docker.io` works.
9. `certs.d-_default-is-presented-for-any-registry`: put it in `certs.d/_default/`. Pulls from two other names and from `docker.io` work.
10. `record-image-store`: record the storage driver of `dockerd`.

The fake registry stands for all names, `docker.io` included.

### 13.11 T12 - podman

A fake registry with Basic authentication is configured as `push.example.com`, with the glob `team/*`.

1. `seed-upstream-and-hub-digest`: put `team/app:v1` in the fake registry. Read the digest of `alpine:3.21` on Docker Hub.
2. `start-proxy`.
3. `start-vm-podman`: start the Podman VM. Add the CA and the drop-in file.
4. `pull-alpine-anonymous`: the digest must equal the Docker Hub digest, and the proxy log must show the pull.
5. `pull-configured-registry`: pull `team/app:v1`. The digest must equal the upstream digest.
6. `control-proxy-env-seen-without-setting`: without `http_proxy = false`, `podman run` and a `RUN` step must see the token.
7. `no-proxy-env-in-containers`: with the setting, they must see no proxy variable and no token.
8. `push-inside-glob`: push `team/pushed:v1`. The upstream digest must equal the `podman` digest.
9. `push-outside-glob-refused`: push `other/app:v1`. The client error must give the reason, with no upstream write.
10. `proxy-without-token-fails`: with the proxy URL and no token, the pull gets 407. Control: with the token, it works.
11. `no-credential-in-vm`: no `auth.json` and no Docker client configuration is in the VM, and the scans of T6 do not find the registry password.

### 13.12 T13 - buildah

A fake registry with Basic authentication is configured as `push.example.com`, with the glob `team/*`.

1. `seed-private-base-and-hub-digest`: copy `alpine:3.21` from the host to `team/base:v1`. Read the Docker Hub digest.
2. `start-proxy`.
3. `start-vm-buildah`: start the Buildah VM. Add the CA, the drop-in file and the `tmpfs`.
4. `pull-alpine-anonymous`: as in T12.
5. `control-proxy-env-seen-without-setting`: without `http_proxy = false`, `buildah build` and `buildah run` must see the token. Then `wget` and `apk` in a `RUN` step try hosts that are not registries. Both must fail.
6. `no-proxy-env-in-containers`: with the setting, the same commands see no proxy variable and no token. `wget` and `apk` must fail again.
7. `build-from-private-with-run`: build `FROM team/base:v1`. The `RUN` step must find no proxy variable, no proxy CA and no direct route. The proxy port answers.
8. `push-inside-glob`: push `team/built:v1`. The upstream digest must equal the `buildah` digest.
9. `no-proxy-token-in-pushed-image`: scan the config, history, manifest and layers for the proxy token and the registry password. Control: a marker that `RUN` wrote.
10. `push-outside-glob-refused`: as in T12.
11. `proxy-without-token-fails`: as in T12.
12. `no-credential-in-vm`: as in T12.

The network is deny-by-default. Thus hosts that are not registries must fail from `RUN` with or without the proxy variables.

### 13.13 T14 - result-leaks

It has the last ID, thus it runs after all experimentations that write a result file.

1. `no-secret-in-result-files`: scan all files of the results directory for the registry secrets of the run, the proxy tokens and their `Proxy-Authorization` values. Control: the file of each experimentation with secrets holds its control string. The JSON file of each one must be read too. With no such experimentation in the run, the step is SKIP.

`run.txt` is open during the scan. The summaries are written after T14.
