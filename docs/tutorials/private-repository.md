# Private repository

Clone and push a private repository with a token that the agent never sees.

## Make the token

Open <https://github.com/settings/personal-access-tokens/new?name=la-boiste&description=Clone+and+push+from+a+sandbox&contents=write&expires_in=30>.
The page has the rights already (Contents: read and write). In Repository access, take Only select repositories, and select yours. For a repository of an organization, change Resource owner first. The gh CLI cannot make a limited token. Do not use gh auth token: it gives all the rights of your session.

Save it on the Host. Paste the token, press Enter, then Ctrl-D:

```sh
mkdir -p ~/.config/la-boiste
install -m 600 /dev/null ~/.config/la-boiste/github-token
cat > ~/.config/la-boiste/github-token
```

## Declare it

Add at the end of `Boistefile.cue`:

```cue
sandbox: {
	// The sandbox gets a placeholder. The real token goes to github.com only.
	secrets: GH_TOKEN: {
		from: file: "~/.config/la-boiste/github-token"
		sendTo: "github.com": true
	}
	// git signs in with the placeholder.
	env: {
		GIT_CONFIG_COUNT:   "1"
		GIT_CONFIG_KEY_0:   "credential.https://github.com.helper"
		GIT_CONFIG_VALUE_0: "!f() { echo username=git; echo \"password=$GH_TOKEN\"; }; f"
	}
}
```

See [secrets](../configuration/values-and-secrets.md) and [what protects them](../security/secrets.md#secrets).

## Clone and push

```sh
la-boiste start
la-boiste ssh
```

In the sandbox, `echo $GH_TOKEN` prints `LB_PH_GH_TOKEN`, not the token. Then
[work in `~/work`](../getting-started.md#your-code):

```sh
git clone https://github.com/<owner>/<project> ~/work/<project>
cd ~/work/<project>
git switch -c agent/task
git push -u origin agent/task
```

The push succeeds. The token limits the repository, not the branch: protect `main` on the forge.

## Other forges

Replace `github` in the steps above. Add `scm.<forge>.#use &` to `sandbox` and put these values in the secret and the
helper. The token file is `~/.config/la-boiste/<forge>-token`. SourceHut HTTPS is read-only: use an SSH key.

| `<forge>` | `sendTo` and helper host | Variable | User name |
|---|---|---|---|
| `gitlab` | `gitlab.com` | `GITLAB_TOKEN` | `git` |
| `codeberg` | `codeberg.org` | `CODEBERG_TOKEN` | `git` |
| `bitbucket` | `bitbucket.org` | `BITBUCKET_TOKEN` | `x-token-auth` |
| `azuredevops` | `dev.azure.com` | `AZURE_DEVOPS_TOKEN` | `git` |

In a command, replace the words in capital letters. `DATE` is the end of the token, like `2027-01-31T00:00:00Z`.

### GitLab

```sh
glab token create la-boiste --repo GROUP/PROJECT --access-level developer --scope write_repository --duration 30d > ~/.config/la-boiste/gitlab-token
```

It needs the glab CLI, the role Maintainer or Owner in the project and, on gitlab.com, a Premium or Ultimate subscription.
By hand: <https://gitlab.com/-/user_settings/personal_access_tokens>.
Generate token > Fine-grained token. In Group and project access, select your project only. Permissions of the resource Code: Download and Push

### Azure DevOps

```sh
az rest --method post --resource 499b84ac-1321-427f-aa17-267ca6975798 --url "https://vssps.dev.azure.com/ORGANIZATION/_apis/tokens/pats?api-version=7.1-preview.1" --body '{"displayName": "la-boiste", "scope": "vso.code_write", "validTo": "DATE", "allOrgs": false}' --query patToken.token --output tsv > ~/.config/la-boiste/azuredevops-token
```

It needs the az CLI after az login. The token can use all the repositories of the organization that you can use: Azure DevOps has no smaller one.
By hand: <https://dev.azure.com>.
User settings > Personal access tokens > New token. Select your organization only. Scope Code: Read & write

**Codeberg**: <https://codeberg.org/user/settings/applications>.
In the access of the token, take Specific repositories, and select yours. Permission repository: read and write

**Bitbucket**: <https://bitbucket.org>.
In the repository: Settings > Security > Access tokens > Create access token. Scope Repositories: Write. The token is for this repository only

## SSH keys instead of a token

[Make a key](sign-commits.md#make-a-key), then register the public key:

- GitHub: in the repository: Settings > Deploy keys > Add deploy key, with Allow write access. The key opens this repository only
- GitLab: in the project: Settings > Repository > Deploy keys > Add new key, with Grant write permissions to this key. The key opens this project only
- Codeberg: in the repository: Settings > Deploy keys, with write access. The key opens this repository only
- Bitbucket: in your account: Personal settings > SSH keys. An access key of one repository is read-only on Bitbucket, so this key opens all your account
- SourceHut: in your account: meta.sr.ht/keys. SourceHut has no key for one repository: this key opens all your account
- Azure DevOps: in your account: User settings > SSH public keys > New key. Azure DevOps has no key for one repository: this key opens all that you can open
