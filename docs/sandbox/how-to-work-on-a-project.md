# How to work on one of your projects

This guide shows how to bring a project of a Git forge into the sandbox, and how to get the work of the agent out. The examples use GitHub over HTTPS and the [quickstart example](../../examples/quickstart/Boistefile.cue).

> [!NOTE]
> The verification status of the clone and the push over HTTPS and over SSH, and of the token in `secrets`, is in [Verification status](../verification.md#network).

## Why the sandbox does not see your folders

La boiste does not mount a folder of the Host in the sandbox. Only a volume (a folder or a disk that msb keeps on the Host) or one Host file can be mounted. The rule and its reason are in [Volumes and Host files](../security-model.md#volumes-and-host-files).

So the project goes in and out through the forge:

1. The agent clones the project in a volume of the sandbox.
2. The agent commits and pushes a branch to the forge.
3. You review the branch, and fetch it on the Host.

## Before you start

- You have an environment from the [quickstart](../getting-started.md). It has the volume `work` on `/home/agent/work`, and the GitHub rules of `boiste.github.outbounds`.
- The project is in a repository on the forge. For a project that is only on your Host, see [Put a project of the Host on the forge](#put-a-project-of-the-host-on-the-forge).
- For a private repository or a push: a GitHub fine-grained personal access token. See [Make a token for one repository](#make-a-token-for-one-repository).

## Put a project of the Host on the forge

The sandbox cannot read a folder of the Host. So a project that is only on your Host must go to the forge first.

1. On GitHub, create a new repository. Select **Private**.
2. Push the folder of the project to this repository. GitHub Desktop can do this: **File > Add Local Repository**, then **Publish repository**. With `git` on the Host, follow the commands that GitHub shows on the page of the new repository.

## Make a token for one repository

A fine-grained personal access token gives access to the repositories that you select, with the permissions that you select.

1. On GitHub, click your profile picture, then **Settings > Developer settings > Personal access tokens > Fine-grained tokens > Generate new token**.
2. Give a name and an expiration date. In **Repository access**, select **Only select repositories**, then select the repository of the project.
3. In **Permissions**, set **Contents** to read and write access. Give no other permission.
4. Click **Generate token**, and copy the token. GitHub shows it only one time.

These labels come from the documentation of GitHub on 2026-12-23. GitHub can change them.

## Clone a public repository

The quickstart allows `github.com:443`, so a public repository clones with no change. In the sandbox:

```text
git clone https://github.com/<owner>/<project> ~/work/<project>
```

Put the clone under `~/work`. Only the declared volumes stay after a rebuild.

## Give a token for a private repository and a push

Use a fine-grained token limited to the repository. The test run of these steps used a token with broad scopes. A run with a fine-grained token is not verified yet. See [Verification status](../verification.md#network).

1. Save the token in a file of the Host that only you can read, for example `~/.config/la-boiste/github-token`:

   ```text
   mkdir -p ~/.config/la-boiste
   chmod 700 ~/.config/la-boiste
   ```

   Write the token in the file `github-token` with your editor, then run `chmod 600 ~/.config/la-boiste/github-token`.

2. In `Boistefile.cue`, add the secret to `sandbox`:

   ```cue
   sandbox: {
       (boiste.claude.#use & {#state: volumes.claude}).out
       mounts: "/home/agent/work": volumes.work
       allowOutbound: list.Concat([boiste.claude.outbounds, boiste.github.outbounds])
       image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])

       // The sandbox gets a placeholder. msb puts the real token in the HTTP
       // headers to github.com only.
       secrets: GH_TOKEN: {
           from: file: "~/.config/la-boiste/github-token"
           sendTo: ["github.com"]
       }
   }
   ```

   A `sendTo` host must also be in the allow list. `boiste.github.outbounds` holds `github.com:443`. The [Secrets reference](secrets.md) gives the rules of a placeholder.

3. Check the file, read the plan, and apply the change:

   ```text
   la-boiste check
   la-boiste plan
   la-boiste start
   ```

   `plan` shows the secret by name and source, never its value. `start` creates a new sandbox for a new secret. The volumes stay. See [How to change an environment](../cli/how-to-change-an-environment.md).

4. In the sandbox, tell `git` to send the token for `github.com`. Replace `me` with your GitHub user name. The helper gives the placeholder of `GH_TOKEN` as the password, and msb puts the real token in its place:

   ```text
   git config --global credential.https://github.com.helper '!f() { echo username=me; echo "password=$GH_TOKEN"; }; f'
   ```

   The file `~/.gitconfig` is not in a volume, so run this command again after a rebuild.

5. Clone the project:

   ```text
   git clone https://github.com/<owner>/<project> ~/work/<project>
   ```

## Get the work out

1. Ask the agent to work on a branch, not on the main branch.
2. In the sandbox, commit and push the branch:

   ```text
   cd ~/work/<project>
   git push origin <branch>
   ```

3. On the Host, review the branch on the forge or fetch it into your own clone. Read the changes before you run them on the Host.

To sign the commits with a key of the Host, see [How to sign commits from the sandbox](how-to-sign-commits.md). To copy one file without a forge, run `la-boiste ssh -- cat <path in the sandbox> > <file on the Host>`.

## What to keep in mind

- The token works for each process in the sandbox, at `github.com`. Limit it to the repository.
- GitHub accepts data for any account. An agent that follows hostile instructions can push your code to an account of an attacker. See [Hosts of the helpers that any third party can use](../security-model.md#hosts-of-the-helpers-that-any-third-party-can-use).
- Do not open the folder of a volume on the Host with Finder, `git`, an editor such as VS Code, or another tool. The folder of the volume `work` is `~/.microsandbox/volumes/<name>_work/`, where `<name>` is the name of the environment. The agent can write files there, for example `.git/hooks` or `.vscode/tasks.json`, that run code on the Host when a tool opens them, or when you open them with a double-click. Get the work out through the forge. See [Volumes and Host files](../security-model.md#volumes-and-host-files).
- Git over SSH is not verified. The egress filter works on HTTP and TLS. A placeholder does not work over SSH. Use HTTPS.

## Related

- [Secrets reference](secrets.md)
- [How to allow a domain](how-to-allow-a-domain.md)
- [How to connect an ADE to a sandbox](how-to-connect-an-ade.md)
