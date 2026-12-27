# How to use a private registry

This guide shows how to make the package managers of the sandbox use one or several registries of your own, for example an Artifactory server, for npm and uv. At the end, `la-boiste plan` shows the registry files or variables, one new network rule for each registry host, and a secret for each token.

The products are in the [Reference of the boiste library](../boiste-library.md#languages). The fields of an entry and the support of each tool are in [The registries](../boiste-library.md#the-registries). The rules of the network are in the [Network reference](network-reference.md).

## Before you start

- The sandbox uses the managed image (`mise.#Sandbox`). For another image, do not write `mise.#Sandbox`: the `#mise` of the calls below is then not read.
- You know the URL that the tool reads and the domain of that URL. For Artifactory, the URL of a virtual repository is, for example, `https://artifactory.example.com/artifactory/api/npm/npm-virtual/` for npm, and `https://artifactory.example.com/artifactory/api/pypi/pypi-virtual/simple` for PyPI. Read the exact URL in your Artifactory.
- Each registry is reachable on port 443 with `https`.

## Steps

1. Import the `lang` package and give `#registries` to each tool: a map by name. `host` is the domain of the `url`. `default: true` marks the registry that replaces the public one.

   ```cue
   package lb

   import (
       "la-boiste.dev/boiste/mise/lang"
       "la-boiste.dev/boiste/mise"
   )

   name: "private-registry"
   sandbox: mise.#Sandbox &
       (lang.node & {#registries: art: {url: "https://artifactory.example.com/artifactory/api/npm/npm-virtual/", host: "artifactory.example.com", default: true}}).#use &
       (lang.python.uv & {#registries: art: {url: "https://artifactory.example.com/artifactory/api/pypi/pypi-virtual/simple", host: "artifactory.example.com", default: true}}).#use
   ```

   For npm, `#registries` writes `/home/agent/.npmrc` with `registry=`. For uv, it sets `UV_DEFAULT_INDEX`. Each call opens `artifactory.example.com:443` in `allowOutbound`. With a `default: true` entry, the product does not open its public hosts (`registry.npmjs.org`, `pypi.org`). Do not add them, or the sandbox can reach the public registry too.

2. The two calls install `node`, `python` and `uv` in the managed image. The library sets the build list: the hosts that every build needs, and the hosts that mise needs to install them. The tools come from their public hosts, not from your registry. The hosts of a build with a private registry are not known.

3. Check the file:

   ```text
   la-boiste check
   ```

4. Read the rules, the files and the variables:

   ```text
   la-boiste plan
   ```

5. Apply the change with `la-boiste start`. See [How to change an environment](../cli/how-to-change-an-environment.md).

## Use several registries

Add one entry for each registry. An entry that is not the default is:

- for npm, pnpm, Yarn and Bun, a scoped registry: give it a `scope`. The packages of that scope come from it.
- for pip and uv, an extra index. pip and uv look in the default index and in the extra ones.
- for Go, a proxy that Go tries after the default one.
- for cargo, a named registry that a `Cargo.toml` selects with `registry = "<name>"`.

```cue
package lb

import (
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "two-registries"
sandbox: mise.#Sandbox &
	(lang.node & {#registries: {
		corp: {url: "https://artifactory.example.com/artifactory/api/npm/npm-virtual/", host: "artifactory.example.com", default: true}
		tools: {url: "https://npm.tools.example.com/", host: "npm.tools.example.com", scope: "@tools"}
	}}).#use &
	(lang.python.uv & {#registries: {
		corp: {url: "https://artifactory.example.com/artifactory/api/pypi/pypi-virtual/simple", host: "artifactory.example.com", default: true}
		extra: {url: "https://pypi.extra.example.com/simple", host: "pypi.extra.example.com"}
	}}).#use
```

The `.npmrc` that `la-boiste plan` hashes then holds:

```text
registry=https://artifactory.example.com/artifactory/api/npm/npm-virtual/
@tools:registry=https://npm.tools.example.com/
```

Write a name with `-` between quotes (`"my-reg": {...}`). Remove one host with `allowOutbound: "pypi.extra.example.com:443": null`. With no `default: true` entry, the public registry stays the default and stays open.

## Authenticate to a registry

Add `token` to an entry: a source on the Host, with the same forms as `from` of a secret. The product makes a secret of it, named `REGISTRY_<NAME>_TOKEN`, with `sendTo` set to the `host` of that entry. The MicroVM holds a placeholder. msb puts the real token in the headers of the requests to that `host` only. Each entry has its own secret, so two registries never share a token.

```cue
package lb

import (
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "private-registry-token"
sandbox: mise.#Sandbox &
	(lang.node & {#registries: {
		corp: {
			url:     "https://artifactory.example.com/artifactory/api/npm/npm-virtual/"
			host:    "artifactory.example.com"
			default: true
			token:   env: "ARTIFACTORY_TOKEN"
		}
		tools: {
			url:   "https://npm.tools.example.com/"
			host:  "npm.tools.example.com"
			scope: "@tools"
			token: env: "TOOLS_TOKEN"
		}
	}}).#use
```

`la-boiste plan` shows the secrets `REGISTRY_CORP_TOKEN` and `REGISTRY_TOOLS_TOKEN`. The `.npmrc` holds `//artifactory.example.com/artifactory/api/npm/npm-virtual/:_authToken=${REGISTRY_CORP_TOKEN}`: npm reads the variable, which holds the placeholder.

| Tool | `token` |
|---|---|
| npm, pnpm | Yes, through the `.npmrc` |
| Yarn | Yes, through the `.yarnrc.yml` |
| Bun | Yes, through the `.bunfig.toml` |
| cargo | Yes, in `CARGO_REGISTRIES_<NAME>_TOKEN` |
| pip, uv, Go | Error: the credentials go in the URL as basic auth. msb replaces a placeholder in a Basic header (verified with `git`), but a placeholder in the URL of pip, uv or Go is not known |
| Poetry, Maven, Gradle | Error: not supported yet |

For the tools with an error, write the `secrets` field yourself: see [Secrets](secrets.md#the-secrets-field).

### What was tested

Run on 2026-12-23 (msb 0.8.5), in a MicroVM of a managed image, with the CLI code that writes the files and starts the sandbox. The registries were echo servers that are allowed by `allowOutbound`: `httpbin.org` (the default entry) and `postman-echo.com` (a scoped entry), each with its own token.

- npm 11: `npm config get registry` and `npm config get @echo:registry` gave the two URLs of the `.npmrc`. The variable held `LB_PH_REGISTRY_HTTPBIN_TOKEN`, not the token. `npm view lodash` sent `Authorization: Bearer LB_PH_REGISTRY_HTTPBIN_TOKEN` to `httpbin.org`, and the echo showed `Authorization: Bearer <the real token>`. `npm view @echo/foo` went to `postman-echo.com` with the placeholder of the second token, and not with the first.
- Yarn 4.19: `yarn npm info lodash` read the `.yarnrc.yml` and sent the same header. The echo showed the real token.
- pnpm 12: `pnpm config get registry` gave the URL of the `.npmrc`, and `pnpm add lodash` sent its request to that host. The header of that request was not seen.
- cargo: `cargo search --registry <name>` read the index URL of the `config.toml`.

Not known: the header that pnpm and cargo send with a token, Bun (not installed in the test), a registry that wants a scheme other than `Bearer` (msb replaced the placeholder in a `Bearer` header), a real private registry, and the variables of pip, uv and Go inside a MicroVM.

## Check the result

`la-boiste plan` shows the files (`/home/agent/.npmrc`, `/home/agent/.yarnrc.yml`, `/home/agent/.bunfig.toml`, `/home/agent/.cargo/config.toml`) or the variables (`PIP_INDEX_URL`, `UV_DEFAULT_INDEX`, `GOPROXY`...) and the host rules in `allow_outbound`. The plan shows the text of a new or changed file, so do not write the token in it: use a `{{name}}` with a value from `env`, `command` or `file`. `la-boiste check` ends with `ready`.

In the sandbox, run `npm config get registry` (or `printenv UV_DEFAULT_INDEX`), then an install, and read the error if it fails. See [How to allow a domain](how-to-allow-a-domain.md#diagnose-a-denied-request).

A `.npmrc`, `.yarnrc.yml`, `.bunfig.toml` or `config.toml` in the folder of a project adds to the file of the home folder, or replaces a field of it: a project file that sets `registry` wins.

## Related

- [Reference of the boiste library: Languages](../boiste-library.md#languages): the products, the parameters and the files.
- [Secrets](secrets.md): placeholders and `sendTo`.
- [How to allow a domain](how-to-allow-a-domain.md): the network rules and the diagnosis of a denial.
- [Network reference](network-reference.md): the rules and the errors.
