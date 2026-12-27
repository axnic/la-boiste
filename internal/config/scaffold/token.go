package scaffold

import "strings"

// A forgeAccess is how the sandbox uses a token of a forge, and how the user
// makes one with the smallest rights: clone and push, nothing else. The guide
// docs/sandbox/how-to-work-on-a-project.md has the same commands and pages.
type forgeAccess struct {
	Host string // gets the token. Also the host of the clone URL
	Var  string // the variable of the token
	User string // the user name of git over HTTPS. "": the one of the user

	// Command makes the token with the CLI of the forge. "": it cannot. FILE is
	// the file of the token, DATE the end of the token.
	Command, Needs string
	// Page is where the user makes the token by hand, and Rights what to select.
	Page, Rights string
}

// SourceHut is not here: its HTTPS is read-only, a push needs SSH.
var access = map[string]forgeAccess{
	"github": {
		Host: "github.com", Var: "GH_TOKEN",
		Page:   "https://github.com/settings/personal-access-tokens/new?name=la-boiste&description=Clone+and+push+from+a+sandbox&contents=write&expires_in=30",
		Rights: "The page has the rights already (Contents: read and write). In Repository access, take Only select repositories, and select yours. For a repository of an organization, change Resource owner first. The gh CLI cannot make a limited token. Do not use gh auth token: it gives all the rights of your session",
	},
	"gitlab": {
		Host: "gitlab.com", Var: "GITLAB_TOKEN",
		Command: "glab token create la-boiste --repo GROUP/PROJECT --access-level developer --scope write_repository --duration 30d > FILE",
		Needs:   "the glab CLI, the role Maintainer or Owner in the project and, on gitlab.com, a Premium or Ultimate subscription",
		Page:    "https://gitlab.com/-/user_settings/personal_access_tokens",
		Rights:  "Generate token > Fine-grained token. In Group and project access, select your project only. Permissions of the resource Code: Download and Push",
	},
	"codeberg": {
		Host: "codeberg.org", Var: "CODEBERG_TOKEN",
		Page:   "https://codeberg.org/user/settings/applications",
		Rights: "In the access of the token, take Specific repositories, and select yours. Permission repository: read and write",
	},
	"bitbucket": {
		Host: "bitbucket.org", Var: "BITBUCKET_TOKEN", User: "x-token-auth",
		Page:   "https://bitbucket.org",
		Rights: "In the repository: Settings > Security > Access tokens > Create access token. Scope Repositories: Write. The token is for this repository only",
	},
	"azuredevops": {
		Host: "dev.azure.com", Var: "AZURE_DEVOPS_TOKEN",
		Command: `az rest --method post --resource 499b84ac-1321-427f-aa17-267ca6975798 --url "https://vssps.dev.azure.com/ORGANIZATION/_apis/tokens/pats?api-version=7.1-preview.1" --body '{"displayName": "la-boiste", "scope": "vso.code_write", "validTo": "DATE", "allOrgs": false}' --query patToken.token --output tsv > FILE`,
		Needs:   "the az CLI after az login. The token can use all the repositories of the organization that you can use: Azure DevOps has no smaller one",
		Page:    "https://dev.azure.com",
		Rights:  "User settings > Personal access tokens > New token. Select your organization only. Scope Code: Read & write",
	},
}

// TokenFile is the file of the Host that holds the token of the forge.
func (o Options) TokenFile() string { return "~/.config/la-boiste/" + o.Forge + "-token" }

// TokenHost is the only host that gets the token.
func (o Options) TokenHost() string { return access[o.Forge].Host }

// TokenVar is the variable that holds the placeholder of the token.
func (o Options) TokenVar() string { return access[o.Forge].Var }

// TokenUser is the user name of git with the token, or "" for the one of the
// user.
func (o Options) TokenUser() string { return access[o.Forge].User }

// TokenCommand makes the token until the date and writes it in TokenFile. It is
// "" when no CLI can. needs is what the command needs.
func (o Options) TokenCommand(date string) (command, needs string) {
	a := access[o.Forge]

	return strings.NewReplacer("FILE", o.TokenFile(), "DATE", date).Replace(a.Command), a.Needs
}

// TokenPage is the page where the user makes the token, and what to select.
func (o Options) TokenPage() (page, rights string) {
	a := access[o.Forge]

	return a.Page, a.Rights
}

// TakesToken reports whether a token is useful with the forge.
func (o Options) TakesToken() bool { return o.TokenHost() != "" }

// HasToken reports whether the file gets the secret of the forge.
func (o Options) HasToken() bool { return o.Token && o.TakesToken() }
