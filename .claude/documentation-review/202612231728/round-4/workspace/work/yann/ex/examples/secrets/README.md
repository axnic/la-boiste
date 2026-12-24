# Secrets

How to give a token or a password to the sandbox and to an MCP server.

## Which one to use

| Way | The agent sees the value | Use it for |
|---|---|---|
| `secrets` | No | A token sent in an HTTP header to the servers in `sendTo`. Prefer this one. |
| `env` | Yes | A value that a tool needs to read or to transform |
| `toolset.registries` | No | A container registry |
| `mounts` with `kind: "file"` | Yes, inside that MicroVM | A tool that reads a credential file |

A value comes from a variable of the Host (`from: env:`), from a command (`from: command:`) or from a file of the Host (`from: file:`). A file gives its content without the last newline. The MicroVM does not get the file. A registry uses `password: from:` in the same way. A variable of the Host is lost after a reboot: prefer `command` or `file`.

## Run

```sh
export NPM_TOKEN="..."
# The fnox secrets of Boistefile.cue: give each token the fewest rights.
# The validation ran with a fake fnox, not the real tool.
la-boiste check
la-boiste plan    # names and sources, never values
la-boiste start
```

In the sandbox:

```sh
echo "$GH_TOKEN"            # a placeholder: LB_PH_GH_TOKEN
gh api user                 # api.github.com gets the real token
echo "$SENTRY_DSN"          # the real value
```

## What the agent sees

- The variable holds a placeholder. Root found no real value in the environment, the command lines or the files of the MicroVM. An SSH session holds the same placeholder.
- A request to a host in `sendTo` gets the real value in an HTTP header: `Authorization: Bearer`, a custom header such as `x-api-key`, or `Authorization: Basic`. In a Basic header, msb replaces the placeholder inside the base64 text. Git over HTTPS builds this header.
- A request with the placeholder to another host fails. msb refuses the request with HTTP 403 `secret_policy_denied` when it runs alone. With la boiste, the sandbox gets a connection reset and no 403, and the other host gets no request.

## Limits of `secrets`

- msb replaces the value in HTTP headers only. A query string, a body or a protocol that is not HTTP keeps the placeholder. Git over SSH, a signature or a database protocol cannot use a secret. Use `env` or a file mount for them.
- The agent cannot read the value, unless a host in `sendTo` sends the header back (see [Limits](../../docs/sandbox/secrets.md#limits)). It can use the secret at each of these hosts.
- If the declared host sends the header back, the sandbox reads the value.
- The placeholder is `LB_PH_<NAME>`, with no `$`. A tool that checks the format of a key sees `LB_PH_<NAME>`, not a real key shape.
- A placeholder in a query string stays a placeholder. The real value goes in headers only.
- If the declared host reflects the `Authorization` header, the answer shows the real value.

## Two cases to know

- The server `postgres` reaches `db.example.com:5432`. This domain rule on port 5432 turns strict mode off for this server, and `check` gives a warning for it (see [Strict mode](../../docs/sandbox/network-reference.md#strict-mode)). A full PostgreSQL login is not tested. See [Protocols that are not HTTP](../../docs/sandbox/network.md#protocols-that-are-not-http).
- `GH_TOKEN` goes to `api.github.com`, for `gh`. `git` over HTTPS needs `github.com` in `sendTo` and a credential helper: see [How to work on one of your projects](../../docs/sandbox/how-to-work-on-a-project.md#give-a-token-for-a-private-repository-and-a-push).

## Limits of a mounted file

A file with mode 0600 on the Host belongs to `root` in the MicroVM. A server that runs as another user cannot read it.

See [Secrets reference](../../docs/sandbox/secrets.md).
