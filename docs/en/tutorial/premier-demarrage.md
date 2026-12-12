# Tutorial: from clone to a first SSH session

This tutorial takes you from the cloned repository to an SSH session open in the agent-sandbox, with a `boiste status` read line by line.

The agent-sandbox is the Docker container where the coding agent works. The host is your machine. The commands below run on the host unless stated otherwise.

Related pages: [the agent-sandbox](../explanation/lieux/agent-sandbox.md), [the host CLI](../explanation/lieux/cli-utilisateur.md), [the command reference](../reference/cli-utilisateur.md), [the mise tasks](../reference/taches-mise.md).

This walkthrough is written for macOS. On Linux, it is not verified.

## Before you start

You need:

- Docker answering (OrbStack, for example);
- `mise` installed;
- an SSH agent with at least one key loaded. To check: `ssh-add -L` prints a line;
- the cloned repository: `git clone <repository-url> boiste`.

## 1. Install the tools and build the binaries

In the repository folder:

```sh
cd boiste
mise trust
mise install
mise run build
```

The `build` task creates two binaries: `bin/boiste` (the host CLI) and `bin/boiste-agent` (the agent-sandbox CLI).

Check that the first one exists:

```sh
ls bin/boiste
```

The command prints `bin/boiste`.

## 2. Prepare the host

```sh
mise run install
```

This task runs the steps below. The task file does not set their order, except `ssh:certificate:renew` after `ssh:ca`, then `git:identity` and `image:build` last:

1. `setup:dirs`: creates the state folders and an empty `mcp.json`;
2. `grpc:ca`: creates the certificate authority for the link between the supervisor and the agent;
3. `ssh:ca`: creates the host SSH certificate authority;
4. `ssh:certificate:renew`: creates your SSH key and signs a 365-day certificate;
5. `ssh:config`: writes the `~/.ssh/config.d/boiste` block;
6. `git:identity`: writes your git identity to `.env`;
7. `image:build`: builds the stack images (`docker compose build`), the vMCP one included. This step can take several minutes.

On a terminal, `git:identity` asks four questions:

- your name;
- your email;
- the public key that signs commits;
- the public key that pushes (leave empty to use the keys of the forwarded SSH agent).

The first three have a default value, read from the git config. Press Enter to keep it.

The following message is printed before `git:identity` and `image:build`, which run after it:

```text
Installation done. Next: mise run build, then bin/boiste up
```

The `git:identity` questions and the image build (`image:build`) therefore come after this message.

Each step can be rerun safely: what exists is kept.

## 3. Start the agent-sandbox

```sh
bin/boiste up
```

The images are already built by `mise run install`. The command ends with:

```text
└─ To check: boiste status.
```

If it fails, read the message above the summary. The supervisor log is in `~/.local/state/boiste/supervisor.log`.

## 4. Read the state

```sh
bin/boiste status
```

The supervisor answers. You read one line per check:

```text
✓  supervisor      running for 1m2s, 0 session(s) open
✓  agent-sandbox   running
✓  registry        running
–  relay           no port relayed
✓  idle            stop in 29m50s without session
✓  boiste-agent    responds
–  vMCP            no MCP linked
✓  registry        zot registry:5000 reachable, authentication required
✓  BuildKit        buildkit:1234
✓  Claude MCP      boiste connected
```

The last line, `Claude MCP`, depends on Claude in the agent-sandbox: see [the status](../reference/statut.md).

The vMCP is a service that groups your MCP servers. As long as you have not linked any MCP server, this service does not start. The `vMCP` line is therefore `–` (skipped) with `no MCP linked`. This is not an error: `boiste status` does not exit with code 1 for this line. To fix it, link a server: [Expose your MCP servers to the agent-sandbox](../how-to/mcp.md).

If you read `Supervisor stopped: run boiste up.`, step 3 did not succeed.

## 5. Open the SSH session

```sh
ssh boiste
```

What happens?

1. `boiste ssh` checks your SSH certificate.
2. It opens a session on the supervisor.
3. The supervisor starts the agent-sandbox if needed. In that case, `boiste ssh` prints two steps on stderr, each with a spinner: `Starting the agent-sandbox`, then `Waiting for sshd`. If the agent-sandbox is already running, nothing is printed.
4. The connection is relayed to sshd.

You see the welcome banner, with the line:

```text
User            agent@boiste
```

You are in the agent-sandbox, as the `agent` user.

Leave this session open.

## 6. See the session from the host

Open a second terminal on the host:

```sh
bin/boiste status
```

The `supervisor` line shows `1 session(s) open`. The `idle` line shows `1 session(s) open: no stop`.

## 7. Close the session

In the first terminal:

```sh
exit
```

If no session remains, the agent-sandbox stops by itself after 30 minutes without activity. To change this timeout: [Set the idle timeout](../how-to/delai-d-inactivite.md).

To stop everything right away: `bin/boiste down`.

## Going further

- [Expose your MCP servers to the agent-sandbox](../how-to/mcp.md)
- [Diagnose a problem](../how-to/diagnostiquer.md)
- [Update the *boiste*](../how-to/mettre-a-jour.md)
