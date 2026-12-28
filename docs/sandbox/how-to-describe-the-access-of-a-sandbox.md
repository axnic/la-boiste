# How to describe the access of a sandbox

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

   The agent can send data to these four hosts, and to no other host through this list. The order of the list is not the order of the file (see [plan](../cli/commands.md#plan)). `image.build.allow_outbound` is for the build of the image only. The agent does not reach it. The line `allow_outbound = []   # no network` shows an empty list (see [plan](../cli/commands.md#plan)).

3. Find the class of each host in [Hosts of the helpers that any third party can use](../security-model.md#hosts-of-the-helpers-that-any-third-party-can-use). A class A host accepts data for any account, also the account of an attacker. In the example, all four hosts are class A. For a host of your own, ask its owner if a third party can keep data on it.

4. Read each `mcp "<server>"` block. The agent reaches the `allow_outbound` of a server in a MicroVM through its tools. A block with `host_command` is a Host server: through its tools, the agent can reach all that you can reach on the Host (see [Host MCP servers](../security-model.md#host-mcp-servers)).

5. Find the channels that the plan does not show. Read the column "Exists when" of [Channels that are not in `allowOutbound`](../security-model.md#channels-that-are-not-in-allowoutbound), and compare it with your file: a container engine, `toolset.registries`, MCP servers, a signing key. The control path of msb exists for each file. The builder exists for each image that is built (with the two Alpine mirrors on all ports, which `plan` does not show, and a port on the loopback of the Host). List them too.

6. For each entry in `secrets`, read [Limits](secrets.md#limits). The agent cannot read the value, unless a host in `sendTo` sends the header back (see [Limits](secrets.md#limits)). It can use the key at each of these hosts. Where to put a key that only an MCP server uses is in [The `secrets` field](secrets.md#the-secrets-field).

7. Read [Sign-in of an agent CLI](secrets.md#sign-in-of-an-agent-cli). The sign-in token of the agent CLI is readable in the sandbox.

8. Read [Known limits](../security-model.md#known-limits) for the items that are not known, for example wildcard rules.

9. For each item of your result, read its line in [Verification status](../verification.md): [Network](../verification.md#network) for the hosts and the channels, [Secrets](../verification.md#secrets) for the keys and the tokens, [Agents and MCP](../verification.md#agents-and-mcp) for the agent CLIs and the MCP servers. Write "not known" next to each item that is not known.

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
| Channels outside the list | Registry proxy, MCP service, SSH agent filter: none. The builder (build only, with a port on the loopback of the Host) and the control path of msb exist for each file. |
| Keys | None: the file has no `secrets`. |
| Tokens that the agent can read | The sign-in token of Claude Code, in the volume `claude`. |
| Not known | That the sign-in of Claude Code stays after a new `la-boiste ssh` ([Agents and MCP](../verification.md#agents-and-mcp)). |

A second file uses `agentic.claude` and `agentic.codex`, GitHub over HTTPS (`github.com:443`, `api.github.com:443`), and two entries in `secrets`: `GH_TOKEN` with `sendTo: {"github.com": true}`, and `OPENAI_API_KEY` with `sendTo: {"api.openai.com": true}`, for Codex in [API key mode](secrets.md#sign-in-of-an-agent-cli). The `secrets` do not change the class of a host.

| Item | Result |
|---|---|
| Hosts | Class A: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.openai.com`, `chatgpt.com`, `github.com` and `api.github.com`. Class B: `auth.openai.com`. All on port 443. See [the classes](../security-model.md#hosts-of-the-helpers-that-any-third-party-can-use). |
| Channels outside the list | Registry proxy, MCP service, SSH agent filter: none. The builder (build only, with a port on the loopback of the Host) and the control path of msb exist for each file. See [Channels](../security-model.md#channels-that-are-not-in-allowoutbound). |
| Keys | `GH_TOKEN` at `github.com`. `OPENAI_API_KEY` at `api.openai.com`. See [Limits](secrets.md#limits). |
| Tokens that the agent can read | The sign-in token of Claude Code, in the volume `claude`. In API key mode, `auth.json` of Codex holds the placeholder. See [Sign-in of an agent CLI](secrets.md#sign-in-of-an-agent-cli). |
| Not known | Codex in API key mode, a real agent session with a placeholder ([Secrets](../verification.md#secrets)). That the sign-in of Claude Code stays after a new `la-boiste ssh` ([Agents and MCP](../verification.md#agents-and-mcp)). |

The [Python client example](../../examples/python-client/README.md) is a third file of the same kind, with one API key for a client. Read its `plan` in the same way.

## Related

- [About the security model](../security-model.md)
- [How to allow a domain](how-to-allow-a-domain.md)
- [CLI commands: plan](../cli/commands.md#plan)
