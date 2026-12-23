# How to sign commits from the sandbox

This guide shows you how to sign git commits in the sandbox with an SSH key of the Host. The private key stays on the Host. The sandbox can only ask for a signature, and only with the key that you declare.

The mechanism is in [About the components and how they communicate](../architecture.md). The term "SSH agent filter" is in the [Glossary](../glossary.md).

## What you need

- An SSH agent runs on the Host and holds the signing key.
- The signing key is a key for signatures only. Make a new key for it. Do not register it as an access key (an authentication key) on a forge or a server. The SSH agent filter signs any data with this key, so the sandbox can also use it to log in where it is registered.
- You know the public key of the signing key.
- Git signs with SSH keys only. GPG and X.509 signing are not supported.
- The sandbox uses the managed image (`image: from: mise`). The Git identity and the signing key are system configuration of this image.

## Declare the key

In `Boistefile.cue`, declare these items in `sandbox.image.from.mise`:

```cue
sandbox: image: from: mise: {
	packages: ["openssh-keygen"]

	// The CLI reads the key once and records it in Boistefile.lock.
	knownHosts: "github.com": "auto"

	// The CLI reads the public key when it builds the image. The private key stays on the Host.
	// Or write the key: sign: "ssh-ed25519 AAAA..."
	git: {name: "Me", email: "me@example.org", sign: from: file: "~/.ssh/id_ed25519.pub"}
}
```

1. `git.name` and `git.email` give the identity of the commits.
2. `git.sign` is the public key that signs the commits. The SSH agent filter shows only this key to the sandbox. Read it from the Host with `from`, as in `env`: `file`, `env` or `command`. The CLI reads a `from` source when it builds the image, and writes the key in the image. The key is public, so it can be in the image. As an alternative, write the key in the file. Without `git.sign`, the commits are not signed.
3. The package `openssh-keygen` goes in the image. Git calls `ssh-keygen` to sign. Without it, the commit fails with "cannot run ssh-keygen".
4. `knownHosts` gives the SSH host key of the forge to the image. With `"auto"`, the CLI resolves the key once and records it and its fingerprint in `Boistefile.lock`. Commit this file. For GitHub, GitLab.com, Bitbucket Cloud, SourceHut and Codeberg, the CLI reads the key from a source of the forge over HTTPS. For another forge, it reads the key from the SSH server: check the fingerprint that `start` or `lock` shows. The helpers `boiste.<forge>.knownHosts` and `boiste.<forge>.outbounds` give the values for the main forges, for example `boiste.github.knownHosts` (see the [reference of the boiste library](../boiste-library.md#forges)).

The [daily-driver example](../../examples/daily-driver/Boistefile.cue) holds a full file.

### If the sandbox uses a Dockerfile or an existing image

A sandbox from a Dockerfile or from an existing image has no `git` setting. The configuration declares no signing key, so the SSH agent filter shows no key to the sandbox. To sign commits from the sandbox, use the managed image. See [Building your own sandbox image](tutorial-custom-image.md) for the parts of an image of your own.

## Apply the change

Run `la-boiste start`. The identity, the signing key, the package and the host keys are in the image block. The CLI writes them in the image when it builds it. A change in the file makes the image stale, and `start` rebuilds it. A new value of a `from` source, for example a new key in the file of the Host, also needs `la-boiste rebuild`. See [How to change an environment](../cli/how-to-change-an-environment.md).

## Sign a commit

1. Connect to the sandbox with `la-boiste ssh` or from the ADE.
2. Run `ssh-add -L`. The output shows only the declared key.
3. Make a commit in a repository. Git signs it with the declared key.

The SSH agent socket is in the SSH session. `la-boiste ssh -- <cmd>` runs `sh -c` and has no `SSH_AUTH_SOCK`: use `la-boiste ssh -- zsh -lic '<command line>'`, for example `la-boiste ssh -- zsh -lic 'ssh-add -L'`. A shell that does not come from an SSH session, for example `su - agent`, has no agent socket. Git then cannot sign.

## Push the commit

- Push over HTTPS. A push over SSH is not tested: the sandbox has no key for it, and the SSH agent filter signs commits only (see [Known limits](../security-model.md#known-limits)).
- A push over HTTPS needs the domain of the forge in the egress allow list and a token. See [How to work on one of your projects](how-to-work-on-a-project.md).
- A token in `secrets` does not work for a push over SSH. A placeholder works in HTTP headers only. See [Secrets reference](secrets.md#constraints).

The SSH agent filter accepts only list and signing requests. It refuses all requests that add, remove or lock keys. It does not check what it signs.

The filter connects to the agent at `$SSH_AUTH_SOCK` of the environment of the Daemon. If `connect` or `ssh` restarts a dead Daemon, the new Daemon gets the environment of the SSH caller. If that caller has another `SSH_AUTH_SOCK`, the filter uses it (limit). Only the declared key is listed and usable. The Host verifies the signature. No private key is in the MicroVM.

## Check the result

Check the signature on the Host, not in the sandbox:

1. Fetch the commit on the Host.
2. Run `git verify-commit <commit>` with an allowed signers file that holds the declared key. Git shows a good signature.

In the sandbox, `git log --format=%G?` shows `N`. This is normal: the sandbox has no allowed signers file.

## Limits

- Each signature uses the key on the Host. A compromised sandbox can ask for signatures of any data while the environment runs. It cannot copy the key. Use a key that signs only.
- A push over SSH is not tested. See [Push the commit](#push-the-commit).

## Related

- [About the security model](../security-model.md)
- [Secrets reference](secrets.md)
- [Daemon reference](../daemon/reference.md)
