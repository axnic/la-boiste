---
titre: La boiste documentation
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# La boiste documentation

La boiste runs AI coding agents, for example Claude Code, in an isolated sandbox on your machine. An ADE, for example Orca, drives the agents over SSH. The overview of the project, with the install steps, is in the [README](../README.md).

Build the CLI with `mise run build`, which makes `bin/la-boiste`. It needs msb 0.8.5 and an SSH client in the `PATH`. These documents describe the product. See [CLI commands](cli/commands.md).

To contribute (tests, lint, commit conventions, release), see [CONTRIBUTING](../CONTRIBUTING.md) and [Code layout](code-layout.md).

## Start here

1. [Your first sandbox with Claude Code](getting-started.md)
2. [How to connect an ADE to a sandbox](sandbox/how-to-connect-an-ade.md)
3. [How to allow a domain](sandbox/how-to-allow-a-domain.md)
4. [About the security model](security-model.md)

If something does not work: [How to troubleshoot la boiste](cli/troubleshooting.md).

Keep the [Glossary](glossary.md) and [About the components and how they communicate](architecture.md) open while you read.

## Tutorials

General:

- [Your first sandbox with Claude Code](getting-started.md): make an environment, start its sandbox and find Claude Code in it.

Sandbox:

- [Building a sandbox with your own dotfiles](sandbox/tutorial-import-dotfiles.md): put your own tools and dotfiles in the sandbox.
- [Building your own sandbox image](sandbox/tutorial-custom-image.md): build a sandbox from your own Dockerfile.

## How-to guides

Sandbox:

- [How to allow a domain](sandbox/how-to-allow-a-domain.md): let the sandbox reach a domain and diagnose a denial.
- [How to connect an ADE to a sandbox](sandbox/how-to-connect-an-ade.md): connect an ADE over SSH.
- [How to recover after a crash](sandbox/how-to-recover-after-a-crash.md): bring an environment back to a working state.
- [How to remove a sandbox](sandbox/how-to-remove-a-sandbox.md): remove a sandbox and its unused volumes.
- [How to run parallel agents](sandbox/how-to-run-parallel-agents.md): run several agents in one sandbox.
- [How to sign in to Claude Code in a sandbox](sandbox/how-to-sign-in-to-claude-code.md): connect Claude Code to your Claude account.
- [How to sign commits from the sandbox](sandbox/how-to-sign-commits.md): sign git commits with a key of the Host.
- [How to start and stop a sandbox](sandbox/how-to-start-and-stop-a-sandbox.md): start, check and stop a sandbox.
- [How to use snapshots](sandbox/how-to-use-snapshots.md): save a sandbox state and restore it. Deferred: la boiste has no snapshot command.

CLI:

- [How to change an environment](cli/how-to-change-an-environment.md): apply a configuration change to an existing environment.
- [How to troubleshoot la boiste](cli/troubleshooting.md): find the cause of a problem from its symptom.

Daemon:

- [How to check and restart the Daemon](daemon/how-to-operate.md): check that the Daemon runs and restart it.

## Reference

General:

- [Glossary](glossary.md): the terms of la boiste.
- [Reference of the boiste library](boiste-library.md): the CUE helpers that a Boistefile imports: hosts, host keys and harness volumes.
- [Platforms](platforms.md): Host platforms, versions and the known limits.
- [Verification status](verification.md): the verification status of each statement about tests, and how to verify the open ones.
- [Code layout](code-layout.md): the Go packages, their dependency direction, where to add a change, and the lint rules. For contributors.

Sandbox:

- [Sandbox reference](sandbox/reference.md): image, users, storage, resources and measures.
- [Network reference](sandbox/network-reference.md): network flows, rules and errors.
- [Secrets reference](sandbox/secrets.md): where each secret lives and the limits.

CLI:

- [CLI commands](cli/commands.md): the commands, their options and the exit codes.
- [CLI and the Host](cli/host-integration.md): external programs, files, variables and exit codes.

Daemon:

- [Daemon reference](daemon/reference.md): processes, files, channels, states and timings.

## Explanation

General:

- [About the components and how they communicate](architecture.md): how the parts fit together.
- [About the security model](security-model.md): what la boiste protects, against what, and the limits.
- [About the technical choices](technical-choices.md): why these technologies.
- [About the configuration](configuration.md): what you can configure, and why one file holds it.

Sandbox:

- [About the sandbox and its ecosystem](sandbox/composition.md): what makes a sandbox and why.
- [About the network of a sandbox](sandbox/network.md): why the network has this shape.

CLI:

- [About the design of the CLI](cli/design.md): why the CLI works as it does.

Daemon:

- [About the Daemon](daemon/about.md): what the Daemon does and why.

## Examples and experiments

- [Examples](../examples/README.md): complete Boistefiles, from the [quickstart](../examples/quickstart/README.md) to the [full reference](../examples/full-reference/README.md).
- [Experimentations](experimentations/): the experiments behind the [technical choices](technical-choices.md).
