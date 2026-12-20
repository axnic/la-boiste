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

In the configuration of the environment, declare these items:

1. The public key in the allowed keys of the SSH agent. The filter shows only the declared keys to the sandbox.
2. The git identity: the name and the email of the commits.
3. Commit signing, with the declared key as the signing key.
4. The package `openssh-keygen` in the image. Git calls `ssh-keygen` to sign. Without it, the commit fails with "cannot run ssh-keygen".

If the image is a custom image, put `ssh-keygen` in your image. See [Building your own sandbox image](tutorial-custom-image.md).

## Apply the change

- If you added the package, run `la-boiste rebuild`.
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
