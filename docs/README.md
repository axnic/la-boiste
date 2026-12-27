# La boiste documentation

La boiste runs AI coding agents, for example Claude Code, in an isolated sandbox on your machine. An ADE, for example Orca, drives the agents over SSH. The overview of the project, with the install steps, is in the [README](../README.md).

To install the CLI and msb on a Mac, follow [Install in the README](../README.md#install). For Linux, a full check of a release, mise or the removal, see [How to install la boiste](cli/how-to-install.md).

To contribute (tests, lint, commit conventions, release), see [CONTRIBUTING](../CONTRIBUTING.md) and [Code layout](code-layout.md).

## Start here

There are two paths to a first sandbox:

- **You do it.** [Your first sandbox with Claude Code](getting-started.md).
- **Your AI agent does it.** Give it the prompt of [Quick start](../README.md#with-your-ai-agent). It reads [`llms.txt`](../llms.txt) and runs [`la-boiste onboarding`](cli/commands.md#onboarding). For a change, it reads the [Guide for an AI agent](agent-guide.md). The skill [`skills/configure-sandbox`](../skills/configure-sandbox/SKILL.md) starts the same dialogue: copy its folder to the skills folder of your agent.

Then read:

1. [How to work on one of your projects](sandbox/how-to-work-on-a-project.md)
2. [How to connect an ADE to a sandbox](sandbox/how-to-connect-an-ade.md)
3. [How to allow a domain](sandbox/how-to-allow-a-domain.md)
4. [About the security model](security-model.md)

If something does not work: [How to troubleshoot la boiste](cli/troubleshooting.md).

Keep the [Glossary](glossary.md) and [About the components and how they communicate](architecture.md) open while you read.

## Tutorials

General:

- [Your first sandbox with Claude Code](getting-started.md): from the install on a Mac to a sandbox with Claude Code, a project of the Mac in it, its website in the browser and the work of the agent back.

Sandbox:

- [Building a sandbox with your own dotfiles](sandbox/tutorial-import-dotfiles.md): put your own tools and dotfiles in the sandbox.
- [Building your own sandbox image](sandbox/tutorial-custom-image.md): build a sandbox from your own Dockerfile.

## How-to guides

Sandbox:

- [How to work on one of your projects](sandbox/how-to-work-on-a-project.md): bring a project of GitHub or another forge into the sandbox and get the work out.
- [How to allow a domain](sandbox/how-to-allow-a-domain.md): let the sandbox reach a domain and diagnose a denial.
- [How to use a private registry](sandbox/how-to-use-a-private-registry.md): make npm and uv use a registry of your own.
- [How to connect an ADE to a sandbox](sandbox/how-to-connect-an-ade.md): connect an ADE over SSH.
- [How to recover after a crash](sandbox/how-to-recover-after-a-crash.md): bring a sandbox back to a working state.
- [How to remove a sandbox](sandbox/how-to-remove-a-sandbox.md): remove a sandbox and its unused volumes.
- [How to describe the access of a sandbox](sandbox/how-to-describe-the-access-of-a-sandbox.md): list what the agent can reach with your file.
- [How to run parallel agents](sandbox/how-to-run-parallel-agents.md): run several agents in one sandbox, or keep two clients apart.
- [How to work on a repository that you do not trust](sandbox/how-to-work-on-an-untrusted-repository.md): the most closed path, step by step.
- [How to sign in to Claude Code in a sandbox](sandbox/how-to-sign-in-to-claude-code.md): connect Claude Code to your Claude account.
- [How to sign commits from the sandbox](sandbox/how-to-sign-commits.md): sign git commits with a key of the Host.
- [How to start and stop a sandbox](sandbox/how-to-start-and-stop-a-sandbox.md): start, check and stop a sandbox.

CLI:

- [How to install la boiste](cli/how-to-install.md): Linux, a full check of a release, mise, build from the source, removal.
- [How to change a sandbox](cli/how-to-change-a-sandbox.md): apply a configuration change to an existing sandbox.
- [How to troubleshoot la boiste](cli/troubleshooting.md): find the cause of a problem from its symptom.
- [How to observe la boiste with OpenTelemetry](cli/how-to-observe-with-opentelemetry.md): send the traces and metrics of a build to a collector.

Daemon:

- [How to check and restart the Daemon](daemon/how-to-operate.md): check that the Daemon runs and restart it.

## Reference

General:

- Fields of a Boistefile: [Catalog fields](agent-guide.md#catalog-fields).
- [Glossary](glossary.md): the terms of la boiste.
- [Reference of the boiste library](boiste-library.md): the CUE helpers that a Boistefile imports: hosts, host keys and harness volumes.
- [Verification status](verification.md): the verification status of each statement about tests, and how to verify the open ones.
- [Code layout](code-layout.md): the Go packages, their dependency direction, where to add a change, and the lint rules. For contributors.

Sandbox:

- [Sandbox reference](sandbox/reference.md): image, users, storage, resources and measures.
- [Network reference](sandbox/network-reference.md): network flows, rules and errors.
- [Secrets reference](sandbox/secrets.md): where each secret lives and the limits.

CLI:

- [CLI commands](cli/commands.md): the commands, their options and the exit codes.
- [CLI and the Host](cli/host-integration.md): external programs, files, variables, value sources and the spans and metrics of OpenTelemetry.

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
