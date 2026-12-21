---
titre: How to sign commits from the sandbox
statut: draft
date: 2026-12-20
auteur: Alexandre
---

# How to sign commits from the sandbox

This guide shows you how to sign git commits in the sandbox with an SSH key of the Host. The private key stays on the Host. The sandbox can only ask for a signature, and only with the keys that you declare.

The mechanism is in [About the components and how they communicate](../architecture.md). The term "SSH agent filter" is in the [Glossary](../glossary.md).

## What you need

- An SSH agent runs on the Host and holds the signing key.
- You know the public key of the signing key.
- Git signs with SSH keys only. GPG and X.509 signing are not supported.

## Declare the key

In `la-boiste.cue`, declare these items in `sandbox`:

```cue
sandbox: {
	image: from: mise: {
		packages: ["openssh-keygen"]

		// The CLI reads the key once and records it in la-boiste.lock.
		knownHosts: "github.com": "auto"
	}

	// Replace with your public key. The private key stays on the Host.
	ssh: keys: personal: "ssh-ed25519 AAAA..."
	git: {name: "Me", email: "me@example.org", sign: "personal"}
}
```

1. `ssh.keys` holds the public keys that the SSH agent filter shows to the sandbox. Each key has a name.
2. `git.name` and `git.email` give the identity of the commits.
3. `git.sign` names the key in `ssh.keys` that signs the commits. Without `git.sign`, the commits are not signed. `check` refuses a name that is not in `ssh.keys`.
4. The package `openssh-keygen` goes in the image. Git calls `ssh-keygen` to sign. Without it, the commit fails with "cannot run ssh-keygen".
5. `knownHosts` gives the SSH host key of the forge to the image. With `"auto"`, the CLI resolves the key once and records it and its fingerprint in `la-boiste.lock`. Commit this file. Check the fingerprint that `start` or `lock` shows.

If the image is a custom image, put `ssh-keygen` in your image. See [Building your own sandbox image](tutorial-custom-image.md). The [daily-driver example](../../examples/daily-driver/la-boiste.cue) holds a full file.

## Apply the change

- If you added the package or a host key, run `la-boiste rebuild`. `status` reports a stale image until then.
- If you changed only the key or the identity, follow [How to change an environment](../cli/how-to-change-an-environment.md).

## Sign a commit

1. Connect to the sandbox with `la-boiste ssh` or from the ADE.
2. Run `ssh-add -L`. The output shows only the declared keys.
3. Make a commit in a repository. Git signs it with the declared key.

The SSH agent socket is in the SSH session. A shell that does not come from an SSH session, for example `su - agent`, has no agent socket. Git then cannot sign.

## Push the commit

A push to a real forge from the sandbox is not tested. The tests pushed to a forge on the Host, through the vsock channel.

- A push over SSH can fail. The egress filter checks HTTP and TLS. TCP that is not HTTP is not tested, and the filter can block SSH to the forge.
- A push over HTTPS needs the domain of the forge in the egress allow list. See [How to allow a domain](how-to-allow-a-domain.md).
- A token in `secrets` does not work for a push over SSH. A placeholder works in HTTP headers only. See [Secrets reference](secrets.md#constraints).

The SSH agent filter accepts only signing requests. It refuses all requests that add, remove or lock keys.

## Check the result

Check the signature on the Host, not in the sandbox:

1. Fetch the commit on the Host.
2. Run `git verify-commit <commit>` with an allowed signers file that holds the declared key. Git shows a good signature.

In the sandbox, `git log --format=%G?` shows `N`. This is normal: the sandbox has no allowed signers file.

## Limits

- Each signature uses the key on the Host. A compromised sandbox can ask for signatures while the environment runs. It cannot copy the key.
- A push to a real forge was not tested. See [Push the commit](#push-the-commit).
- The tests used an in-memory SSH agent on the Host. Secretive and Touch ID were not tested.

## Related

- [About the security model](../security-model.md)
- [Secrets reference](secrets.md)
- [Daemon reference](../daemon/reference.md)
