# How to use a private registry

This guide shows how to make the package managers of the sandbox use a registry of your own, for example an Artifactory server, for npm and uv. At the end, `la-boiste plan` shows the registry variables and one new network rule, `<host>:443`.

The products are in the [Reference of the boiste library](../boiste-library.md#languages). The rules of the network are in the [Network reference](network-reference.md).

## Before you start

- The sandbox uses the managed image (`mise.#Sandbox`). For another image, do not write `mise.#Sandbox`: the `#mise` of the calls below is then not read.
- You know the URL that the tool reads and the domain of that URL. For Artifactory, the URL of a virtual repository is, for example, `https://artifactory.example.com/artifactory/api/npm/npm-virtual/` for npm, and `https://artifactory.example.com/artifactory/api/pypi/pypi-virtual/simple` for PyPI. Read the exact URL in your Artifactory.
- The registry is reachable on port 443.

## Steps

1. Import the `lang` package and call `#use` with `#registry` for each tool. `host` is the domain of the URL.

   ```cue
   package lb

   import (
       "la-boiste.dev/boiste/lang"
       "la-boiste.dev/boiste/mise"
   )

   name: "private-registry"
   sandbox: mise.#Sandbox &
       (lang.node & {#registry: {url: "https://artifactory.example.com/artifactory/api/npm/npm-virtual/", host: "artifactory.example.com"}}).#use &
       (lang.python.uv & {#registry: {url: "https://artifactory.example.com/artifactory/api/pypi/pypi-virtual/simple", host: "artifactory.example.com"}}).#use &
   {
       #mise: packages: libatomic: true
   }
   ```

   `#registry` sets `NPM_CONFIG_REGISTRY` for node, and `UV_DEFAULT_INDEX` for uv. It opens `artifactory.example.com:443` in `allowOutbound`. With a `#registry`, the product does not open its public hosts (`registry.npmjs.org`, `pypi.org`). Do not add them, or the sandbox can reach the public registry too.

2. The two calls install `node`, `python` and `uv` in the managed image. The library sets the build list: the hosts that every build needs, and the hosts that mise needs to install them (the `#use` of each call adds its own). The tools come from their public hosts, not from your registry. The hosts of a build with a private registry are not verified.

3. Check the file:

   ```text
   la-boiste check
   ```

4. Read the rules and the variables:

   ```text
   la-boiste plan
   ```

5. Apply the change with `la-boiste start`. See [How to change an environment](../cli/how-to-change-an-environment.md).

## Authenticate to the registry

Add `token` to `#registry`: a source on the Host, with the same forms as `from` of a secret. The product makes a secret of it, with `sendTo` set to the `host`. The MicroVM holds a placeholder. msb puts the real token in the headers of the requests to the `host` only.

```cue
package lb

import (
	"la-boiste.dev/boiste/lang"
	"la-boiste.dev/boiste/mise"
)

name: "private-registry-token"
sandbox: mise.#Sandbox & (lang.node.bun & {#registry: {
	url:   "https://artifactory.example.com/artifactory/api/npm/npm-virtual/"
	host:  "artifactory.example.com"
	token: env: "ARTIFACTORY_TOKEN"
}}).#use
```

`la-boiste plan` shows the secret `BUN_CONFIG_TOKEN`. Only Bun (`BUN_CONFIG_TOKEN`) and Yarn (`YARN_NPM_AUTH_TOKEN`, with `YARN_NPM_ALWAYS_AUTH`) accept `token`. For npm, pnpm, pip, uv and Go, `token` is an error with the reason: see [Reference of the boiste library](../boiste-library.md#result). For these tools, write the `secrets` field yourself: see [Secrets](secrets.md#the-secrets-field).

What was tested (msb 0.8.5):

- Bun and Yarn, run on the Host against a local server: Bun sends `Authorization: Bearer <value>` with `BUN_CONFIG_TOKEN`. Yarn sends the same header with `YARN_NPM_AUTH_TOKEN` and `YARN_NPM_ALWAYS_AUTH=true`, and no header without the second variable. npm sends it with `npm_config_//<host>/:_authToken` or with an `.npmrc` that holds `${VAR}`. It did not send it with `NPM_CONFIG__AUTHTOKEN`.
- In a MicroVM, with the CUE output of the product: the variable holds `LB_PH_BUN_CONFIG_TOKEN`, not the token. A request from the MicroVM with `Authorization: Bearer $BUN_CONFIG_TOKEN` to the `host` reached an echo server with the real token in the header. The same request to another allowed host was refused by msb (`secret_policy_denied`).

Not known: Bun or Yarn run inside a MicroVM, and a real private registry. The placeholder is replaced in a `Bearer` header only: a registry that wants another scheme is not known.

## Check the result

`la-boiste plan` shows `NPM_CONFIG_REGISTRY` and `UV_DEFAULT_INDEX` in `env`, and `artifactory.example.com:443` in `allow_outbound`. The plan shows the names of the variables, not the URL. `la-boiste check` ends with `ready`.

Not verified: a build or a run with a real registry, and that each tool reads its registry variable inside a MicroVM. The tests of la boiste check that the variable and the rule are set. They do not check that npm, uv or the registry accept the request. In the sandbox, run `npm config get registry` and `printenv UV_DEFAULT_INDEX`, then an install, and read the error if it fails. See [How to allow a domain](how-to-allow-a-domain.md#diagnose-a-denied-request).

## Related

- [Reference of the boiste library: Languages](../boiste-library.md#languages): the products, the parameters and the variables.
- [Secrets](secrets.md): placeholders and `sendTo`.
- [How to allow a domain](how-to-allow-a-domain.md): the network rules and the diagnosis of a denial.
- [Network reference](network-reference.md): the rules and the errors.
