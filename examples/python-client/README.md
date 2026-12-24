# Python client

A freelance setup: one environment for each client, with Claude Code, Codex, Python with uv, a private GitHub repository and an API key.

## What it shows

- Two agents, each with its own sign-in volume.
- A token for `git` and an API key in `secrets`: the sandbox holds a placeholder, and msb puts the value in the request to the `sendTo` host only.
- The narrowest network: the hosts of the products, and one domain of the client on port 443.
- `strict: true`: a rule on a port other than 443 does not work, and `check` lists it ([Strict mode](../../docs/sandbox/network-reference.md#strict-mode)).
- One name, and one set of volumes, for each client: the data of two clients is never in the same volume.

## Run

Save the token and the key in the two files of `secrets`, then:

```sh
la-boiste check
la-boiste plan    # shows each secret by name and source, never its value
la-boiste start
la-boiste ssh
```

In the sandbox, tell `git` to send the token (see [How to work on one of your projects](../../docs/sandbox/how-to-work-on-a-project.md#give-a-token-for-a-private-repository-and-a-push)), clone the repository and run `uv sync`.

For a second client, copy the folder and change `name`, the files of the secrets and the host of the API. See [How to run parallel agents](../../docs/sandbox/how-to-run-parallel-agents.md).

## Variant: a forge on your local network

A Gitea server at `192.168.1.20:3000` needs one rule: `allowOutbound: "192.168.1.20:3000": true`. This opens the local network: `plan` marks the rule and `check` warns. The other machines stay closed. A server on the local network cannot receive a `secrets` value, so the token is an `env` variable that the agent can read: use a token for one repository. See [Known limits](../../docs/security-model.md#known-limits).

## Limits

- The token limits the repository, not the branch. To let the agent push only `agent/*`, protect `main` on the forge: la boiste has no rule for it.
- A host in `sendTo` that echoes a header gives the value back to the agent: see [Secrets reference](../../docs/sandbox/secrets.md).
