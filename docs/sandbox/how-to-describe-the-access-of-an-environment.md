# How to describe the access of an environment

> **In short.** This guide answers one question: "What can the agent reach with my file?" Read the output of `la-boiste plan`, then check four items in other pages: the class of each host, the channels outside the allow list, what a key in `secrets` allows, and the sign-in token of the agent. This page holds no fact of its own. It gives the order and the links.

## Before you start

- You have a `Boistefile.cue` that passes `la-boiste check`.

## Steps

1. Run `la-boiste plan --all`. `--all` shows all the entries, not only the changes since the last `start`.

2. Read the `allow_outbound` list of the sandbox. Each host in it is a place where the agent can send data. For example, the file of [Your first sandbox with Claude Code](../getting-started.md#step-4-read-the-plan) gives:

   ```text
         + allow_outbound       = [
             + "api.anthropic.com:443",
             + "claude.ai:443",
             + "platform.claude.com:443",
             + "registry.npmjs.org:443",
           ]
   ```

   The agent can send data to these four hosts, and to no other host through this list. The order of the list is not the order of the file (see [plan](../cli/commands.md#plan)). `build_allow_outbound` is for the build of the image only. The agent does not reach it.

3. Find the class of each host in [Hosts of the helpers that any third party can use](../security-model.md#hosts-of-the-helpers-that-any-third-party-can-use). A class A host accepts data for any account, also the account of an attacker. In the example, all four hosts are class A. For a host of your own, ask its owner if a third party can keep data on it.

4. Read each `mcp "<server>"` block. The agent reaches the `allow_outbound` of each MCP server through the tools of that server.

5. Find the channels that the plan does not show. Read the column "Exists when" of [Channels that are not in `allowOutbound`](../security-model.md#channels-that-are-not-in-allowoutbound), and compare it with your file: a container engine, `toolset.registries`, MCP servers, a signing key.

6. For each entry in `secrets`, read [Limits](secrets.md#limits). The agent cannot read the value, but it can use the key at each host in `send_to`. Where to put a key that only an MCP server uses is in [The `secrets` field](secrets.md#the-secrets-field).

7. Read [Sign-in of an agent CLI](secrets.md#sign-in-of-an-agent-cli). The sign-in token of the agent CLI is readable in the sandbox.

8. Read [Known limits](../security-model.md#known-limits) for the items that are not verified, for example two environments at the same time.

9. For each item of your result, read its line in [Verification status](../verification.md): [Network](../verification.md#network) for the hosts and the channels, [Secrets](../verification.md#secrets) for the keys and the tokens, [Agents and MCP](../verification.md#agents-and-mcp) for the agent CLIs and the MCP servers. Write "not verified" next to each item that is not verified.

## Check the result

You can write, for your file:

- The list of the hosts that the agent can reach, with the class of each host.
- The channels outside the list that exist for your file, or "none".
- For each key, the hosts where the agent can use it.
- The tokens that the agent can read.

### Example result

For the file of [Your first sandbox with Claude Code](../getting-started.md#step-2-write-the-configuration):

| Item | Result |
|---|---|
| Hosts | `api.anthropic.com`, `claude.ai`, `platform.claude.com` and `registry.npmjs.org`, port 443. All four are class A. |
| Channels outside the list | Registry proxy, MCP aggregator, SSH agent filter: none. The builder (build only), the control path of msb and the SSH port on the loopback exist for each file. |
| Keys | None: the file has no `secrets`. |
| Tokens that the agent can read | The sign-in token of Claude Code, in the volume `claude`. |
| Not verified | The end of the sign-in of Claude Code, and a real agent session with a prompt ([Agents and MCP](../verification.md#agents-and-mcp)). |

## Related

- [About the security model](../security-model.md)
- [How to allow a domain](how-to-allow-a-domain.md)
- [CLI commands: plan](../cli/commands.md#plan)
