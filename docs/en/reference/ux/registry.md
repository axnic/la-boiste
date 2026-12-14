# Interface: `la-boiste registry`

This sheet describes what the six subcommands of `la-boiste registry` write to the screen.

Location: host. No subcommand asks a question. Errors are written inside the envelope, on stdout. A cobra usage error is outside the envelope, with code 2.

Related pages: [common rules](../ux.md), [commands](../cli-utilisateur.md#registry), [add a registry](../../how-to/registry.md), [registry component](../../explanation/composants/registry.md).

Titles:

| Subcommands                  | Line 1           | Line 2              |
| ---------------------------- | ---------------- | ------------------- |
| `list`, `add`, `remove`      | `OCI registries` | `read by zot`       |
| `refresh`, `status`, `token` | `Tokens`         | `of the registries` |

In the blocks below, `… header …` replaces the header and the rail.

## list

`la-boiste registry list`: one prefix per line, with its access mode in square brackets. The mode is `anonymous` or `token <module>`.

```text
… header …
●  europe-west9-docker.pkg.dev/project/repo  [token gcr]
●  example.invalid/team                      [anonymous]
│
└─ 2 prefix(es) declared.
```

With no registry: `●  No registry: zot serves nothing`, then `└─ 0 prefix(es) declared.` Code 0.

If `config.json` is invalid: `✗  reading config.json: invalid`, the error in a sub-line, then `└─ ✗ Registries unreadable.` Code 1.

## add

`la-boiste registry add <host>/<prefix> [--creds <module>]`.

| Case                                   | Screen                                                                                                                                                                                                       | Code |
| -------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---- |
| New prefix                             | `✓  adding <host>/<prefix>: added, anonymous access` (or `added, token <module>`), advice `» the supervisor recreates the registry, when the sessions are closed if one is open.`, then `└─ Registry added.` | 0    |
| Prefix already declared                | `●  <host>/<prefix>: already present`, then `└─ Nothing to write.`                                                                                                                                           | 0    |
| Prefix covered by a shorter prefix     | `●  <host>/<prefix>: already covered by <host>/<shorter prefix>`, then `└─ Nothing to write.`                                                                                                                | 0    |
| Specification, module or write refused | `✗  adding <spec>: <reason>`, then `└─ ✗ Registry not added.`                                                                                                                                                | 1    |
| `config.json` invalid                  | `✗  reading config.json: invalid`, detail, `└─ ✗ Registry not added.`                                                                                                                                        | 1    |

With `--creds static`, the token is read from stdin before anything else. A terminal or an empty token is refused: `✗  adding <spec>: the token is read on stdin, not in a terminal (...)` or `empty token, nothing written`, then `└─ ✗ Registry not added.` Nothing is written. With a valid token, the command stores the token (`✓  Token of <host>: saved outside the repository (mode 600)`), refreshes it (see `refresh`), and ends with `└─ registry added, token saved.`

## remove

`la-boiste registry remove <host>/<prefix>`.

| Case                                 | Screen                                                                        | Code |
| ------------------------------------ | ----------------------------------------------------------------------------- | ---- |
| Prefix removed                       | `✓  removing <spec>: removed`, the same reload advice, `└─ Registry removed.` | 0    |
| Prefix absent                        | `●  <spec>: absent`, `└─ Nothing to remove.`                                  | 0    |
| Invalid specification or write fails | `✗  removing <spec>: <reason>`, `└─ ✗ Registry not removed.`                  | 1    |
| `config.json` invalid                | `✗  reading config.json: invalid`, detail, `└─ ✗ Registry not removed.`       | 1    |

## refresh

`la-boiste registry refresh [<host>|<host>/<prefix>]`. Each requested host has a line with a spinner: `Token of <host>`.

| Result for a host       | Line                                                                                      |
| ----------------------- | ----------------------------------------------------------------------------------------- |
| Token obtained          | `✓  Token of <host>: written`                                                             |
| Failure, old token kept | `▲  Token of <host>: previous token kept`, then `✗  Token of <host> (<module>): <reason>` |
| Failure, no old token   | `✗  Token of <host> (<module>): <reason>`                                                 |

Summaries:

- Everything written: `└─ <n> token(s) written.` Code 0.
- At least one failure: `└─ ✗ <n> host(s) without refreshed token.` Code 1.
- No host with a token: `●  No host with token: the registries are read without authentication`, then `└─ 0 token(s) written.` Code 0.
- Undeclared host: `✗  host not declared: <host>`, advice `» la-boiste registry list`, `└─ ✗ No token refreshed.` Code 1. Nothing is written.

No token value is displayed.

## status

`la-boiste registry status`: one line per host that has a token module. Read-only.

```text
✓  ghcr.io         [static] token obtained — token of 2026-12-01 — credentials.json of 2026-12-01 10:32
✗  gcr.io          [gcr] no token (gcloud auth login on the host) — absent from credentials.json: run registry refresh
│
└─ ✗ 1 host(s) without token.
```

- `token of <date>` appears for a `static` module whose file exists.
- No host with a token: `●  No host with token: the registries are read without authentication`, `└─ 0 host(s) with token.` Code 0.
- Everything is fine: `└─ <n> host(s) with token.` Code 0.
- At least one host without a token: `└─ ✗ <n> host(s) without token.` Code 1.
- Read impossible: `└─ ✗ Tokens state unreadable.` Code 1.

## token

`la-boiste registry token <host>`: replaces the token of a host declared with `--creds static`. The token is read from stdin.

| Case                                                   | Screen                                                                                                          | Code |
| ------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------- | ---- |
| Success                                                | `✓  Token of <host>: saved outside the repository (mode 600)`, the refresh line, `└─ Token of <host> replaced.` | 0    |
| Terminal, empty token, host not declared with `static` | `✗  Token of <host>: <reason>`, `└─ ✗ No token saved.`                                                          | 1    |
