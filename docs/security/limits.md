# Limits

These limits come on top of those of the [network](network.md#network), of [secrets](secrets.md#secrets) and of
[MCP, builder and volumes](mcp-builder-volumes.md). What is not proven is in [to validate](to-validate.md).

## Paths outside the network rules

`plan` does not list these paths with your network rules.

| Path | Open when | What it reaches |
|---|---|---|
| [Registry proxy](secrets.md#keys) | Container engine or `registries` | Any public registry, and your declared ones |
| [MCP servers](mcp-builder-volumes.md#mcp) | A server is declared | What each server can reach |
| [SSH agent filter](secrets.md#keys) | A signing key is declared | Signatures with that key |
| Control channel of msb | Always | The Daemon gets the output of its commands, not cleaned |
| SSH forwarding of your agent | You add `-A` or `ForwardAgent` | Your whole SSH agent, past the filter |

Do not add `-A` or `ForwardAgent` to the SSH configuration of a sandbox. Output that root in the sandbox chooses can
reach your terminal.

## Your computer

- The ports of HTTP MCP servers, of a build, of `port-forward` and of `ssh -L` are on `127.0.0.1`. Every user of the
  Host can connect to them: they ask for no sign-in. Do not build on a computer that
  you share with people that you do not trust. Other users cannot open the state directory; for `~/.microsandbox`,
  [nobody checked](to-validate.md#network).
- The Daemon runs on the Host with your rights, and reads data from the sandbox. A defect in it, in msb or in the
  hypervisor gives the sandbox your rights.
- The first SSH connection accepts the host key of the sandbox with no check.
- msb keeps images, volumes and disks in `~/.microsandbox`, outside the state of la boiste.

## Over time

- A volume survives `stop`, `rebuild` and `remove`. A hijacked agent can leave a hook or a configuration that acts in
  the next session. For an untrusted repository, follow [these steps](README.md#untrusted-code).
- The agent CLIs of a managed image have no fixed version. Two builds of one file can differ.
- A forge token can limit the repository, not the branch. Protect your main branch on the forge.

## Not available

- No audit log of the network requests. `la-boiste logs` shows the signatures and the registry proxy connections of the
  Daemon, not the requests of the sandbox.
- La boiste sets no size limit on a `dir` volume. An agent can fill your disk.
- Two sandboxes on one `disk` volume can corrupt it.
- Sandboxes share one Host. Two that sign in with one agent account share the rights of that account.
