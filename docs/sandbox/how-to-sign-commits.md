# How to sign commits from the sandbox

This guide shows you how to sign git commits in the sandbox with an SSH key of the Host. The private key stays on the Host. The sandbox can only ask for a signature, and only with the key that you declare.

The mechanism is in [About the components and how they communicate](../architecture.md). The term "SSH agent filter" is in the [Glossary](../glossary.md).

## What you need

- An SSH agent runs on the Host and holds the signing key.
- A signing key that is new: make a new key for it. Register it as an access key (an authentication key) only if you want to push over SSH: see [Push the commit](#push-the-commit).
- You know the public key of the signing key.
- Git signs with SSH keys only. GPG and X.509 signing are not supported.
- The sandbox uses the managed image (`mise.#Sandbox`). The library builds `/etc/gitconfig` from `git`, and the CLI writes it at each start. It is not in the image.

## Declare the key

In `Boistefile.cue`, declare these items in `#mise` of the sandbox (import `la-boiste.dev/boiste/mise`, and see the [daily-driver example](../../examples/daily-driver/Boistefile.cue) for a full file with products):

```cue
sandbox: mise.#Sandbox & {
	#mise: {
		packages: {"openssh-keygen": true}

		// The CLI reads the key once and records it in Boistefile.lock.
		knownHosts: "github.com": "auto"

		// The CLI reads the public key at each start. The private key stays on the Host.
		// Or write the key: sign: "ssh-ed25519 AAAA..."
		git: {name: "Me", email: "me@example.org", sign: from: file: "~/.ssh/lb_signing.pub"}
	}
}
```

1. `git.name` and `git.email` give the identity of the commits.
2. `git.sign` is the public key that signs the commits. The SSH agent filter shows only this key to the sandbox. Read it from the Host with `from`, as in `env`: `file`, `env` or `command`. The CLI reads a `from` source on the Host at each start, and writes the key in `/etc/gitconfig` of the sandbox. The key is public. The library also sets `sshAgent` to this key. As an alternative, write the key in the file. Without `git.sign`, the commits are not signed.
3. The package `openssh-keygen` goes in the image (`packages`). Git calls `ssh-keygen` to sign. Without it, the commit fails with "cannot run ssh-keygen".
4. `knownHosts` gives the SSH host key of the forge to the sandbox: the CLI writes `/etc/ssh/ssh_known_hosts` at each start. With `"auto"`, the CLI resolves the key once and records it and its fingerprint in `Boistefile.lock`. Commit this file. For GitHub, GitLab.com, Bitbucket Cloud, SourceHut and Codeberg, the CLI reads the key from a source of the forge over HTTPS. For another forge, it reads the key from the SSH server: check the fingerprint that `start` or `lock` shows. The helpers `scm.<forge>.knownHosts` and `scm.<forge>.outbounds` give the values for the main forges, for example `scm.github.knownHosts` (see the [reference of the boiste library](../boiste-library.md#forges)).

The [daily-driver example](../../examples/daily-driver/Boistefile.cue) holds a full file.

### If the sandbox uses a Dockerfile or an existing image

A sandbox from a Dockerfile or from an existing image has no `git` setting, because `git` is an input of `#mise`. The configuration declares no signing key, so the SSH agent filter shows no key to the sandbox. To sign commits from the sandbox, use the managed image, or write the sandbox fields yourself: `files` for `/etc/gitconfig`, and `sshAgent` for the key (see [Sandbox fields written at each start](reference.md#sandbox-fields-written-at-each-start)). See [Building your own sandbox image](tutorial-custom-image.md) for the parts of an image of your own.

## Apply the change

Run `la-boiste start`. The package is in the image: a change of `packages` makes the image stale, and `start` rebuilds it. The identity, the signing key and the host keys are not in the image: the CLI writes them at each start, so a change does not rebuild the image. Not known: which command applies a change of these fields to a sandbox that runs. See [How to change an environment](../cli/how-to-change-an-environment.md).

## Sign a commit

1. Connect to the sandbox with `la-boiste ssh` or from the ADE.
2. Run `ssh-add -L`. The output shows only the declared key.
3. Make a commit in a repository. Git signs it with the declared key, with `git commit` and with `git commit -S` (the commit object has a `gpgsig` header; verified 2026-12-23, msb 0.8.5).

The SSH agent socket is in the SSH session. `la-boiste ssh -- <cmd>` runs `sh -c` and has no `SSH_AUTH_SOCK`: use `la-boiste ssh -- zsh -lic '<command line>'`, for example `la-boiste ssh -- zsh -lic 'ssh-add -L'`. A shell that does not come from an SSH session, for example `su - agent`, has no agent socket. Git then cannot sign.

## Push the commit

- Push over HTTPS with a token. This is the recommended way.
- A push over SSH also works, through the SSH agent of la boiste, with the key of `git.sign` (verified 2026-12-23, msb 0.8.5). You must register this key on the forge. Risk: the sandbox can log in everywhere that this key is registered. So register it only where the agent must push. The test used a deploy key with write access on GitHub, a rule `github.com:22` (with `(scm.github & {#ssh: true}).#use`, which also gives the host key of GitHub) (it turns strict mode off, see [Strict mode](network-reference.md#strict-mode)), `git clone`, a commit and `git push` over SSH. A key on a user account uses the same mechanism (not known). Not known: other forges, and a push through a rule by IP.
- A push over HTTPS needs the domain of the forge in the egress allow list and a token. See [How to work on one of your projects](how-to-work-on-a-project.md).
- A token in `secrets` does not work for a push over SSH. A placeholder works in HTTP headers only. See [Secrets reference](secrets.md#constraints).

The SSH agent filter accepts only list and signing requests. It refuses all requests that add, remove or lock keys. It does not check what it signs. Then the declared key also authenticates on every server where it is registered (verified 2026-12-23, msb 0.8.5).

The filter connects to the agent at `$SSH_AUTH_SOCK` that the Daemon had at its start. A `start` from a shell with another socket does not change it. Run `la-boiste stop`, then `la-boiste start` from the right shell. If `connect` or `ssh` restarts a dead Daemon, the new Daemon gets the environment of the SSH caller. If that caller has another `SSH_AUTH_SOCK`, the filter uses it (limit). Only the declared key is listed and usable. The Host verifies the signature. No private key is in the MicroVM.

## Check the result

Check the signature on the Host, not in the sandbox:

1. Fetch the commit on the Host.
2. Run `git verify-commit <commit>` with an allowed signers file that holds the declared key. Git shows a good signature. As an alternative, run `ssh-keygen -Y verify -f <allowed_signers> -I <principal> -n git -s <sig> < <payload>`: it shows `Good "git" signature`, and a changed payload fails (verified 2026-12-23, msb 0.8.5).

In the sandbox, `git log --format=%G?` shows `N`. This is normal: the sandbox has no allowed signers file.

## Limits

- Each signature uses the key on the Host. A compromised sandbox can ask for signatures of any data while the environment runs. It cannot copy the key. Use a key that you made for la boiste (see [Push the commit](#push-the-commit)). Never use a key that you use for other access, for example your personal key: the filter signs any data, so the key authenticates on every server where it is registered.
- Seen once, not reproduced: after `stop` then `start`, `/run/lb/ssh-agent.sock` was owned by root with mode 0600, and `ssh-add -L` answered "Error connecting to agent: Permission denied". A second `stop` and `start` gave `agent:agent`. The cause is not known.

## Related

- [About the security model](../security-model.md)
- [Secrets reference](secrets.md)
- [Daemon reference](../daemon/reference.md)
