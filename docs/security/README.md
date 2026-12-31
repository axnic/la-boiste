# Security

La boiste does not make an agent safe. It limits what the agent can reach, and you choose that limit in the Boistefile.

- [Network](network.md): the outbound filter and its strict mode.
- [Secrets](secrets.md): tokens, SSH keys and registry credentials.
- [MCP, builder and volumes](mcp-builder-volumes.md): the parts that reach outside the sandbox.
- [Limits](limits.md): what stays open.
- [To validate](to-validate.md): what nobody has proven.

## Threat

The attacker is the code in the sandbox. A web page, a file or a dependency gives the agent hostile instructions, or the
agent makes a mistake. It can also be an untrusted repository or a hostile MCP server.

La boiste protects your files, the services of your computer and local network, and your secrets.

It assumes the following. If one is false, it protects nothing.

- The Host is trusted. Any process of your user can read the state and the volumes, and change the Boistefile.
- msb is trusted. It runs the MicroVMs, filters the network, decrypts HTTPS and holds the values of your secrets.
- The hypervisor holds.

Out of scope: a person or malware that already runs on your Host, an escape through a defect of msb or of the
hypervisor, and what an allowed host does with what it receives. La boiste does not read what the agent writes or sends.
[Limits](limits.md) lists what stays open.

## Untrusted code

To let an agent work on a repository that you do not trust:

1. Make a sandbox for it alone, with its own `name` and volumes.
2. Set `strict: true` in `sandbox`. Remove `scm.github.#use` and each host, secret and MCP server that the work does not
   need: each one is a way out.
3. Move the code in and out with [Git over SSH](../cli/README.md#access), not with a forge. Do not open the clone in an
   editor on your computer: a repository can run code there.
4. Read the result of `git fetch` before you check it out, and run it in the sandbox only.
5. At the end, [remove](../day-2/clean-up.md#one-sandbox) the sandbox and its volumes, and revoke the session of the
   agent in your account.

## Boundaries

Three boundaries hold the agent.

| Boundary | Effect |
|---|---|
| A MicroVM with its own kernel | Root in the sandbox is root in the MicroVM only. |
| A network filter in [msb](../architecture/README.md#msb), outside the MicroVM | Root in the sandbox cannot change it. |
| No network route to the Host | The sandbox reaches the Daemon over one [channel](../architecture/connections.md#channel). |

Assume that the agent is root in its sandbox. With Docker, the agent user is in the `docker` group, which gives root.
The agent user and the relay processes in the sandbox are not security boundaries. Root in the sandbox is not a flaw.

By default the sandbox reaches no host, and not your computer, your local network or the cloud metadata address
([network](network.md#network)). Each thing that you declare opens a way through: a host, a volume, a Host file, a key,
an MCP server, a registry.

## Approval

A Boistefile can run commands on your Host and open your network. Read a file that you did not write, then run
`la-boiste plan`. `start`, `build` and `rebuild` ask before they apply a change, and no flag accepts everything.
See [approval](../cli/changes.md#approval).

You approve:

- each new or changed command that runs on the Host: `from: command:` values and Host MCP servers;
- each image to build;
- the changes of the plan: images, volumes, mounts, network, resources and
  [values](../configuration/values-and-secrets.md).

> [!WARNING]
> Some changes are applied with no question ([issue 7](https://github.com/axnic/la-boiste/issues/7)): the `push` list
> of a registry, the `transport`, `port` and `path` of an MCP server, the folder where a Host MCP server runs, a
> `knownHosts` domain or key, the resources of an image build, a reminder, a literal SSH key (`git.sign`, `sshAgent`),
> and a literal value of `files`. Compare the file itself when you update it from someone else.

- A command is approved by its text. If it runs a script, a change of the script asks nothing.
- An approval ID proves that the change was named, not that a person read it. An agent with a shell on your Host can
  give the IDs.
- The Daemon reads the copy of the configuration that `start` saved, and runs approved commands only.

## Report

Report a vulnerability privately, as [SECURITY.md](../../SECURITY.md#report-a-vulnerability) says. Do not open a public
issue. Releases are signed with cosign and carry a build provenance: [verify a
release](../../SECURITY.md#verify-a-release).
