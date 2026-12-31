# At each start

These fields of `sandbox` apply at each start of the sandbox. A change needs no rebuild: `la-boiste start`
restarts the sandbox and applies it.

## Start files

```cue
sandbox: {
	knownHosts: "git.example.com": "auto"
	sshAgent: key: from: file: "~/.ssh/agent_ed25519.pub"
	files: "/home/agent/.config/app/config.toml": {
		content: "region = \"{{region}}\"\n"
		values: region: from: env: "AWS_REGION"
		mode: "0600"
	}
	provision: {
		"10-motd": run:  "echo ready > /etc/motd"
		"20-warm": {run: "app warm-cache", optional: true}
	}
}
```

### `knownHosts`

The SSH host keys that the sandbox trusts, by domain. Write the key as `"type key"`, or `"auto"`: the CLI reads it on
the Host and records it in `Boistefile.lock`. Check the fingerprint that it prints.
[`la-boiste lock`](../cli/README.md#data) does this without a start.

For GitHub, GitLab, Bitbucket, Codeberg and SourceHut, `"auto"` reads the key from the site of the forge. For another
server, it trusts the first key that the server gives.

### `sshAgent`

The sandbox gets an SSH agent that signs with this one public key. The private key stays on the Host: load it with
`ssh-add` in the terminal that runs `start`.

The agent can use this key on [every server that knows it](../security/secrets.md#keys): give it a key of its
own. For signed commits, follow [Sign commits](../tutorials/sign-commits.md).

### `files`

| Field | Value |
|---|---|
| `content` | The text. `{{name}}` is replaced by the value `name` of `values`. |
| `values` | A string, or `from` with a [source](values-and-secrets.md#sources). |
| `mode` | Four octal digits. Default: `"0644"`. |

The file belongs to `root`, or to [the user](image.md#user) under their home. A value cannot hold a control character, `"` or `\`.
A file that you remove from the Boistefile stays in the sandbox until a rebuild.

> [!WARNING]
> The agent can read these files, and `plan` shows the lines of `content`. Do not put a secret there:
> use [`secrets`](values-and-secrets.md#secrets).

### `provision`

Each `run` is a shell command that runs at each start, so it must be safe to repeat. It runs as the default user of the
image, which is `root` for the managed image. The commands run in the
order of the names, after `files`, 2 minutes each at most. A failure stops the start, unless `optional: true`.

## Reminders

`reminders` tells you what to do by hand in a sandbox, for example a sign-in. La boiste runs none of it.

```cue
sandbox: reminders: signin: {
	title: "Sign in to the registry of the project"
	on: check: "npm whoami"
	message: "la-boiste ssh -- npm login"
}
```

| Field | Value |
|---|---|
| `title` | One line, 60 characters at most. |
| `on` | `check: "<command>"` or `firstStart: true`. |
| `message` | What to do. Shown as written. |

`start` and `rebuild` show the reminders at their end. With `check`, the reminder shows while the command fails in the
sandbox (30 seconds at most). With `firstStart`, it shows one time.
