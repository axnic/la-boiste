# Sign commits and push over SSH

Sign commits with a key that stays on the Host.

## Make a key

Make a new key for the sandbox, and give it to the SSH agent of the Host:

```sh
ssh-keygen -t ed25519 -C la-boiste-first-sandbox -f ~/.ssh/la-boiste-first-sandbox
ssh-add ~/.ssh/la-boiste-first-sandbox
```

On macOS, use `/usr/bin/ssh-add --apple-use-keychain` in place of `ssh-add`. Azure DevOps takes RSA only:
use `-t rsa -b 4096`.

## Declare it

Add at the end of `Boistefile.cue`, with the name and email that `init` wrote in `#mise: git`:

```cue
sandbox: #mise: {
	// git calls ssh-keygen to sign.
	packages: "openssh-keygen": true
	git: {
		name:  "Your Name"
		email: "you@example.com"
		sign: from: file: "~/.ssh/la-boiste-first-sandbox.pub"
	}
}
```

To push over SSH, add this too:

```cue
sandbox: (scm.github & {#ssh: true}).#use
```

> [!WARNING]
> The sandbox can ask the Host to sign any data with this key, so the key opens every server where you register it.
> Never declare your personal key. See [keys](../security/secrets.md#keys).

`#ssh: true` opens port 22, which turns off [strict mode](../security/network.md#strict-mode). The CLI writes
the key and the host key of GitHub [at each start](../configuration/at-each-start.md#start-files).

## Commit and push

Register the key where you push: see [the page of each forge](private-repository.md#ssh-keys-instead-of-a-token).

```sh
la-boiste start
la-boiste ssh
```

In the sandbox, in your repository:

```sh
ssh-add -L
git commit --allow-empty -m "signed commit"
git remote set-url origin git@github.com:<owner>/<project>.git
git push
```

`ssh-add -L` shows your new key only, and the push succeeds. `git log --format=%G?` shows `N` in the sandbox: this is
normal.

The agent reads the socket `SSH_AUTH_SOCK` of the shell that ran the first `start`. If `ssh-add -L` is empty, run
`la-boiste stop`, then `la-boiste start` from the shell where `ssh-add -l` lists the key.
