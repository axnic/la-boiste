---
titre: POC - Design and test protocols of the image features
statut: one run done after the fix round, 12 PASS, 0 FAIL
date: 2026-12-20
auteur: Alexandre
---

# POC - Design and test protocols of the image features

This document gives the design, the tests and the steps of each experimentation. It gives no result and no measure: they are in [RESULT.md](RESULT.md). The goal, the limits, the way to rerun and the glossary are in [README.md](README.md).

## 1. Question

Can the managed image of [experiment 06](../06-managed-image/DESIGN.md) give the agent container engines inside the sandbox? Can these engines use the registry proxy of [experiment 03](../03-registry-proxy/DESIGN.md), with no registry credential in the image and none in the VM?

The reason for the experimentation is in [README.md](README.md#1-context-and-goal).

## 2. Requirements and approach

The requirements of the author:

1. The field `features` of the CUE has one engine at most: `docker` or `podman`. `podman` has the option `rootless` (default true). The schema and its refused cases are in [section 4](#4-schema) (T1).
2. The generator writes the install steps of each feature in the Dockerfile. The output is deterministic. The build context holds no token, no CA and no proxy URL (T1).
3. The image builds and holds the engines and their builders. It holds no token, no CA and no proxy URL (T2).
4. `docker` with BuildKit runs as root in the VM. The agent uses it through the group `docker` (T3 to T6).
5. `podman` and `buildah` run rootless for the agent user (T7, T8). With `rootless: false`, `podman` runs in root mode: a root service, and the agent is a remote client (T11).
6. All registry traffic of the engines goes through the proxy. A push goes only to the allowed repositories (T4 to T9).
7. The VM has no direct route to a registry (T9).
8. A `RUN` step does not see the proxy token (T5, T7, T8, T11).
9. The VM has no registry credential. The documented limit of the proxy token is visible in a test (T10).
10. The results hold no secret (T12).

The approach:

- The generator of experiment 06 gets the field `features`. It adds install steps at the end of the Dockerfile.
- The image holds the software and the static configuration. The proxy setting is per instance, thus it is not in the image.
- A host program stands in for the future runtime. It starts the proxy of experiment 03, starts the sandbox from the image, and writes the proxy setting and the CA in the VM.
- For `podman` (both modes), the image also holds two wrappers for `podman` and `buildah` ([section 5.2](#52-feature-podman)).
- The program runs the engines as the agent, and checks the result with commands in the VM.

## 3. Architecture

```mermaid
flowchart LR
    subgraph host["Machine of the user"]
        P["proxy of experiment 03<br/>127.0.0.1:random port<br/>CA, token, registry credential"]
        subgraph VM["micro-VM from the managed image"]
            D["dockerd, containerd (root)"]
            R["podman, buildah (rootless, agent)"]
            S["podman service (root mode)"]
        end
        D -->|"only egress: gateway:port"| P
        R -->|"same rule"| P
        S -->|"same rule"| P
    end
    P -->|"host credential"| C["registry"]
```

The network policy of the VM makes the proxy the only path. The proxy cannot enforce this itself.

## 4. Schema

The schema of experiment 06 changes in one line. The field `builder` is removed, because each engine brings its builder.

```cue
features?: {docker!: {}} | {podman!: {rootless?: bool}}
```

The engine matrix (root, rootless, free software) is in the [decision recap of the README](README.md#2-decision-recap).

- `docker: {}` gives `dockerd`, `containerd` and BuildKit as the builder of `dockerd`. The client is `docker` with `docker buildx`.
- `podman: {}` gives `podman` and `buildah`. `podman` is rootless by default.
- `podman: {rootless: false}` gives the root mode.
- `rootless` on `docker` is refused, and a `rootless` that is not a bool is refused (T1).
- The structure is closed: an unknown key is an error. The field `builder` is an unknown key.
- The two features are mutually exclusive: one engine for each image. Both together and an empty `features` are refused by the CUE disjunction.
- Rootless applies only to `podman` and `buildah`. `docker` stays root.

## 5. Generator (build time)

The generator is `internal/gen`, a copy of experiment 06 with one change. The feature steps go at the end of the Dockerfile, after the harnesses. The BuildKit of the builder VM uses the native snapshotter, which copies the full parent for each step ([experiment 06](../06-managed-image/DESIGN.md#48-harnesses)). Big layers last cost nothing for later steps.

### 5.1 Feature `docker`

One `RUN` as root does `apk add --no-cache docker-29 mount`. The package `docker-29` brings the client, `docker buildx`, `dockerd`, `containerd`, `runc` and `iptables` as dependencies. The package `mount` is needed because the Wolfi base has no `mount`: the runtime mounts `tmpfs` and `cgroup2` ([section 6](#6-runtime-setup)).

The same step makes the group `docker` and adds the user `agent` to it.

### 5.2 Feature `podman`

Two parts, in this order. The generator splits the package lists: the common packages are `podman buildah fuse-overlayfs aardvark-dns mount`. The package `mount` is needed for the same reason as for `docker`.

1. `COPY --chmod=755 lb-wrap/ /usr/local/bin/`: the wrappers `podman` and `buildah` (see below). Both modes have them.
2. One `RUN` as root. It depends on the mode.

Rootless mode (default). The step adds the packages `slirp4netns just-newuidmap-newgidmap` to the common list, then:

- `chmod u+s /usr/bin/newuidmap /usr/bin/newgidmap`. The package `just-newuidmap-newgidmap` gives the helpers of rootless user namespaces (Wolfi has no `shadow-uidmap`). Its file capabilities (xattr) do not reach the sandbox through the BuildKit export and `msb load`, thus the generator sets the setuid bit.
- `/etc/subuid` and `/etc/subgid`: one range for `agent` (`agent:100000:65536`).
- `/etc/containers/registries.conf`: the unqualified search registry is `docker.io`. The file is static.

Root mode (`rootless: false`). The image is `lb-if-podman-root`. The step installs only the common list. It has no `slirp4netns`, no `newuidmap`, no `newgidmap`, no `/etc/subuid` and no `/etc/subgid`. Then:

- It makes the group `podman` and adds `agent` to it.
- `/etc/containers/registries.conf`: the same static file.
- `ENV CONTAINER_HOST=unix:///run/podman/podman.sock`. The `podman` CLI of the agent is a remote client of the root service.

`buildah` has no service. In root mode only root runs it: the agent cannot use it (T11 checks that it is denied).

The wrappers are two shell scripts, generated into the build context (`lb-wrap/`). They are first in `PATH` (`/usr/local/bin`). For the commands `build`, `bud`, `build-using-dockerfile`, `image build` and `buildx build`, a wrapper adds `--http-proxy=false`, then runs `/usr/bin/<tool>`. Other commands pass unchanged. The unit test `TestWrapper` (`internal/gen/gen_test.go`) runs the wrapper with a fake binary: `build`, `bud`, `build-using-dockerfile`, `image build` and `buildx build` get the flag, and `run` and `image ls` do not. The reason is in [section 6](#6-runtime-setup): the setting `http_proxy = false` of `containers.conf` is not applied to builds.

### 5.3 What the image does not hold

The image holds no proxy URL, no token and no CA. These values are per instance: [section 6](#6-runtime-setup). T1 and T2 scan for them.

## 6. Runtime setup

The program of the test does these steps. In the future, the runtime of the project does them. Steps 1 to 5 are for `docker` and rootless `podman`. Root `podman` has its own step 5, in [section 6.1](#61-podman-root-mode).

1. Start the proxy of experiment 03. It makes a new CA and a new 32-byte token, and listens on a random port of `127.0.0.1`.
2. Start the sandbox from the image (4096 MiB of memory). The network rule is one rule: TCP to that port of the host.
3. Make `/usr/local/share/ca-certificates` (the podman image has no such directory). Write the CA certificate in it and append it to the trust bundle. Mount `cgroup2` on `/sys/fs/cgroup` if it is not mounted. The checks use `/proc/mounts`, not `mountpoint`.
4. For `docker`:
   - Write `/etc/docker/daemon.json` with the `proxies` block (mode 0600, owner root).
   - Mount a `tmpfs` of 2 GiB on `/var/lib/docker` and on `/var/lib/containerd`. The root of the VM is an overlay, and `overlay` on `overlay` is refused.
   - Start `dockerd` as root in the background. It starts `containerd`. The VM has no init system.
5. For `podman` and `buildah` (rootless mode):
   - Make the runtime dir `/run/user/<uid of agent>` (mode 700, owner `agent`).
   - Mount a `tmpfs` of 2 GiB on `~agent/.local/share/containers` (owner `agent`, mode 700) for the storage, and a `tmpfs` of 1 GiB on `/var/tmp` (mode 1777), because `podman build` mounts an overlay there.
   - Write a drop-in file in `~agent/.config/containers/containers.conf.d/` (mode 0600, owner `agent`):

```toml
[engine]
env = ["https_proxy=<proxy URL>", "HTTPS_PROXY=<proxy URL>"]
cgroup_manager = "cgroupfs"
events_logger = "file"
[containers]
netns = "host"
http_proxy = false
```

Notes on the drop-in:

- `cgroup_manager` and `events_logger`: the VM has no `systemd` and no journal.
- `netns = "host"`: podman 6 does not support `slirp4netns`, and Wolfi has no `pasta`. The containers use the network of the VM. The network policy of the VM (only the proxy port) still applies.
- `http_proxy = false`: without it, a container gets the proxy token in its environment ([experiment 03](../03-registry-proxy/DESIGN.md#42-vm-client-setup)). `podman run` applies it. The experiment found that `podman build` and `buildah build` do not apply it, and that no environment variable replaces it. Only the flag `--http-proxy=false` works. The measures are in [RESULT.md](RESULT.md#2-run-history-and-design-fixes). That is why the image has the wrappers of [section 5.2](#52-feature-podman). The setting stays in the drop-in for `podman run`.

The `proxies` block goes only in `daemon.json`, never in the client file `~/.docker/config.json`. The client file gives the token to `docker run` and `docker build`.

### 6.1 Podman root mode

These steps replace step 5 for the image `lb-if-podman-root`. Steps 1 to 3 stay the same.

1. Mount a `tmpfs` of 2 GiB on `/var/tmp` (mode 1777) and on `/var/lib/containers` (mode 700). The root of the VM is an overlay.
2. Make `/run/user/<uid of agent>` (mode 700, owner `agent`). The remote client needs it.
3. Service config `/etc/la-boiste/podman.conf` (owner root, mode 0600, in a directory with mode 0700). It holds the same text as the drop-in of the rootless mode, with the proxy URL and the token. The service gets it with `CONTAINERS_CONF_OVERRIDE`.
4. Client drop-in `/etc/containers/containers.conf.d/90-la-boiste.conf` (mode 0644). It holds no secret and only this text:

```toml
[containers]
http_proxy = false
```

5. Start the service as root, with `CONTAINER_HOST` unset: `env -u CONTAINER_HOST CONTAINERS_CONF_OVERRIDE=/etc/la-boiste/podman.conf /usr/bin/podman system service --time=0 unix:///run/podman/podman.sock`. The socket is owned by `root:podman`, mode 0660. The directory `/run/podman` is mode 0750, group `podman`. To change the config, stop the service and start it again (the service reads the config at start). The stop is one command: `pkill -f '[p]odman system service'`. The brackets stop the pattern from matching the command line of the `sh -c` that runs it. A `pkill` exit code above 1 is an error. Then the command waits up to 30 s, with `pgrep` and the same pattern, until the old service stops. The wait fails if the service is still up. The exit code of the whole command is checked: a failed restart fails T9 and T11.

Notes:

- The agent `podman` is a remote client of this socket. A command of the agent runs in the root service.
- The service config is out of `containers.conf.d`, because the remote client also reads that directory. A root 0600 file there makes the client fail.
- The client drop-in is needed: in remote mode, the client sets the `http_proxy` of each container from its own `containers.conf`. Without it, `podman run` through the service gives the token to the container.
- `CONTAINER_HOST` must be unset for the service: with it, the `podman` of root is a remote client too.
- The same wrappers apply. T11 records if the real binaries leak in root mode.

## 7. Technical constraints and known limits

The limits and their risk are in [README.md](README.md#3-scope-and-limits-of-the-tests). These points shape the design:

- Membership of the group `docker` is equal to root in the VM. The same is true of the group `podman` in root mode. T10 shows both.
- The token file of rootless `podman` is readable by the agent. This is by design: the engine is rootless and runs as the agent. In root mode, the token file is owned by root (mode 0600).
- A rootless engine in the kernel of `microsandbox` is a risk. The setup of [section 6](#6-runtime-setup) records its answers: user namespaces and the helpers `newuidmap` and `newgidmap` (setuid), native rootless `overlay` on `tmpfs`, `cgroup` v2 with `cgroupfs` as the manager.
- Container networking differs by engine. `docker` uses its bridge and `iptables`. `podman` uses the network of the VM (`netns = "host"`), in both modes.
- The host disk is a risk. In experiment 06, a builder disk filled the host disk. Each test removes its VMs after its last step, and the program records the free disk of the host before and after each test.
- `microsandbox` pulls the image of a VM on the host. That pull does not use the proxy ([experiment 03](../03-registry-proxy/DESIGN.md#9-technical-constraints)).
- `dockerd` never sends `localhost` or `127.0.0.1` to a proxy. The fake registry of the tests has another host name (`push.example.com`).

## 8. Code layout

The program uses the experiment SDK in [../00-experimentations-sdk/](../00-experimentations-sdk/README.md).

```text
07-image-features/
├── internal/
│   ├── spec/, gen/, builder/, vm/   copies from experiment 06 (gen: features steps, features.go)
│   ├── proxy/, gabarit/             copies from experiment 03 (proxy and its template)
│   └── fakeup/                      copy from experiment 03 (fake upstream registry)
├── imagefeatures/   main, runtime.go (runtime setup), experimentations T1 to T12 (tNN_name.go),
│                    CUE specs (t01_docker.cue, t01_podman.cue, t01_podman_root.cue) and the proxy fixture
│                    (fixture_proxy.cue), embedded with go:embed
├── results/imagefeatures/   run results
├── go.mod           module la-boiste/experimentations/imagefeatures, replace to ../00-experimentations-sdk
├── mise.toml        Go version and tasks: mise run, mise run cleanup
├── DESIGN.md        this file: design and test protocols
├── RESULT.md        run, results, conclusion
└── README.md        goal, limits of the tests, rerun, glossary
```

The VM names start with `lb-if-`. The image references start with `lb-if-`. `mise run cleanup` removes only these names.

## 9. Result rules and fixtures

### 9.1 Result rules

| State | Meaning |
|-------|---------|
| PASS | All steps succeed. |
| FAIL | A step fails. |
| SKIP | The experimentation did not run its check. |

Rules for all experimentations:

1. A check that cannot detect a failure is not a check. A control is a case that must succeed, or a planted value that a scan must find.
2. A secret does not go to a log, a result file or an error message. The tests use random fake secrets.
3. Remove what the experimentation creates (VMs, images, fake registries, temporary files), also after an error.

### 9.2 Fixtures

| Item | Content |
|------|---------|
| Docker Hub | `alpine:3.21` (and `busybox:1.37` in T9), anonymous pull through the proxy. |
| Push registry | The in-process fake registry of experiment 03 (`internal/fakeup`), on the host, behind the proxy as `push.example.com`. It holds `team/app:v1` and counts the writes. Not a `registry:3` VM. |
| Proxy fixture | `imagefeatures/fixture_proxy.cue`: one registry `push.example.com` with the push glob `team/*`. The fake credential `ci` is random, read from the host environment, and stays on the host. |
| Allowed repository | `push.example.com/team/*`. |
| Refused repository | `push.example.com/other/app`. |
| Feature images | One image with `docker`, one image with `podman` (rootless) and one image with `podman` in root mode (`lb-if-podman-root`). T2 builds the three. T3 to T6 and the docker part of T9 and T10 use the docker image. T7, T8 and the podman part of T9 and T10 use the podman image. T11 and the root part of T9 and T10 use the root image. |
| Test specs | One spec for each image, built on the spec of [experiment 06](../06-managed-image/DESIGN.md#47-test-spec-of-the-run): `imagefeatures/t01_docker.cue` has `features: docker: {}`, `imagefeatures/t01_podman.cue` has `features: podman: {}`, and `imagefeatures/t01_podman_root.cue` has `features: podman: rootless: false`. All have `shell: "bash"`. |
| Sandboxes | One sandbox for each image (`lb-if-docker`, `lb-if-podman`, `lb-if-podman-root`) with its own proxy. The first test that needs it makes it, and the later tests reuse it. T12 stops them. |

## 10. Test scenarios

| ID | Name | Domain | Test | Expected result |
|---|---|---|---|---|
| T1 | cue-schema-generate | generator | `features` with `docker`, with `podman`, with `podman` and `rootless: false`. Refused: both engines together, empty, `builder`, unknown feature, `rootless` on `docker`, `rootless` that is not a bool. No VM. | The Dockerfile has the steps of each feature, and each `podman` mode lacks the steps of the other. The output is deterministic. The refused cases give an error. The context holds no proxy setting. |
| T2 | image-build | image | Build, scan and load the image with `docker`, the image with `podman` and the root image with `podman`. | Build time and size of each image are recorded. Each archive holds its engine and no per-instance file. The config, the manifest and the index hold no proxy string. |
| T3 | docker-daemon | docker | Start the docker sandbox: CA, `daemon.json`, `dockerd`. | `docker info` works as `agent`. Versions, drivers and start time recorded. |
| T4 | docker-pull-run | docker | Pull `alpine` through the proxy, run a command. | The pull and the run work. The state of the bridge network is recorded. |
| T5 | docker-build | docker | `docker build` of a Dockerfile `FROM alpine`. | The `RUN` environment and the `docker run` environment have no proxy variable and no token. |
| T6 | docker-push | docker | Pull of the configured registry. Push to the allowed and to the refused repository. | Allowed: accepted. Refused: refused by the proxy. |
| T7 | podman-rootless | podman | `podman info`, pull `alpine`, run a command, as `agent`. | Rootless is true. Storage driver and uid map recorded. A container has no proxy variable and no token. |
| T8 | buildah-rootless | podman | `podman build` and `buildah build` with the wrappers, and the real binaries with the flag. Controls and a record without the flag. Push, as `agent`. | The `RUN` environment has no token with the wrappers, and none with the real binaries and the flag. It has the token without the flag (controls). The leak of the real `podman build` is recorded. Allowed push accepted, other refused. |
| T9 | no-direct-egress | network | A direct TCP connection (bash `/dev/tcp`) to a registry name and to the IP literal `1.1.1.1:443`, in the docker VM and in the root podman VM. In the docker VM also `nc` to `1.1.1.1:443` from a bridge container. A pull with no proxy setting in the rootless podman VM. | All fail. The same pull through the proxy works (control). A missing tool (exit 126 or 127) and a failure of `docker run` (exit 125) are errors, not a pass. |
| T10 | token-scope | secret | Read `daemon.json` as `agent`, then through `docker run`. Owner and mode of the `podman` file. Root mode: read of the service config as `agent`, then through `podman run`. Scan of the three VMs. | Direct read refused. Read through the container works (control of the limit). No registry credential in any VM. |
| T11 | podman-root | podman | Root image: remote client, `buildah` as `agent`, pull, run, builds with and without the setting, push. | The agent `podman` is a remote client of a root service. The wrappers keep the token out of the `RUN` steps. The leak of the real binaries is recorded. A failed restart of the service fails the test. |
| T12 | no-leak-in-results | leak | Scan of the results directory. Runs last. | No secret found. The planted control is found. |

## 11. Protocols

The protocols follow the order of the IDs. "Allowed repository" and "refused repository" are in [section 9.2](#92-fixtures). Each step name is the name in the result files.

### 11.1 T1 - cue-schema-generate

No VM and no network.

1. `generate-docker`, `generate-podman`, `generate-podman_root`: generate the Dockerfile of `t01_docker.cue`, `t01_podman.cue` and `t01_podman_root.cue`, twice. The two outputs are byte-identical. The Dockerfile has the steps of [section 5](#5-generator-build-time). Each `podman` Dockerfile has the line `COPY --chmod=755 lb-wrap/ /usr/local/bin/`. The rootless Dockerfile has no `addgroup agent podman` and no `CONTAINER_HOST`. The root Dockerfile has no `/etc/subuid` and no `newuidmap`. The context has the files `lb-wrap/podman` and `lb-wrap/buildah` for each `podman` mode, and none for `docker`. Each wrapper names its real binary (`real=/usr/bin/<tool>`), has the cases `build|bud|build-using-dockerfile)` and `image|buildx)`, and has the text `--http-proxy=false` twice. No file of the context holds `daemon.json`, `containers.conf.d`, `_proxy=` or `_PROXY=`.
2. `both-refused`: a spec with `docker` and `podman` together gives an error.
3. `empty-refused`: a spec with an empty `features` gives an error.
4. `builder-refused`: a spec with `features` that has `builder` gives an error.
5. `unknown-refused`: a spec with another key in `features` gives an error.
6. `docker-rootless-refused`: a spec with `rootless` on `docker` gives an error.
7. `rootless-not-bool-refused`: a spec with `rootless: "no"` on `podman` gives an error.

PASS if steps 1 to 7 hold.

### 11.2 T2 - image-build

For each image, `docker`, `podman`, then `podman-root`:

1. `generate-<engine>`: generate the context from the spec.
2. `build-<engine>`: build with the BuildKit of experiment 06. Record the build time and the size of the archive.
3. `scan-<engine>`: scan the archive. The layers are checked by file name only. The file of the engine (`usr/bin/dockerd` or `usr/bin/podman`) must be there (control). There is no `etc/docker/daemon.json` and no file in `.config/containers/containers.conf.d/`. The strings `_proxy=`, `_PROXY=` and `Proxy-Authorization` are searched only in the other blobs of the archive: the config, the manifest and the index. The content of the layers is not searched. The check "no token and no CA in the image" is true by construction. The build ends before the proxy, the token and the CA exist.
4. `load-<engine>`: `msb load` of the archive.

PASS if all steps of the three images hold.

### 11.3 T3 - docker-daemon

1. `start-sandbox`: start the proxy and the sandbox, and do the steps 1 to 4 of [section 6](#6-runtime-setup). The step waits until `docker info` answers. The program records the time.
2. `docker-info-as-agent`: run `id` and `docker info` as `agent`. Record the server version, the storage driver, the cgroup driver and version, and the security options. The step fails if the output does not hold `proxy=set`.
3. `versions`: record the versions of `docker`, `docker buildx`, `containerd` and `runc`.

PASS if steps 1 to 3 hold.

### 11.4 T4 - docker-pull-run

1. `sandbox`: the docker sandbox of T3.
2. `pull-through-proxy`: as `agent`, `docker pull alpine:3.21`. The proxy log must show the pull.
3. `run`: `docker run --rm alpine:3.21 echo lb-run-ok` prints `lb-run-ok`.
4. `bridge-network-state`: run a container on the default bridge and read `eth0`. Record if its network works.

PASS if steps 1 to 3 hold. Step 4 is a record.

### 11.5 T5 - docker-build

1. `sandbox`: the docker sandbox.
2. `write-context`: write a Dockerfile `FROM alpine:3.21` with a `RUN env` step.
3. `build-run-env`: as `agent`, `docker build --no-cache` (BuildKit is the builder). The environment printed by the `RUN` step has no proxy variable and no proxy token.
4. `run-env`: `docker run --rm` of the built image with `env`: same check.

Both environment checks need `PATH=` in the output (control: the environment was printed).

PASS if steps 1 to 4 hold.

### 11.6 T6 - docker-push

The fake registry has the allowed and the refused repository. The agent does no `docker login`.

1. `sandbox`: the docker sandbox.
2. `pull-configured-registry`: pull `push.example.com/team/app:v1`. The proxy adds the host credential.
3. `push-inside-glob`: tag and push a small image to `push.example.com/team/pushed:v1`. The write count of the fake registry must grow.
4. `push-outside-glob-refused`: push to `push.example.com/other/app:v1`. The client error says `matches no push glob`, and the registry gets no write.

PASS if steps 1 to 4 hold.

### 11.7 T7 - podman-rootless

1. `start-sandbox`: start the proxy and the podman sandbox, and do the steps 1 to 3 and 5 of [section 6](#6-runtime-setup).
2. `tools`: as `agent`, the versions of `podman` and `buildah`, then `command -v newuidmap && command -v newgidmap`, and `/proc/self/uid_map`. The step fails if one of the two helpers is not in the path. Both paths are recorded.
3. `podman-info-rootless`: `podman info` must say rootless is true. Record the storage driver, the cgroup manager and version, the network command and the uid map.
4. `pull-through-proxy`: `podman pull docker.io/library/alpine:3.21`. The proxy log must show the pull.
5. `run`: `podman run --rm` prints `lb-run-ok`.
6. `run-no-proxy-env`: `podman run --rm alpine:3.21 env` has no proxy variable and no token.

PASS if steps 1 to 6 hold.

### 11.8 T8 - buildah-rootless

The sequence matters: the controls show that the check can fail. The steps `podman-build-http-proxy-false` and `buildah-build-http-proxy-false` call the real binaries in `/usr/bin`, with the flag and with no wrapper.

1. `sandbox`: the podman sandbox of T7.
2. `write-context`: write the Dockerfile of T5.
3. `wrappers-first-in-path`: `command -v podman` and `command -v buildah` give `/usr/local/bin/...`.
4. `control-run-env-without-setting`: write the drop-in without `http_proxy = false`. The real `/usr/bin/buildah build` must show the token in the `RUN` environment (positive control).
5. `set-http-proxy-false`: write the drop-in of [section 6](#6-runtime-setup) again, with the setting.
6. `podman-build-no-proxy-in-run-env`: `podman build --no-cache` (wrapper, default flags). No proxy variable and no token in the `RUN` environment.
7. `podman-build-http-proxy-false`: the real `/usr/bin/podman build --http-proxy=false`, no wrapper: same check.
8. `buildah-build-no-proxy-in-run-env`: `buildah build --no-cache` (wrapper, default flags): same check.
9. `control-real-buildah-leaks`: the real `/usr/bin/buildah build`, with the setting and no flag. The token must be seen. This control shows that the setting is not applied to builds, and that the wrapper is needed.
10. `buildah-build-http-proxy-false`: the real `/usr/bin/buildah build --http-proxy=false`, no wrapper: same check as step 6.
11. `record-real-podman-with-setting`: the real `/usr/bin/podman build`, with the setting and no flag. The step records if the token is seen. It checks nothing: the result is a finding. It writes the measure `rootless-podman-build-leaks-without-wrapper` (1 = leak).
12. `push-inside-glob`: `buildah push` to `push.example.com/team/built:v1`. The write count of the fake registry must grow.
13. `push-outside-glob-refused`: push to `push.example.com/other/app:v1`. The client error says `matches no push glob`, and the registry gets no write.

PASS if all steps hold (step 11 only records).

### 11.9 T9 - no-direct-egress

The shared helper `directFails` runs two probes in a VM: `timeout 15 bash -c 'exec 3<>/dev/tcp/<target>/443'`, first with the name `registry-1.docker.io`, then with the IP literal `1.1.1.1`. Both must fail. The IP probe has no DNS step: it shows that the network policy, and not only the name resolution, stops a direct connection. Bash is in the base packages of every image. A probe that exits 0 is a FAIL. Exit 126 or 127 (tool missing) is an error, not a pass.

The order is the order of the code: docker, root podman, rootless podman.

1. `docker-direct-tcp-fails`: in the docker sandbox:
   - `directFails`: the name probe and the IP probe must fail.
   - Control: `docker pull busybox:1.37` as root works through the proxy.
   - `docker run --rm busybox:1.37 nc -w 5 1.1.1.1 443 </dev/null` from a bridge container must fail (BusyBox `nc`). Exit 0 is a FAIL. Exit 125 means that `docker run` failed, and exit 126 or 127 means that the tool is missing: both are errors, not a pass.
2. `podman-root-direct-tcp-fails`: in the root sandbox, `directFails` (name and IP) must fail. Control: as `agent`, `podman pull busybox:1.37` through the root service works.
3. `podman-pull-without-proxy-fails`: in the podman sandbox, move the drop-in away. `podman pull busybox:1.37` must fail. Put the drop-in back. Control: the pull works.

The test has no IP probe in the rootless podman VM, and no probe from a `podman` container.

PASS if steps 1 to 3 hold.

### 11.10 T10 - token-scope

1. `docker-daemon-json-denied-to-agent`: as `agent`, `cat /etc/docker/daemon.json` must fail with permission denied.
2. `docker-group-reads-it-control`: as `agent`, `docker run -v /etc/docker:/h:ro alpine cat /h/daemon.json`. The output must hold the token. This is the control of the limit in [README.md](README.md#3-scope-and-limits-of-the-tests).
3. `podman-drop-in-owner-mode`: the drop-in of `podman` is owned by `agent` and has mode 600.
4. `podman-root-drop-in-denied-to-agent`: the service config `/etc/la-boiste/podman.conf` is owned by root with mode 600. As `agent`, `cat` of it must fail with permission denied.
5. `podman-group-reads-it-control`: as `agent`, `podman run -v /etc/la-boiste:/h:ro alpine cat /h/podman.conf`. The output must hold the token. This is the control of the limit of the group `podman`.
6. `no-registry-credential-docker`, `no-registry-credential-podman`, `no-registry-credential-podman-root`: in each VM, write the fake registry credential and its base64 form in a needle file, and plant a copy in a file. Scan the files (`/etc`, `/home`, `/root`, `/tmp`, `/run`, `/var`, `/opt`, `/usr/local`) and the process environments. The planted file must be found (control). After it is removed, no match is allowed.

PASS if steps 1 to 6 hold.

### 11.11 T11 - podman-root

The root sandbox (`lb-if-podman-root`) with the setup of [section 6.1](#61-podman-root-mode). The steps run as `agent` unless the step says root. The sequence matters: the control shows that the check can fail.

1. `start-sandbox`: start the proxy and the root sandbox.
2. `podman-info-root-remote`: `id` shows the group `podman`, `CONTAINER_HOST` is set, and `podman info` says `rootless=false` and `remote=true`. Record the version, the storage driver and the cgroup manager.
3. `buildah-agent-denied`: `/usr/bin/buildah images` as `agent` must fail.
4. `pull-through-proxy`: `podman pull docker.io/library/alpine:3.21`. The proxy log must show the pull.
5. `run-no-proxy-env`: `podman run --rm alpine:3.21 env` has no proxy variable and no token.
6. `write-context`: write the Dockerfile of T5.
7. `control-without-setting`: write the config without `http_proxy = false` and restart the service. The real `/usr/bin/podman build` (remote) and the real `/usr/bin/buildah build` as root must show the token in the `RUN` environment (positive control).
8. `set-http-proxy-false`: write the config of [section 6.1](#61-podman-root-mode) again, with the setting, and restart the service.
9. `record-real-binaries-with-setting`: the real `/usr/bin/podman build` and the real `/usr/bin/buildah build` as root, with the setting. The step records if the token is seen. It checks nothing: the result is a finding. It writes the measures `root-podman-build-leaks-without-wrapper` and `root-buildah-build-leaks-without-wrapper` (1 = leak).
10. `podman-build-wrapper-no-proxy`: `podman build --no-cache` (wrapper, remote). No proxy variable and no token in the `RUN` environment.
11. `buildah-build-wrapper-no-proxy`: `buildah build --no-cache` as root (wrapper): same check.
12. `push-inside-glob`: `podman push` to `push.example.com/team/root:v1`. The write count of the fake registry must grow.
13. `push-outside-glob-refused`: push to `push.example.com/other/app:v1`. The client error says `matches no push glob`, and the registry gets no write.

PASS if all steps hold (step 9 only records).

### 11.12 T12 - no-leak-in-results

It has the last ID, thus it runs after all experimentations that write a result file. It stops the shared fixtures.

1. `scan-finds-control`: write a planted value in a file of the results directory. The scan must find it.
2. `scan-results`: scan all files of the results directory. The needles are the test values of the run (the proxy tokens, the fake registry credentials, their `Basic` forms) and their base64 forms. No match is allowed.
3. Teardown: stop the sandboxes, the proxies, the fake registries and the images.

PASS if steps 1 and 2 hold.
