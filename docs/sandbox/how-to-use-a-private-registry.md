# How to use a private registry

This guide shows how to make the package managers of the sandbox use a registry of your own, for example an Artifactory server, for npm and uv. At the end, `la-boiste plan` shows the registry variables and one new network rule, `<host>:443`.

The helpers are in the [Reference of the boiste library](../boiste-library.md#languages). The rules of the network are in the [Network reference](network-reference.md).

## Before you start

- The sandbox uses the managed image (`image: from: mise`). For another image, add `#install: false` to each call below.
- You know the URL that the tool reads and the domain of that URL. For Artifactory, the URL of a virtual repository is, for example, `https://artifactory.example.com/artifactory/api/npm/npm-virtual/` for npm, and `https://artifactory.example.com/artifactory/api/pypi/pypi-virtual/simple` for PyPI. Read the exact URL in your Artifactory.
- The registry is reachable on port 443.

## Steps

1. Import the `lang` package and call `#use` with `#registry` for each tool. `host` is the domain of the URL.

   ```cue
   package lb

   import (
   	"la-boiste.dev/boiste"
   	"la-boiste.dev/boiste/lang"
   )

   name: "private-registry"
   sandbox: {
   	(lang.node.#use & {#registry: {url: "https://artifactory.example.com/artifactory/api/npm/npm-virtual/", host: "artifactory.example.com"}}).out
   	(lang.python.uv.#use & {#registry: {url: "https://artifactory.example.com/artifactory/api/pypi/pypi-virtual/simple", host: "artifactory.example.com"}}).out
        image: build: allowOutbound: boiste.mise.base & lang.node.buildOutbounds & lang.python.uv.buildOutbounds
   }
   ```

   `#registry` sets `NPM_CONFIG_REGISTRY` for node, and `UV_DEFAULT_INDEX` for uv. It opens `artifactory.example.com:443` in `allowOutbound`. It does not open the public hosts (`registry.npmjs.org`, `pypi.org`): do not add `lang.node.outbounds`, or the sandbox can reach the public registry too.

2. The two calls install `node`, `python` and `uv` in the managed image. The build list holds `boiste.mise.base`, which every build needs, and the hosts that mise needs to install them. The tools come from their public hosts, not from your registry. The hosts of a build with a private registry are not verified.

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

The helper sets the URL only. The mechanism of la boiste for a token is `secrets` with `sendTo`: the MicroVM holds a placeholder, and msb puts the real value in the HTTP headers of the requests to the host.

```cue
sandbox: secrets: ARTIFACTORY_TOKEN: {
	from: env: "ARTIFACTORY_TOKEN"
	sendTo: {"artifactory.example.com": true}
}
```

`sendTo` accepts the host because `#registry` opens it. Whether npm or uv sends the token in a header that msb replaces is not known. Whether the tool reads the variable `ARTIFACTORY_TOKEN` is a question of its configuration, which this guide does not cover. See [Secrets](secrets.md#the-secrets-field).

## Check the result

`la-boiste plan` shows `NPM_CONFIG_REGISTRY` and `UV_DEFAULT_INDEX` in `env`, and `artifactory.example.com:443` in `allow_outbound`. The plan shows the names of the variables, not the URL. `la-boiste check` ends with `ready`.

Not verified: authentication to a private registry, a build or a run with a real registry, and that each tool reads its registry variable inside a MicroVM. The tests of la boiste check that the variable and the rule are set. They do not check that npm, uv or the registry accept the request. In the sandbox, run `npm config get registry` and `printenv UV_DEFAULT_INDEX`, then an install, and read the error if it fails. See [How to allow a domain](how-to-allow-a-domain.md#diagnose-a-denied-request).

## Related

- [Reference of the boiste library: Languages](../boiste-library.md#languages): the products, the parameters and the variables.
- [Secrets](secrets.md): placeholders and `sendTo`.
- [How to allow a domain](how-to-allow-a-domain.md): the network rules and the diagnosis of a denial.
- [Network reference](network-reference.md): the rules and the errors.
