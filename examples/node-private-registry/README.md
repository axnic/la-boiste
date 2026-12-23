# Private npm registry

The agent installs packages from a registry of your own. The token of the registry stays on the Host.

## What it shows

- `#registries` of `lang.node.pnpm`: a map by name. `default: true` makes the entry replace the public registry.
- `token: env: "NPM_CORP_TOKEN"`: a source on the Host. The product makes a secret named `REGISTRY_CORP_TOKEN` and sets `sendTo` to `npm.example.com`. The sandbox holds a placeholder.
- The network at run time: `npm.example.com:443` is open, and `registry.npmjs.org:443` is closed. The build of the image still reaches `registry.npmjs.org` (it installs Claude Code).

## Prepare

1. Replace `npm.example.com` and the `url` with your registry.
2. Set the variable `NPM_CORP_TOKEN` on the Host.

## Run

```sh
export NPM_CORP_TOKEN=...
la-boiste check
la-boiste plan
```

`plan` shows the secret `REGISTRY_CORP_TOKEN`, the file `/home/agent/.npmrc` and the rule `npm.example.com:443`. It does not show the value of the token.

## Which tools take a token

| Tool | Token |
|---|---|
| npm, pnpm | Yes: `_authToken=${REGISTRY_CORP_TOKEN}` in `.npmrc` |
| Yarn, Bun | Yes |
| cargo | Yes |
| pip, uv, Go | Error: the credential would be in the URL |
| Poetry, Maven, Gradle | Error: not supported yet |

See [How to use a private registry](../../docs/sandbox/how-to-use-a-private-registry.md) and [The registries](../../docs/boiste-library.md#the-registries).

## Status

Verified (2026-12-23, msb 0.8.5, echo servers): npm 11 and Yarn 4.19 sent the real token to the allowed host, and the variable in the sandbox held the placeholder. Not known: a real private registry, the header that pnpm sends, and a registry that wants a scheme other than `Bearer`. This example was checked with `check` and `plan` only: no MicroVM run. See [Verification](../../docs/verification.md).
