# Git over SSH

Clone and push over SSH to GitHub and to a self-hosted forge, with a key that stays on the Host.

## What it shows

- `scm.github` with `#ssh: true`: the rule `github.com:22` and the host key.
- A forge with no product: `boiste.#OnPorts` opens ports 22 and 443, and `knownHosts` (`"auto"`) records its host key in `Boistefile.lock`.
- `git.sign` declares the public key. The SSH agent of the Host signs and authenticates with this key only.
- `"api.github.com:443": false` closes a host that a product opened.

## Strict mode

A domain rule on port 22 turns strict mode off, for the whole sandbox. Then a domain rule applies to the addresses of the domain, and a name that shares an address with it passes too. `check` and `plan` show a warning. To keep strict mode on, use an IP or a CIDR rule for the forge, and keep `strict` unset. See [Strict mode](../../docs/sandbox/network-reference.md#strict-mode).

## Prepare

1. Replace `git.corp.example.com`, your name and your email.
2. Add your key to the SSH agent of the Host: `ssh-add ~/.ssh/id_ed25519`. Register the public key in the forge.

## Run

```sh
la-boiste check
la-boiste lock       # records the host key of the forge
la-boiste plan
la-boiste start
la-boiste ssh
```

In the sandbox: `ssh -T git@github.com`, then `git clone git@git.corp.example.com:me/project.git ~/work/project`.

## Status

Verified (2026-12-23): the push over SSH to GitHub and the authentication with the declared key. Not known: a self-hosted forge. This example was checked with `check` and `plan` only: no MicroVM run. See [How to sign commits](../../docs/sandbox/how-to-sign-commits.md#push-the-commit) and [Verification](../../docs/verification.md).
