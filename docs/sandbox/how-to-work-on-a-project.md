# How to work on one of your projects

> **In short.** Put the project on GitHub, make a token for this repository only, save it in a file of the Host, and declare it in `secrets` with `sendTo: {"github.com": true}`. Set the credential helper of git in `env`. In the sandbox, clone over HTTPS, let the agent push a branch, and review it on the Host. You can also [use an SSH key](#use-an-ssh-key). Other forges on the Internet work the same way. A forge on your local network cannot use `secrets` (see [Use another forge](#use-another-forge) and [the Gitea variant](../../examples/python-client/README.md#variant-a-forge-on-your-local-network)). For a project only on your Mac, Git with no forge is simpler.
>
> Sections: [put the project on the forge](#put-a-project-of-the-host-on-the-forge) · [make a token](#make-a-token-for-one-repository) · [public repository](#clone-a-public-repository) · [give the token](#give-a-token-for-a-private-repository-and-a-push) · [use an SSH key](#use-an-ssh-key) · [work](#work-and-see-the-result) · [get the work out](#get-the-work-out) · [another forge](#use-another-forge) · [keep in mind](#what-to-keep-in-mind)

This guide shows how to bring a project of a Git forge into the sandbox, and how to get the work of the agent out. The examples use GitHub over HTTPS, the most common case. The steps work with any forge that accepts a token over HTTPS, for example GitLab, Codeberg or a forge of your own: [Use another forge](#use-another-forge) says what changes.

> [!NOTE]
> A project that is only on your Mac, or code that you do not trust, does not need a forge. Git with no forge is the simplest path, and the most closed one: the sandbox needs no forge in its allow list and no token. [Your first sandbox with Claude Code](../getting-started.md#step-7-make-the-project-a-git-repository) does it step by step, and [Files and code in and out with no forge](../cli/commands.md#files-and-code-in-and-out-with-no-forge) gives the commands.

The verification status of the clone and the push over HTTPS, and of the token in `secrets`, is in [Verification status](../verification.md#network).

## Why the sandbox does not see your folders

La boiste does not mount a folder of the Host in the sandbox. Only a volume (a folder or a disk that msb keeps on the Host) or one Host file can be mounted. The rule and its reason are in [Volumes and Host files](../security-model.md#volumes-and-host-files).

So the project goes in and out through the forge:

1. The agent clones the project in a volume of the sandbox.
2. The agent commits and pushes a branch to the forge.
3. You review the branch, and fetch it on the Host.

## Before you start

- You have a sandbox from the [quickstart example](../../examples/quickstart/Boistefile.cue). It has the volume `work` on `/home/agent/work`, and the GitHub hosts `github.com:443` and `api.github.com:443`.
- The project is in a repository on the forge. For a project that is only on your Host, see [Put a project of the Host on the forge](#put-a-project-of-the-host-on-the-forge).
- For a private repository or a push: a GitHub fine-grained personal access token. See [Make a token for one repository](#make-a-token-for-one-repository).

## Put a project of the Host on the forge

1. On GitHub, create a new repository. Select **Private**.
2. Push the folder of the project to this repository. With GitHub Desktop: **File > Add Local Repository**, and select the folder. If Desktop says that the folder is not a repository, click **create a repository**, and select a **Git ignore** template for your language, for example **Node**. Then click **Publish repository**. With `git` on the Host, follow the commands that GitHub shows on the page of the new repository.

Before the first push, make sure that the repository does not hold `node_modules`, a `.env` file or another file with a password or a token. The `.gitignore` file lists the files that Git ignores.

## Make a token for one repository

The token needs two rights only: clone and push, on the repository of the project. Give it 30 days. The commands below write the token in its file and do not show it. First, make the folder and an empty file that only you can read. Replace `github` with your forge (`gitlab`, `codeberg`, `bitbucket`, `azuredevops`):

```sh
mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste
install -m 600 /dev/null ~/.config/la-boiste/github-token
```

In the commands, replace the words in capital letters. After the steps on a page, save the token as in [the next guide](#give-a-token-for-a-private-repository-and-a-push).

**GitHub.** Open <https://github.com/settings/personal-access-tokens/new?name=la-boiste&description=Clone+and+push+from+a+sandbox&contents=write&expires_in=30>. The page has the rights already (Contents: read and write). In Repository access, take Only select repositories, and select yours. For a repository of an organization, change Resource owner first. The gh CLI cannot make a limited token. Do not use gh auth token: it gives all the rights of your session.

**GitLab.** This makes a project access token:

```sh
glab token create la-boiste --repo GROUP/PROJECT --access-level developer --scope write_repository --duration 30d > ~/.config/la-boiste/gitlab-token
```

It needs the glab CLI, the role Maintainer or Owner in the project and, on gitlab.com, a Premium or Ultimate subscription. Without them, open <https://gitlab.com/-/user_settings/personal_access_tokens>: Generate token > Fine-grained token. In Group and project access, select your project only. Permissions of the resource Code: Download and Push.

**Azure DevOps.** `DATE` is the end of the token, for example `2027-01-31T00:00:00Z`:

```sh
az rest --method post --resource 499b84ac-1321-427f-aa17-267ca6975798 --url "https://vssps.dev.azure.com/ORGANIZATION/_apis/tokens/pats?api-version=7.1-preview.1" --body '{"displayName": "la-boiste", "scope": "vso.code_write", "validTo": "DATE", "allOrgs": false}' --query patToken.token --output tsv > ~/.config/la-boiste/azuredevops-token
```

It needs the az CLI after az login. The token can use all the repositories of the organization that you can use: Azure DevOps has no smaller one. Without the CLI, open <https://dev.azure.com>: User settings > Personal access tokens > New token. Select your organization only. Scope Code: Read & write.

**Codeberg.** Open <https://codeberg.org/user/settings/applications>. In the access of the token, take Specific repositories, and select yours. Permission repository: read and write.

**Bitbucket.** Open <https://bitbucket.org>. In the repository: Settings > Security > Access tokens > Create access token. Scope Repositories: Write. The token is for this repository only. The user name of the credential helper is `x-token-auth`, not `git`.

**SourceHut.** A token is no use: HTTPS is read-only, and a push needs SSH: [Use an SSH key](#use-an-ssh-key).

The names, the rights and the options come from the documentation of each forge on 2026-12-27. No command and no page was run with an account ([Verification status](../verification.md)).

## Clone a public repository

The quickstart opens `github.com:443` with `scm.github.#use`, so a public repository clones with no change. In the sandbox:

```text
git clone https://github.com/<owner>/<project> ~/work/<project>
```

Put the clone under `~/work`. Only the declared volumes stay after a rebuild.

## Give a token for a private repository and a push

Use a fine-grained token limited to the repository. The test run of these steps used a token with broad scopes. A run with a fine-grained token is not known yet. See [Verification status](../verification.md#network).

The placeholder can be missing in a session of `la-boiste ssh`: not known. At step 4, `echo $GH_TOKEN` must print `LB_PH_GH_TOKEN`. If it prints nothing, see [Environment variables](reference.md#environment-variables).

1. Save the token in a file of the Host that only you can read. On a Mac, copy the token, then run:

   ```text
   mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste
   pbpaste > ~/.config/la-boiste/github-token && chmod 600 ~/.config/la-boiste/github-token
   ```

   `pbpaste` writes the clipboard as plain text. Do not use TextEdit for this file: it can save rich text. A new line at the end of the file is ignored.

2. In `Boistefile.cue`, add the secret, the credential helper of git and the identity of the commits to `sandbox`. This example also allows npm, for a project that runs `npm install`:

   ```cue
   sandbox: mise.#Sandbox &
       (agentic.claude & {#state: volumes.claude}).#use &
       scm.github.#use &
   {
       // The name and email of the commits. The CLI writes them at each start.
       #mise: git: {name: "Your Name", email: "you@example.com"}

       mounts: "/home/agent/work": volumes.work

       // Claude and GitHub are open already. Add npm.
       allowOutbound: "registry.npmjs.org:443": true

       // The sandbox gets a placeholder. msb puts the real token in the HTTP
       // headers to github.com only.
       secrets: GH_TOKEN: {
           from: file: "~/.config/la-boiste/github-token"
           sendTo: {"github.com": true}
       }

       // The credential helper of git: it signs in to github.com with the token.
       env: {
           GIT_CONFIG_COUNT:   "1"
           GIT_CONFIG_KEY_0:   "credential.https://github.com.helper"
           GIT_CONFIG_VALUE_0: "!f() { echo username=git; echo \"password=$GH_TOKEN\"; }; f"
       }
   }
   ```

   A harness that installs from npm, such as Claude Code, brings Node.js 24 and `npm` (see [Node.js of a harness](reference.md#image)).

   A `sendTo` host must also be open in the allow list. `scm.github.#use` opens `github.com:443` and `api.github.com:443`. `git` sends the token to `github.com` only. `api.github.com` is for `gh`, the GitHub CLI: add it to `sendTo` only if the agent uses `gh`. `scm.github.#use` opens no SSH rule: `#ssh: true` adds `github.com:22`, which turns strict mode off. A host that you set to `false` or `null` in `allowOutbound` is not open, and `check` refuses the `sendTo`.

   The file can also be next to the Boistefile, for example `from: file: "./gh-token"`. A `./` path starts at the folder of the Boistefile, not at the current folder: see [Value sources](../cli/host-integration.md#value-sources). Do not commit this file. The [Secrets reference](secrets.md) gives the rules of a placeholder. For the email, GitHub gives a `noreply` address in **Settings > Emails**.

3. Check the file, read the plan, and apply the change:

   ```text
   la-boiste check
   la-boiste plan
   la-boiste start
   ```

   `check` fails if the file of the token does not exist. `plan` shows the secret by name and source, never its value. `start` creates a new main MicroVM for a new secret. The volumes stay. With a secret, macOS can ask for your keychain password at `start` (when it asks is not known): click **Always Allow**. See [Keychain item of msb](secrets.md#keychain-item-of-msb). See [How to change a sandbox](../cli/how-to-change-a-sandbox.md).

4. In the sandbox, check the placeholder: `echo $GH_TOKEN` must print `LB_PH_GH_TOKEN`, not the token. If the variable is empty, the helper sends an empty password.

   You type no `git config` command: the `env` of step 2 sets the helper. It gives the placeholder as the password, and msb puts the real token in its place. GitHub does not check the user name `git` (from its documentation, 2026-12-27).

5. Clone the project:

   ```text
   git clone https://github.com/<owner>/<project> ~/work/<project>
   ```

## Use an SSH key

Use a key in place of the token for a private repository and a push. Make one key for each sandbox: GitHub refuses a deploy key in two repositories. The private key stays in the SSH agent of the Host.

1. In `Boistefile.cue`, use these lines for GitHub and a sandbox with the name `my-site`. In place of `scm.github`, take the product of your forge:

   ```cue
   sandbox: mise.#Sandbox &
       (scm.github & {#ssh: true}).#use &
   {
       sshAgent: key: from: file: "~/.ssh/la-boiste-my-site.pub"
   }
   ```

   With Azure DevOps, add `knownHosts: "ssh.dev.azure.com": "auto"`. `#ssh: true` opens port 22 of the forge. There, the network filter checks the address of the server and not its name: see [Strict mode](network-reference.md#strict-mode). These lines do not sign commits: see [How to sign commits from the sandbox](how-to-sign-commits.md).

2. On the Host, make the key, with a passphrase, and give it to the SSH agent. Azure DevOps documents RSA only: there, use `-t rsa -b 4096` in place of `-t ed25519`.

   ```sh
   ssh-keygen -t ed25519 -C la-boiste-my-site -f ~/.ssh/la-boiste-my-site
   ssh-add ~/.ssh/la-boiste-my-site
   cat ~/.ssh/la-boiste-my-site.pub
   ```

   On macOS, use `/usr/bin/ssh-add --apple-use-keychain` in place of `ssh-add`. The agent must hold the key at each `start`: after a restart of the Host, run `ssh-add` again.

3. Register the line that `cat` shows:

   - **GitHub**: in the repository: Settings > Deploy keys > Add deploy key, with Allow write access. The key opens this repository only.
   - **GitLab**: in the project: Settings > Repository > Deploy keys > Add new key, with Grant write permissions to this key. The key opens this project only.
   - **Codeberg**: in the repository: Settings > Deploy keys, with write access. The key opens this repository only.
   - **Bitbucket**: in your account: Personal settings > SSH keys. An access key of one repository is read-only on Bitbucket, so this key opens all your account.
   - **SourceHut**: in your account: meta.sr.ht/keys. SourceHut has no key for one repository: this key opens all your account.
   - **Azure DevOps**: in your account: User settings > SSH public keys > New key. Azure DevOps has no key for one repository: this key opens all that you can open.

4. Run `la-boiste check`, `la-boiste plan` and `la-boiste start`. In the sandbox, clone with the SSH address from the page of the repository.

The pages come from the documentation of the forges. The status is in [Verification status](../verification.md).

## Protect the main branch

A token limits the repository, not the branch (see [Known limits](../security-model.md#known-limits)). To keep the agent away from `main`, set a rule on the forge. For GitHub, see [About rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets).

1. In the settings of the repository, add a ruleset for the branch `main` that requires a pull request. The agent then pushes to a branch such as `agent/<task>`.
2. Check the bypass list of the ruleset. A person or a role on the list can push to `main` and ignore the rule. The GitHub page says that rulesets control how people use branches. It does not say how a rule treats a fine-grained token. Not known: that the rule refuses a push with the token of the sandbox when the owner of the token can bypass the rule.
3. This ruleset protects `main` only: the token can still push to each other branch. To limit the token to `agent/*`, add a second ruleset for all the branches except `agent/**`. Not known: check this in the GitHub documentation first.
4. Test it. In the sandbox, run `git push origin HEAD:main` with a harmless commit. The push must fail. If it works, the rule does not protect `main` from this token.

## Work and see the result

In the sandbox, run `cd ~/work/<project>`, `npm install` if the project uses npm, then `claude`. Ask the agent to work on a branch, not on the main branch.

To open a server of the sandbox, for example `npm run dev`, in the browser of the Host, forward its port: [Step 9 of the tutorial](../getting-started.md#step-9-see-the-website-in-the-browser-of-the-mac) shows how.

## Get the work out

1. In the sandbox, commit and push the branch:

   ```text
   cd ~/work/<project>
   git push origin <branch>
   ```

2. On the Host, review the branch on the forge, or fetch it into your own clone (GitHub Desktop: **Fetch origin**, then select the branch). Read the changes before you run them on the Host.

To sign the commits with a key of the Host, see [How to sign commits from the sandbox](how-to-sign-commits.md). To copy one file without a forge, run `la-boiste ssh -- cat <path in the sandbox> > <file on the Host>`.

## Use another forge

The same steps work with another forge over HTTPS. Change these items:

| Item | GitHub | Another forge |
|---|---|---|
| Hosts in `allowOutbound` | `{"github.com:443": true, "api.github.com:443": true}` | The hosts of the forge, for example `scm.gitlab.#use` or `scm.codeberg.#use` (see [Forges](../boiste-library.md#forges)), or the domain of your forge, for example `"git.example.org:443"` |
| `sendTo` of the secret | `{"github.com": true}` | The domain of the forge, for example `{"gitlab.com": true}` |
| `GIT_CONFIG_KEY_0` in `env` | `credential.https://github.com.helper` | `credential.https://<domain>.helper` |
| User name and variable in `GIT_CONFIG_VALUE_0` | `git`, `$GH_TOKEN` | The variable of your secret. `x-token-auth` for Bitbucket. `git` for GitLab and Azure DevOps, which do not check the name (from their documentation, 2026-12-27). Codeberg: not known |
| Token | Fine-grained personal access token | A token of the forge with read and write access to the repository only |

Not known: a clone and a push with a forge other than GitHub. A `sendTo` host that is a local endpoint (HTTP or HTTPS), for example a forge on your local network, is not possible: see [Known limits](../security-model.md#known-limits).

## What to keep in mind

- The token works for each process in the sandbox, at `github.com`. Limit it to the repository.
- GitHub accepts data for any account. An agent that follows hostile instructions can push your code to an account of an attacker. See [Hosts of the helpers that any third party can use](../security-model.md#hosts-of-the-helpers-that-any-third-party-can-use).
- Do not open the folder of a volume on the Host with Finder, `git`, an editor such as VS Code, or another tool. The folder of the volume `work` is `~/.microsandbox/volumes/<name>_work/`, where `<name>` is the name of the sandbox. The agent can write files there, for example `.git/hooks` or `.vscode/tasks.json`, that run code on the Host when a tool opens them, or when you open them with a double-click. Get the work out through the forge. See [Volumes and Host files](../security-model.md#volumes-and-host-files).
- La boiste cannot limit a push to some branches: see [Known limits](../security-model.md#known-limits). Ask the agent to work on a branch, and add a rule on the forge.
- A placeholder does not work over SSH. For SSH, [use an SSH key](#use-an-ssh-key).

## Related

- [Secrets reference](secrets.md)
- [How to allow a domain](how-to-allow-a-domain.md)
- [How to connect an ADE to a sandbox](how-to-connect-an-ade.md)
