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
# The fnox secrets of la-boiste.cue: give each token the fewest rights.
la-boiste check
la-boiste plan    # names and sources, never values
la-boiste start
```

In the sandbox:

```sh
echo "$GH_TOKEN"            # a placeholder, by default $MSB_GH_TOKEN
gh api user                 # api.github.com gets the real token
echo "$SENTRY_DSN"          # the real value
```

## What the agent sees

[Experiment 10](../../experimentations/10-sandbox-secrets/RESULT.md) tested `secrets` with a simulated agent in the sandbox:

- The variable holds a placeholder. Root found no real value in the environment, the command lines or the files of the MicroVM. An SSH session holds the same placeholder.
- A request to a host in `sendTo` gets the real value in an HTTP header: `Authorization: Bearer`, a custom header such as `x-api-key`, or `Authorization: Basic`. In a Basic header, msb replaces the placeholder inside the base64 text. Git over HTTPS builds this header.
- A request with the placeholder to another host fails. msb stops it with HTTP 403 `secret_policy_denied`, and the other host gets no request.

## Limits of `secrets`

- msb replaces the value in HTTP headers only. A query string, a body or a protocol that is not HTTP keeps the placeholder. Git over SSH, a signature or a database protocol cannot use a secret. Use `env` or a file mount for them.
- The agent cannot read the value, but it can use the secret at each host in `sendTo`.
- If the declared host sends the header back, the sandbox reads the value.
- The default placeholder starts with `$`. A tool that URL-encodes it breaks the substitution. A tool that checks the format of a key sees `$MSB_<NAME>`, not a real key shape.
- No real agent session and no real tool ran in the tests. `gh` and `git` did not run.

## Limits of a mounted file

A file with mode 0600 on the Host belongs to `root` in the MicroVM. A server that runs as another user cannot read it.

See [Secrets reference](../../docs/sandbox/secrets.md).
