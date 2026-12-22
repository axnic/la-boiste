---
titre: POC - Results of the managed image
statut: fix round done, last run 12 PASS, 0 FAIL
date: 2026-12-20
auteur: Alexandre
---

# POC - Results of the managed image

> [!NOTE] \
> The last run gave 12 PASS, 0 PARTIAL and 0 SKIP and 0 FAIL experimentations. Trial runs came before it (see [section 2](#2-trial-runs-and-deviations-from-the-design)), and a round of fixes (see [section 3](#3-fix-round)).
> The chain works. The CUE gives a Dockerfile and a `lb.toml` with no `mise` on the host. BuildKit of experiment 02 builds them. `msb load` loads the image. The sandbox has every declared item, inline or from a repository. An override wins over the repository. A rebuild runs only the steps that changed. The build network of a spec resolves only declared names. A build secret reaches no layer. The 8 agent CLIs of the catalog (harnesses) install outside `mise` and answer `--version`. A cold build of a full spec takes 85 s and gives an image of about 432 MiB. The image with the 8 harnesses takes 167 s and is about 0.92 GiB.
> The goal and the limits of the tests are in [README.md](README.md). The tests are in [DESIGN.md](DESIGN.md).

## 1. Context of the run

One run, on one Mac Apple Silicon. The files in `results/managedimage/` are the source of all numbers. The results have no statistics.

| Item | Value |
|---|---|
| Date | 2026-12-20 |
| Host | Mac Apple Silicon (arm64) |
| Runs | 1, with `mise run`: 685 s of tests (`run.txt`), 691.07 s with the cleanup (the end message of `mise`, not in the result files) |
| Go | 1.27.5 |
| `cuelang.org/go` | v0.18.1 |
| `microsandbox` | 0.8.5 (CLI `msb` and Go SDK) |
| BuildKit in the builder VM | 0.18.2 (`apk`, not pinned), with the Go client v0.35.2 |
| `mise` in the image | 2026.12.6 (release binary, pinned by SHA-256) |
| Base image | `cgr.dev/chainguard/wolfi-base:latest`, resolved by BuildKit to the digest `sha256:08fde33c72c0d405d41a7176291e445d1…` (shortened in the log), not pinned |

The scan of `results/` found no test value and no host path (T12). After the run, no VM and no temporary directory stayed.



One run, on one Mac Apple Silicon. The files in `results/managedimage/` are the source of all numbers. The results have no statistics.

| Item | Value |
|---|---|
| Date | 2026-12-19 |
| Host | Mac Apple Silicon (arm64) |
| Runs | 1, with `mise run` (about 627 s of tests) |
| Go | 1.27.5 |
| `cuelang.org/go` | v0.18.1 |
| `microsandbox` | 0.8.5 (CLI `msb` and Go SDK) |
| BuildKit in the builder VM | 0.18.2 (`apk`, not pinned), with the Go client v0.35.2 |
| `mise` in the image | 2026.12.6 (release binary, pinned by SHA-256) |
| Base image | `cgr.dev/chainguard/wolfi-base:latest` of 2026-12-19, not pinned by digest |

The scan of `results/` found no secret value (T12). After the run, no VM and no temporary directory stayed.

## 2. Trial runs and deviations from the design

Trial runs came before the last run. They found these defects. All are fixed.

| Run | Result | Defect |
|---|---|---|
| 1 | 7 PASS, 4 FAIL | T6 and T7 used `jq` 1.6 as the override. `aqua` has no `linux/arm64` binary of it (`unsupported env: linux/arm64`). The tests now override `ripgrep`. |
| 1 | | T8 gave "fail" results because of `wget: not found`, not because of the network. The control of the declared domain caught it. The tests now use `curl`. |
| 1 | | T10 failed because the host disk was full (see item 9 below). |
| 2 | 9 run, T7 FAIL | T7 counted an `ADD` of a URL or git source as two steps (see item 10 below). |
| 2 | | T9 failed because the host disk was full. T10 could not write its results file for the same cause. |
| 3 | 11 PASS | None. This run was before the harness work. |
| 4 | | The first runs of T11 found the harness defects of items 15 to 18 below. |
| 5 | 12 PASS | None. This run had 9 harnesses (with `cursor`), 174 s and 1,158,536,192 bytes in T11. It was before the items 20 to 22 below. |
| 6 | 12 PASS | None. 8 harnesses, default install locations, build context in the test log. This run was before the fix round (section 3). The log of the run is not kept. |
| 7 | 11 PASS, T12 FAIL | T12 found its own description. The description held the bare prefix `lbsec-control-`, and the scan matched it. This was the first run of the fix round. The files of this run are not kept. |
| 8 (last run) | 12 PASS | None. After the fixes of section 3. |

The final code differs from the first design on these points. [DESIGN.md](DESIGN.md) has the final text. This list gives the reason of each change.

1. **Base image not pinned.** The base is `cgr.dev/chainguard/wolfi-base:latest`. BuildKit resolves the tag at each build. In T7 it is the one `run` step of `rebuild-same`. A pin by digest is a next step.
2. **More base packages.** The base packages are `git bash libstdc++` and the shell. The prebuilt `node` binary needs `libstdc++` (error `libstdc++.so.6: cannot open shared object file`). `npm` needs `bash` (error `env: can't execute 'bash'`). `wolfi-base` has no `wget` and no `nslookup`.
3. **`mise` through `ADD --checksum`.** The image installs `mise` with `ADD --checksum=sha256:… --chmod=755 <release URL> /usr/local/bin/mise`. BuildKit checks the hash. The first design used `curl` and `sha256sum`.
4. **Repository in the `mise` config dir.** The Dockerfile fetches the repository with `ADD --chown=agent:agent <url>#<ref> ~agent/.config/mise`, and renames `mise.toml` to `config.toml` there. The relative `source` paths of `[dotfiles]` resolve from the directory of the config file, so the repository files must be next to it. The field `config` of `#Repo` is not implemented. It stays a proposal. The inline dotfile sources go to `lb-dots/` in the context and in `~/.config/mise/lb-dots`.
5. **`mise bootstrap packages apply` as root.** It runs with `HOME=/home/agent`, and with the data, cache and state dirs in `/tmp`. The same `RUN` removes them. It reads the config of `agent` and writes no root file in the home.
6. **Activation.** Zsh: `/etc/zsh/zshrc` and `/etc/zshrc`. Bash: `/etc/profile.d/mise.sh` and `/etc/bash/bashrc`. Fish: `/etc/fish/conf.d/mise.fish`. The image has `ENV MISE_ENV=lb MISE_YES=1`. The default shell is `zsh`. The last `USER` is `root`. The checks run as `agent` with `su agent -c 'zsh -i -c …'`.
7. **Build network list.** The final base list has 11 entries (see [T8](#t8---build-network)). The base list is the same in every run. The domain `.r2.cloudflarestorage.com` is a suffix rule: the Chainguard registry redirects the blobs to `<random>.r2.cloudflarestorage.com`. The Wolfi packages of `wolfi-base` come from `apk.cgr.dev`, not from `packages.wolfi.dev`. The builder VM needs `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org` for its own `apk add buildkit`. A spike with only `cgr.dev`, `.r2.cloudflarestorage.com`, `apk.cgr.dev`, `github.com`, `release-assets.githubusercontent.com` and `nodejs.org` made `mise install` fail. `mise` reads the GitHub releases through `mise-versions.jdx.dev`, then through `api.github.com`. The first refused domain was `mise-versions.jdx.dev`. The run did not prove that every entry is necessary.
8. **Builder disk.** The builder VM has a managed root disk of 16 GiB (`ms.RootDisk.Managed(16384)`). With the default disk, `claude` (162 MB download) fails with `No space left on device`. The builder VM also has `git`, which BuildKit uses for `ADD git`.
9. **One builder VM for each test.** The builder VM is removed at the end of each test, so each test starts a cold builder. The managed disk is a sparse file that only grows on the host. In the first runs the host disk (about 14 GB free) filled up. The symptoms were these: `msb load` failed with `EROFS write failed: No space left on device` in T9 and T10, and once the results file could not be written. T7 keeps its cache, because its four builds are in one test. The image archive is removed right after `msb load`.
10. **T7 count rule.** An `ADD` of a URL or git source has two BuildKit vertices with the same name: the source check (always run) and the copy. A step counts as cached when one of its vertices is cached. The `FROM` step is left out of the rule "steps before the change are cached".
11. **Probes with `curl`.** The probes of T8 and T10 use `curl` (exit 0: reached, exit 6: name not resolved). T8 installs `curl` in its probe image. The image of T10 has `curl` from the `packages` of the spec (`t04_managed_inline.cue` has `packages {tree, curl}`).
12. **Override of `ripgrep`.** T6 and T7 override `ripgrep` (14.1.0, then 14.0.3 in T7), not `jq` (see run 1).
13. **T9 test-only steps.** T9 appends two `RUN` steps to the generated Dockerfile: the hash probe with the secret mount, and the planted control file.
14. **Fallback not used.** The protocol of the first design had a fallback to `git clone` if `ADD git` failed. It was not needed: see [T5](#t5---managed-repo).
15. **Harnesses outside `mise`.** `claude` moved from the `mise` tools to the field `harness` (T4 now has `harness: claude: "latest"`, and its check is `harness-claude`). The catalog had 9 CLIs, with three install methods (npm, release binary, vendor installer). item 20 removes `cursor` later, so the catalog has 8 CLIs and two methods. The rules are in [DESIGN.md](DESIGN.md#48-harnesses).
16. **Harness layers last.** In the first design each harness had its own layer, early in the `Dockerfile`. The BuildKit of the builder uses the native snapshotter (overlay is not available in the micro-VM). It copies the full parent for each step. The builder disk grew to 11.8 GB, the host went down to 1.4 GB free, and BuildKit failed with `input/output error`. The harness steps are now last, in one layer: one `RUN` as root for `apk`, `npm` and `goose`. Big layers last cause no copy for the later steps. Limit: no layer cache for each harness. A change of one harness version installs all of them again.
17. **Builder removed before `msb load`.** The managed disk of the builder is a sparse file that only grows on the host. During the load it still held about 11 GB, and `msb load` failed with `No space left on device` while it wrote the EROFS layers. The program now removes the builder VM before the load. Every test loads the image after its last build.
18. **Harness install defects.** Two defects came from the install methods:
    - npm 12 blocks install scripts by default. `claude` and `opencode` fetch their native binary in a postinstall script, so they did not work. The generator now passes `--allow-scripts=` with the harness packages only. The scripts of the dependencies (`node-pty`, `keytar`, `koffi`) stay blocked. All CLIs still answer `--version`.
    - Past item: the first `cursor` step was `curl | bash`. Without `pipefail`, a failed download did not fail the step, and the build passed with no `cursor-agent`. item 20 removes `cursor` later.
19. **Harness build domains.** Each harness declares its build domains. In runs 1 to 6 the program added the domains of the whole catalog to the build network. Since the fix round it adds the domains of the harnesses of the spec only (section 3).
20. **`cursor` removed.** The author removed `cursor` from the catalog: the IDE installs its own CLI. The vendor-installer method, its `RUN` as `agent` and its domains are gone. `PATH` has no harness directory for the vendor installer. `TestHarness` now checks that `cursor` is refused as outside the catalog. T11 ran again alone with the 8 harnesses (2026-12-19): PASS, 165.8 s, archive 983,543,296 bytes. Run 5 (the full run of 12 tests) used 9 harnesses in T11.
21. **Install where the method puts it.** The author decided that each harness installs where its own install method puts it, and not in `/opt/lb/harness` (this directory is gone). The npm harnesses use `npm install -g` with no `--prefix` (`/usr/local`, root owned). `goose` goes to `/home/agent/.local/bin`, the default of its installer, and the agent can change it. `ENV PATH` adds `/home/agent/.local/bin`. A first try expected `/usr/bin` (a wrong guess of the npm prefix). `not-managed-by-mise` failed. The check now uses the real paths. The reruns passed, and the full runs 6 and 8 pass too. In every build log (T3 to T11) the `Dockerfile` is present, and T12 passes on it.
22. **Build context in the test log.** Every build writes the `Dockerfile`, and `lb.toml` when it exists, to the test log before the build (`build` helper). These files hold no secret value. T12 checks it.

## 3. Fix round

A round of fixes of the code came before the last run. This section lists the changes, and the earlier PASS results that were weak. A weak PASS is a check that could not fail, or that failed to look at the thing it names.

### 3.1 Changes

| Area | Change |
|---|---|
| Dockerfile injection | The schema has shape rules for the values that go into the `Dockerfile` (harness versions, secret ids, repository URL and ref, known hosts). `Generate` repeats them in Go. T1 has the step `injection-refused`, and `TestInjection` covers 6 refused values, 3 valid values and 5 schema bypass cases. The step `spec-next-to-repo-refused` uses a valid URL, so the refusal has the right cause. |
| Build network | The network comes from the CUE. It has the base list, `build.network.allow` of the spec and the domains of the harnesses of the spec. It has the repository port when the spec has a repository. The domains of the whole catalog and the hard-coded allow are gone. T8 uses `t08_build_network.cue`, and checks that `example.com` is not in the base list. |
| T2 | `plan-has-no-secret` could not fail. It is now `plan-names-secret`: it fails if the plan does not name the secret and its source. |
| T5 | The step `repo-fetch-used` could not fail. It is removed. |
| T7 | `rebuild-same` fails if the digest differs from `first-build`. `rebuild-new-commit` and `rebuild-new-override` fail if the digest stays the same as in the build before. |
| T9 | The log of the `Dockerfile` masks the control and the secret hash. `scan-layers` fails if the control is only in the config blob. `scan-history` fails if the build log reached `builder.LogTail` (6000 bytes, truncated). |
| T10 | `dns-build-domain` is merged into `build-domain-refused`, which requires `curl` exit 6. |
| T11 | `jq` is a witness tool (`t11_harness.cue`). `not-managed-by-mise` fails if `mise ls` exits non-zero or does not list `jq`. |
| T12 | The scan looks for the secret, the controls, the hash and their base64 forms. It finds control values by pattern (prefix and 16 hex digits). It looks for `$HOME`, the account home and `$TMPDIR` (with its resolved form). `mask()` replaces these paths by `~` and `$TMPDIR` in all logs. |
| Bugs | The plan shows the right source of a secret. `features: {}` is refused. A file name `..foo` is no longer refused by mistake. A secret source that is not `env` gives a clear error. The VM names no longer have the double prefix `lb-mi-lb-mi-`. Dead code is removed. |

### 3.2 Weak PASS of the earlier runs

- T2 `plan-has-no-secret` could not fail (see above).
- T5 `repo-fetch-used` was a record and could not fail.
- T7 did not compare the image digests. The claim "reproducible" and the two rebuilds with a change had no digest check.
- T9 `scan-layers` could pass when the control was only in the image config. `scan-history` could pass with a truncated build log. The control and the hash were in the log of the `Dockerfile`.
- T10 had two steps for one fact.
- T11 `not-managed-by-mise` could pass when `mise ls` listed nothing (for example after an error).
- T12 looked for 2 values only. It did not look for the hash, the control values of other runs or the host paths.
- T8 did not prove that the spec makes the declared domain work. The allow was in the code, not in a CUE.
- T1 `spec-next-to-repo-refused` could refuse the case for another cause (a URL that is not valid).
- The first run of this round had T12 FAIL: T12 found its own description in its log. The description held the bare prefix `lbsec-control-`. The scan now matches the prefix followed by its hex suffix. This was a defect of the new scan, not a leak.

## 4. Counts

12 PASS, 0 PARTIAL, 0 SKIP, 0 FAIL. T4, T7, T8 and T11 also record measures ([result rules](DESIGN.md#91-result-rules)).

## 5. Status of each experimentation

| ID | Name | Domain | Status | Duration (s) |
|---|---|---|---|---:|
| T1 | cue-schema | cue | PASS | 0.07 |
| T2 | generate-stable | generator | PASS | 0.005 |
| T3 | dockerfile-context | image | PASS | 12.5 |
| T4 | managed-inline | image | PASS | 92.2 |
| T5 | managed-repo | image | PASS | 45.3 |
| T6 | override | image | PASS | 48.2 |
| T7 | rebuild-cache | cache | PASS | 104.3 |
| T8 | build-network | network | PASS | 25.5 |
| T9 | build-secret | secret | PASS | 59.5 |
| T10 | run-network | network | PASS | 99.2 |
| T11 | harness | image | PASS | 198.3 |
| T12 | no-leak-in-results | leak | PASS | 0.09 |

## 6. Key measures

| Measure | Value |
|---|---:|
| T4: build time, cold, full spec (s) | 84.7 |
| T4: image archive (bytes) | 452,774,400 |
| T4: build steps, cached / run | 0 / 13 |
| T7: `first-build`, cached / run | 0 / 12 |
| T7: `rebuild-same`, cached / run | 11 / 1 |
| T7: `rebuild-new-commit`, cached / run | 4 / 8 |
| T7: `rebuild-new-override`, cached / run | 6 / 6 |
| T11: build time, cold, 8 harnesses (s) | 167.2 |
| T11: build steps | 11 |
| T11: image archive, 8 harnesses (bytes) | 985,783,296 |
| T8: domains of the base list | 11 |
| T9: build log (bytes) | 1725 |
| T12: test values scanned (needles with base64) | 3 (6) |
| T12: private host paths scanned | 3 |

The build times differ between tests that build the same kind of image. Each test starts a cold builder, and the download times depend on the network. The run has no repeat to measure the spread.

## 7. Results of each test

### T1 - cue-schema

- Every valid case loaded.
- The nine invalid cases gave a CUE error. They are:
  - `override` with no `repo`.
  - Spec fields next to `repo` (with a valid URL).
  - A harness version with a line break and an instruction.
  - A typo.
  - A secret in clear.
  - `network` outside `build`.
  - `shell: "tcsh"`.
  - A task with no `run`.
  - `managed: {}`.
- `TestInjection` (unit test, no VM): see [DESIGN.md](DESIGN.md#711-t11---harness).

### T2 - generate-stable

- Two runs and a run with the keys in another order gave a byte-identical `Dockerfile` (939 bytes) and `lb.toml` (371 bytes).
- The control (one tool version changed) gave a different output.
- The plan had 44 lines. It named the secret and its source. The step fails if it does not.
- A CUE with `features` was refused with `experiment 07`.

### T3 - dockerfile-context

- The builder built the context in 7.1 s (3 steps, none cached).
- The sandbox had the copied file (`hello-from-context`) and the marker of the `RUN` (`marker-from-run`).

### T4 - managed-inline

- The build ran 13 steps, none cached, in 84.7 s. The image archive was 452,774,400 bytes (about 432 MiB).
- All 11 checks passed as `agent` in `zsh -i`:

| Check | Output |
|---|---|
| `runtime-node` | `v24.24.0` |
| `tool-jq` | `jq-1.7.1` |
| `tool-ripgrep` | a `ripgrep` version line (`rg --version`) |
| `harness-claude` | a version line with `Claude Code` (`claude --version`) |
| `package-tree` | `/usr/bin/tree` |
| `alias` | `ll='ls -la'` |
| `env` | `inline-value` |
| `task` | `hello-from-inline` |
| `shell-zsh` | `agent:x:1000:1000::/home/agent:/bin/zsh` |
| `known-host` | the `github.com` key line |
| `dotfile` | the content of `~/.vimrc` |

- The control `kubectl` (not in the spec) gave exit 127.
- `node` and the `claude` package are most of the image size.

### T5 - managed-repo

- The short form `managed: "<url>"` built in 40.1 s (12 steps, none cached).
- The sandbox had `jq-1.7.1`, `ripgrep`, `FROM_REPO=repo-value`, `ll='ls -la'`, `/usr/bin/file` (the `apk` package of the repository), `~/.gitconfig` (`name = lb-test`) and the task `hello` (`hello-from-repo`).
- The repository is fetched with `ADD git` over the dumb HTTP protocol. BuildKit first tries a shallow fetch. The dumb protocol refuses it, and BuildKit then fetches the whole repository. The fallback of the first design was not needed. The test has no step for this since the fix round: the checks of the repository content prove that the fetch worked.

### T6 - override

- Build time 42.4 s (12 steps).
- The override values won: `ripgrep` 14.1.0 (the repository has 14.1.1), `EDITOR=nano`, `ll='ls -l'`.
- The repository values stayed: `jq-1.7.1` and `FROM_REPO=repo-value`.

### T7 - rebuild-cache

| Build | Cached | Run | Time (s) | Digest |
|---|---:|---:|---:|---|
| `first-build` | 0 | 12 | 46.6 | A (`3beee1e7f7…`) |
| `rebuild-same` | 11 | 1 | 4.9 | A |
| `rebuild-new-commit` | 4 | 8 | 23.4 | B (`2746d76d11…`) |
| `rebuild-new-override` | 6 | 6 | 24.3 | C (`b6483a6a2e…`) |

- `rebuild-same`: the one `run` step is the `FROM` resolution (the tag is not pinned). The image digest is the same as in `first-build`. This is a cache hit, with `SOURCE_DATE_EPOCH=0`: the layers come from the cache. It does not prove that a cold build gives the same bytes. The test now checks the digest.
- `rebuild-new-commit`: the steps 2 to 5 (before the repository) are cached. The repository step and the steps after it run. The digest differs from A.
- `rebuild-new-override`: the steps 2 to 7 (before `COPY lb.toml`) are cached. The `FROM` step and the steps 8 to 12 run. The digest differs from B.
- The numbers of the three rebuilds are not all equal (control).

### T8 - build-network

The spec of T8 (`t08_build_network.cue`) allows `example.com`. The base list does not have it.

| Probe | Result |
|---|---|
| `example.com` (declared in the spec) | `curl` exit 0 |
| `example.org` (not declared) | `curl` exit 6, `Could not resolve host` (the DNS gives no answer) |
| `1.1.1.1` (public IP) | `curl` exit 35, TLS connect reset |

The builder VM of T8 had 12 domain rules in the log (the 11 of the base list and `example.com`). The base list of the build network has 11 entries:

```text
cgr.dev
.r2.cloudflarestorage.com
apk.cgr.dev
github.com
objects.githubusercontent.com
release-assets.githubusercontent.com
api.github.com
raw.githubusercontent.com
nodejs.org
mise-versions.jdx.dev
mise.jdx.dev
```

The builder VM has also `cdn.alpinelinux.org` and `dl-cdn.alpinelinux.org` for its own `apk add buildkit`. A spec with a repository adds a `host` rule for the port of the fake repository. The run did not prove that every entry is necessary. The reasons are in [section 2](#2-trial-runs-and-deviations-from-the-design), item 7.

### T9 - build-secret

- The `RUN` with the secret mount printed `secret-match`. The value was not printed.
- The scan found the planted control in a layer blob and in the image config blob. The history keeps the `RUN` commands, so the scan of the config covers the history.
- The secret value and its base64 form were in no blob and not in the build log. The log had 1725 bytes, under the 6000 bytes of the log tail. They were also not in the sandbox (files and environment). The scan of the sandbox found its control first.

### T10 - run-network

- The sandbox from the image of the spec of T4 (with `curl`) had the network of the sandbox, with `example.com` only. The test wrote this policy itself.
- `example.com` worked (control).
- `apk.cgr.dev` (build only): `curl` exit 6, `Could not resolve host`.

### T11 - harness

- The build took 167.2 s in 11 steps. The image archive was 985,783,296 bytes (about 0.92 GiB).
- Each CLI answered `--version` as `agent`. `auggie` (1.3.1) and `qwen` (0.30.8) have a newer version than in the earlier runs (1.3.0 and 0.30.6). The other 6 are the same.

| Harness | Version |
|---|---|
| `auggie` | 1.3.1 |
| `claude` | 2.1.353 |
| `codex` | codex-cli 0.179.0 |
| `copilot` | GitHub Copilot CLI 1.0.129 |
| `gemini` | 0.74.1 |
| `goose` | 1.64.0 |
| `opencode` | 1.19.6 |
| `qwen` | 0.30.8 |

- `not-managed-by-mise`: `mise ls` exited 0 and listed `jq` 1.7.1 (the witness). It did not list any harness. `claude` and `codex` resolved to `/usr/local/bin`, and `goose` to `/home/agent/.local/bin`.

### T12 - no-leak-in-results

- The scan found the planted control first, by value and by pattern.
- It looked in all files of `results/managedimage/`. It looked for:
  - 3 test values: the secret, the planted control and the secret hash (6 needles with base64).
  - Any control value, by pattern.
  - 3 private host paths.
- It found nothing.

## 8. Limits of this run

- One run, no statistics. Trial runs came before it.
- One Mac, arm64. Linux is not run.
- The versions are in [section 1](#1-context-of-the-run). A new Wolfi image changes the result.
- The sections of a repository that the generator does not apply are in [README.md](README.md#3-scope-and-limits-of-the-tests). Real repositories often use a bootstrap task and the global layout (`config.toml`, `config/config.toml`). Only a root `mise.toml` or `config.toml` works.
- A full spec is about 432 MiB (`claude` and `node` are most of it). With the 8 harnesses the image is about 0.92 GiB.
- The harness versions are `latest`. A new release changes the result. The test checks `--version` only.
- There is no layer cache for each harness. A change of one harness version installs all of them again.
- The managed disk of the builder VM only grows. The series removes the builder before each load and after each test. The disk need of the host is in [README.md](README.md#41-requirements).
- `msb` kept about 1.4 GiB in its cache tmp dir after the failed loads of the first runs. The series does not remove it. `msb image prune` would also remove other cached images, so the author must decide.
- The private repository case (a clone through the SSH agent of the host) is not tested.
- `env` values are written into the image, by design. A secret goes only through `build.secrets`.
- [README.md](README.md#3-scope-and-limits-of-the-tests) lists the other limits:
  - The final `USER root`.
  - The `goose` download with no checksum.
  - The base image, BuildKit and `nodejs-24` not pinned.
  - The policy of T10, written by the test.
  - The untested shells and dotfile modes.
  - No plain `http://` probe in T8.
  - The secret sources.
- The schema refuses a managed block with only `build`. T8 adds `shell: "zsh"` to work around it ([DESIGN.md](DESIGN.md#3-cue-schema)).

## 9. Points to watch

- **The build network list is a result, not a proof of a minimum** (T8). Some entries may be useless.
- **A base image tag that is not pinned changes the build** (T7). The `FROM` step always runs. A new base image gives a new digest.
- **A repository needs the files next to the config** (item 4). Only a root `mise.toml` or `config.toml` works.
- **The builder needs a large disk** (item 8). With the default disk, `claude` fails to install.
- **`env` is public in the image.** Use `build.secrets` for a secret.
- **Check the host disk before a run.** A full disk gave false failures in the trial runs.
- **Harness layers go last** (item 16). A layer that adds a lot of data, placed early, makes every later step copy it.

## 10. Conclusion

In the last run, 12 of 12 experimentations passed. The first trial run gave 7 of 11, the second 9 of 11 with T7 failing. The first run of the fix round gave 11 of 12, with T12 failing on its own description (section 3.2). The chain works from the CUE to the sandbox:

- The generator is deterministic. Its plan names the secret and its source, and holds no value. It refuses `features` and the values that would add a `Dockerfile` instruction (T1, T2).
- The CUE gives a Dockerfile and a `lb.toml`. BuildKit of experiment 02 builds them, with no `mise` on the host. `msb load` loads the image (T3, T4).
- The sandbox has every declared item: runtime, tools, `apk` packages, alias, env, task, shell, known host and dotfile (T4). A repository gives the same result through `ADD git` (T5).
- An override wins over the repository, and the other repository values stay (T6).
- The 8 agent CLIs of the catalog install outside `mise` and answer `--version`. `mise` lists the witness tool and no harness (T11). Their layers go last, and the builder is removed before the load, to keep the host disk (items 16 and 17).
- The build cache works for each step. A cache hit gives the same digest. A new commit or a new override rebuilds only the steps from the change, with a new digest (T7).
- The build network of a spec resolves only the declared names. A public IP is not reachable (T8). A sandbox with its own policy does not resolve the build domains (T10).
- A build secret is readable in its `RUN` and is in no layer, not in the config, the history, the build log or the sandbox (T9). The results hold no test value and no host path (T12).

One run on one Mac is not a measured proof. The data does not cover Linux, a private repository or a real dotfiles repository. T10 proves that `msb` applies a policy, not that the project builds the split of the two networks.

Next steps (not decisions):

- Pin the base image by digest.
- Find a minimal list of build domains.
- Add the `config` path of a repository, for the global layout.
- Fix the schema gap of a managed block with only `build`.
- Test a private repository through the SSH agent of the host.
- Experiment 07: the `features` (Docker, Podman, builders) with the registry proxy.
