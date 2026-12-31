package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"la-boiste/internal/cli/onboarding"
	"la-boiste/internal/config"
	"la-boiste/internal/config/scaffold"
)

var onboardCommandLine = regexp.MustCompile(`(?m)^  la-boiste onboarding (.* )?([a-z0-9.-]+)=<answer>$`)

// The printed commands lead to a file that check accepts. Nothing is written
// before the last yes.
func TestOnboard(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "My Site")
	args := []string{"onboarding"}

	// shows: a part of the next question.
	for _, c := range []struct{ answer, shows string }{
		{"agent=claude,opencode", "HIGH RISK"},
		{"network=closed", "The user can take several values"},
		{"lang=node,python.uv", "gitlab: GitLab\n"},
		{"git-provider=github", "https: private repositories and pushes"},
		{"git-access=https", "Which name and email"},
		{"author=Zoé O'Neil <z@example.com>", "Which MCP servers"},
		{"mcp=none", "large: 4 CPUs and 8G"},
		{"size=large", "the current folder (recommended)"},
		{"folder=" + folder, "GH_TOKEN  -> github.com only"},
	} {
		args = append(args, c.answer)

		code, out, errOut := runIn(t, args...)
		if code != 0 || !strings.Contains(out, c.shows) {
			t.Fatalf("%s: exit code %d, want %q\n%s%s", c.answer, code, c.shows, out, errOut)
		}

		m := onboardCommandLine.FindStringSubmatch(out)
		if m == nil || strings.Contains(m[1], m[2]+"=") {
			t.Fatalf("%s: no next command\n%s", c.answer, out)
		}

		if _, err := os.Stat(folder); err == nil {
			t.Fatalf("%s: the folder exists before the last yes", c.answer)
		}
	}

	if _, out, _ := runIn(t, append(args, "write=no")...); !strings.Contains(out, "nothing is written") {
		t.Errorf("write=no:\n%s", out)
	}

	code, out, errOut := runIn(t, append(args, "write=yes")...)
	if code != 0 || !strings.Contains(out, "la-boiste start") || !strings.Contains(out, "github-token") {
		t.Fatalf("write=yes: exit code %d\n%s%s", code, out, errOut)
	}

	for _, want := range []string{"You can edit Boistefile.cue yourself", "WRITE PLAIN TEXT"} {
		if !strings.Contains(out, want) {
			t.Errorf("write=yes: no %q\n%s", want, out)
		}
	}

	// The build comes after the steps, and its yes gives no new access.
	if build := strings.Index(out, "la-boiste build -c '"+filepath.Join(folder, "Boistefile.cue")+"'"); build < strings.Index(out, "la-boiste start") || !strings.Contains(out, "Ask first, with the reason, for a new host") {
		t.Errorf("no build proposed after the steps:\n%s", out)
	}

	// check fails on the token only: the user makes its file.
	if !strings.Contains(out, "run the agent (claude, then opencode)") {
		t.Errorf("not all the agents:\n%s", out)
	}

	if _, out, errOut := runIn(t, "plan", "-c", filepath.Join(folder, "Boistefile.cue")); !strings.Contains(out, "Plan · my-site") {
		t.Errorf("plan:\n%s%s", out, errOut)
	}

	if code, _, errOut := runIn(t, append(args, "write=yes")...); code != 2 || !strings.Contains(errOut, "has a Boistefile already") {
		t.Errorf("second write: exit code %d\n%s", code, errOut)
	}
}

// A new value at the end replaces the first one. With no
// provider, there is no question about a token.
func TestOnboardChangesAnAnswer(t *testing.T) {
	_, out, _ := runIn(t, "onboarding", "agent=claude", "network=closed", "lang=node", "git-provider=github", "lang=go")
	for _, want := range []string{"la-boiste onboarding agent=claude network=closed lang=go git-provider=github git-access=<answer>"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}

	if _, out, _ := runIn(t, "onboarding", "agent=claude", "network=closed", "lang=none", "git-provider=none"); !strings.Contains(out, "git-provider=none author=<answer>") {
		t.Errorf("no forge:\n%s", out)
	}
}

// A language that the library does not have: the guide asks how to install it
// and its hosts, writes them, and tells how to open an issue.
func TestOnboardAnotherLanguage(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "x")
	args := []string{"onboarding", "agent=claude", "network=closed", "lang=node,gleam"}

	for _, c := range []struct{ answer, next string }{
		{"install=apk:erlang-28,mise:elixir@1.18,ca:HEX_CACERTS_PATH", "build-hosts"},
		{"build-hosts=builds.hex.pm", "hosts"},
		{"hosts=hex.pm,repo.hex.pm", "git-provider"},
	} {
		args = append(args, c.answer)

		if code, out, errOut := runIn(t, args...); code != 0 || !strings.Contains(out, " "+c.next+"=<answer>") {
			t.Fatalf("%s: exit code %d\n%s%s", c.answer, code, out, errOut)
		}
	}

	// With another language, these answers no longer count.
	if _, out, _ := runIn(t, append(args, "git-provider=none", "author=none", "size=small", "mcp=none", "folder="+folder, "lang=go")...); strings.Contains(out, `"hex.pm:443"`) {
		t.Errorf("lang=go keeps the hosts of gleam:\n%s", out)
	}

	code, out, errOut := runIn(t, append(args, "git-provider=none", "author=none", "size=small", "mcp=none", "folder="+folder, "write=yes")...)
	if code != 0 || !strings.Contains(out, "gh issue create --repo axnic/la-boiste --title 'Add gleam") {
		t.Fatalf("exit code %d\n%s%s", code, out, errOut)
	}

	if code, out, errOut := runIn(t, "check", "-c", filepath.Join(folder, "Boistefile.cue")); code != 0 {
		t.Errorf("check: exit code %d\n%s%s", code, out, errOut)
	}

	src, _ := os.ReadFile(filepath.Join(folder, "Boistefile.cue"))
	for _, want := range []string{`{"erlang-28": true}`, `{"elixir": "1.18"}`, `{HEX_CACERTS_PATH: "/etc/ssl/certs/ca-certificates.crt"}`, `{"builds.hex.pm:443": true}`, `{"hex.pm:443": true, "repo.hex.pm:443": true}`} {
		if !strings.Contains(string(src), want) {
			t.Errorf("no %s in\n%s", want, src)
		}
	}
}

// The last step makes the token or the SSH key with the smallest rights, and
// the file signs git in with it. With SourceHut, a push needs SSH.
func TestOnboardGitAccess(t *testing.T) {
	for _, c := range []struct{ provider, access, want, not, file string }{
		{"github", "https", "personal-access-tokens/new?name=la-boiste&description=Clone+and+push+from+a+sandbox&contents=write", "It needs", `echo username=git; echo \"password=$GH_TOKEN\"`},
		{"gitlab", "https", "--scope write_repository --duration 30d > ~/.config/la-boiste/gitlab-token\n", "FILE", `credential.https://gitlab.com.helper`},
		{"azuredevops", "https", `"scope": "vso.code_write", "validTo": "20`, "DATE", "AZURE_DEVOPS_TOKEN"},
		{"bitbucket", "https", "clone your repository with its HTTPS address", "ssh-keygen", "echo username=x-token-auth;"},
		{"github", "ssh", "ssh-keygen -t ed25519 -C la-boiste-x -f ~/.ssh/la-boiste-x\n", "github-token", `"~/.ssh/la-boiste-x.pub"`},
		{"azuredevops", "ssh", "ssh-keygen -t rsa -b 4096", "-token", `"ssh.dev.azure.com": "auto"`},
		{"sourcehut", "ssh", "meta.sr.ht/keys", "-token", "(scm.sourcehut & {#ssh: true}).#use"},
		{"github,gitlab", "https", "Make a token for gitlab", "ssh-keygen", `GIT_CONFIG_COUNT:   "2"`},
		{"github,sourcehut", "https", "meta.sr.ht/keys", "-token\n\n3.", "(scm.sourcehut & {#ssh: true}).#use"},
		{"azuredevops,github", "ssh", "ssh-keygen -t rsa -b 4096", "-token", `"ssh.dev.azure.com": "auto"`},
		{"github", "public", "la-boiste start", "ssh-keygen", "scm.github.#use & // HTTPS only"},
	} {
		folder := filepath.Join(t.TempDir(), "x")
		_, out, errOut := runIn(t, "onboarding", "agent=claude", "network=closed", "lang=none", "git-provider="+c.provider, "git-access="+c.access, "author=none", "mcp=none", "size=small", "folder="+folder, "write=yes")

		if !strings.Contains(out, c.want) || strings.Contains(out, c.not) {
			t.Errorf("%s %s: want %q, not %q\n%s%s", c.provider, c.access, c.want, c.not, out, errOut)
		}

		if src, _ := os.ReadFile(filepath.Join(folder, "Boistefile.cue")); !strings.Contains(string(src), c.file) {
			t.Errorf("%s %s: no %q in\n%s", c.provider, c.access, c.file, src)
		}

		if _, out, errOut := runIn(t, "plan", "-c", filepath.Join(folder, "Boistefile.cue")); !strings.Contains(out, "Plan · x") {
			t.Errorf("%s %s: plan:\n%s%s", c.provider, c.access, out, errOut)
		}
	}

	if _, out, _ := runIn(t, "onboarding", "agent=claude", "network=closed", "lang=none", "git-provider=sourcehut"); strings.Contains(out, "- https:") || !strings.Contains(out, "- ssh:") {
		t.Errorf("sourcehut: a push over HTTPS is not possible\n%s", out)
	}

	if _, out, errOut := runIn(t, "onboarding", "agent=claude", "network=closed", "lang=none", "git-provider=none,github"); !strings.Contains(out+errOut, "none alone") {
		t.Errorf("none with another Git host:\n%s", out)
	}

	// The access is the one of the last Git host.
	if _, out, _ := runIn(t, "onboarding", "agent=claude", "network=closed", "lang=none", "git-provider=github", "git-access=https", "git-provider=gitlab"); !strings.Contains(out, " git-access=<answer>") {
		t.Errorf("no question for the new Git host:\n%s", out)
	}
}

// An agent that the library does not have is installed like another language,
// with no agent of the library. A Git host is not in the file: the user learns
// it before the last yes. The agent proposes an issue for both.
func TestOnboardOtherProducts(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "x")
	args := []string{"onboarding", "agent=plandex", "network=closed", "lang=none"}

	if _, out, _ := runIn(t, args...); !strings.Contains(out, "la-boiste does not know plandex yet") {
		t.Fatalf("no question about its install:\n%s", out)
	}

	args = append(args, "install=apk:uv,mise:pipx:plandex@3.2.9,state:.vibe", "build-hosts=pypi.org", "hosts=api.mistral.ai", "git-provider=gitea", "author=none", "mcp=none", "size=small", "folder="+folder)

	if _, out, _ := runIn(t, args...); !strings.Contains(out, "NOT IN THIS FILE, because la-boiste does not have it yet: gitea.") {
		t.Errorf("the review does not name the Git host:\n%s", out)
	}

	_, out, errOut := runIn(t, append(args, "write=yes")...)
	for _, want := range []string{"run the agent (plandex)", "--title 'Add plandex to the agents of the library'", "`~/.vibe` (volume)", "--title 'Add gitea to the Git providers of the library'"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s%s", want, out, errOut)
		}
	}

	if code, out, errOut := runIn(t, "check", "-c", filepath.Join(folder, "Boistefile.cue")); code != 0 {
		t.Errorf("check: exit code %d\n%s%s", code, out, errOut)
	}

	src, _ := os.ReadFile(filepath.Join(folder, "Boistefile.cue"))
	if strings.Contains(string(src), "agentic") || !strings.Contains(string(src), `"/home/agent/.vibe": volumes["state-vibe"]`) {
		t.Errorf("the file:\n%s", src)
	}
}

// MCP servers: from an image, from a package, and on the Host, in one
// conversation. A new place
// clears the other answers of the server.
func TestOnboardMCPServers(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "x")
	args := []string{"onboarding", "agent=claude", "network=closed", "lang=none", "git-provider=none", "author=none"}

	// missing: the answers that the conversation still needs.
	for _, c := range []struct{ answers, missing string }{
		{"mcp=github,time,files", "mcp.github.where= mcp.github.image= mcp.github.hosts= mcp.time.where= mcp.time.image= mcp.time.hosts= mcp.files.where= mcp.files.image= mcp.files.hosts="},
		{"mcp.github.where=isolated|mcp.github.image=image:ghcr.io/github/github-mcp-server:v0.20.1|mcp.github.hosts=api.github.com,raw.githubusercontent.com", "mcp.github.secrets= mcp.time.where= mcp.time.image= mcp.time.hosts= mcp.files.where= mcp.files.image= mcp.files.hosts="},
		{"mcp.github.secrets=GITHUB_TOKEN@api.github.com,GITHUB_TOKEN@raw.githubusercontent.com|mcp.time.where=host|mcp.time.command=uvx mcp-server-time|mcp.files.where=host", "mcp.time.secrets= mcp.files.command= mcp.files.secrets="},
		{"mcp.time.where=isolated|mcp.time.image=pypi:mcp-server-time==2025.9.25|mcp.time.port=8000|mcp.time.hosts=none", "mcp.files.command= mcp.files.secrets="},
	} {
		args = append(args, strings.Split(c.answers, "|")...)

		if code, out, errOut := runIn(t, args...); code != 0 || !strings.Contains(out, "Still missing: "+c.missing+"\n") || !strings.Contains(out, "Step 7 of 10") {
			t.Fatalf("%s: exit code %d, want %s\n%s%s", c.answers, code, c.missing, out, errOut)
		}
	}

	args = append(args, "mcp.files.command=nono run --silent --read ~/notes --block-net -- npx -y files", "mcp.files.secrets=FILES_KEY", "size=small")
	if code, out, errOut := runIn(t, args...); code != 0 || !strings.Contains(out, " folder=<answer>") {
		t.Fatalf("exit code %d\n%s%s", code, out, errOut)
	}

	if code, _, errOut := runIn(t, append(args, "mcp.files.port=8000")...); code != 2 || !strings.Contains(errOut, "the port of the server time") {
		t.Errorf("one port for two servers: exit code %d\n%s", code, errOut)
	}

	// Without the servers, their answers go.
	if _, out, _ := runIn(t, append(args, "mcp=none")...); strings.Contains(out, "mcp.") {
		t.Errorf("mcp=none keeps answers:\n%s", out)
	}

	args = append(args, "folder="+folder)
	if _, out, _ := runIn(t, args...); !strings.Contains(out, "files  on this computer, with a sandbox tool") || !strings.Contains(out, "github  in its own MicroVM -> api.github.com:443, raw.githubusercontent.com:443") {
		t.Errorf("no tree of the servers:\n%s", out)
	}

	_, out, errOut := runIn(t, append(args, "write=yes")...)
	for _, want := range []string{"claude mcp add --scope user github -- lbguest mcp connect github\n", "--transport http --scope user time http://127.0.0.1:8000/mcp\n", "cat > ~/.config/la-boiste/github-github_token\n", "cat > ~/.config/la-boiste/files-files_key\n", "give its install command"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s%s", want, out, errOut)
		}
	}

	if strings.Count(out, "cat > ~/.config/la-boiste/github-github_token\n") != 1 {
		t.Errorf("the secret of two hosts is not saved one time:\n%s", out)
	}

	src, _ := os.ReadFile(filepath.Join(folder, "Boistefile.cue"))
	if strings.Contains(string(src), "uvx") || !strings.Contains(string(src), "mcp-server-time==2025.9.25") {
		t.Errorf("the file keeps the command of the first place:\n%s", src)
	}
}

// An open network shows its risk with the complete file, and asks no question
// about the hosts of a language. The MCP servers stay closed.
func TestOnboardOpenNetwork(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "x")
	args := []string{"onboarding", "agent=claude", "network=open", "lang=gleam", "install=apk:gleam"}

	if _, out, _ := runIn(t, args...); !strings.Contains(out, " git-provider=<answer>") {
		t.Fatalf("a question about hosts:\n%s", out)
	}

	args = append(args, "git-provider=none", "author=none", "mcp=x", "mcp.x.where=isolated", "mcp.x.image=npm:x@1", "mcp.x.hosts=none", "size=small", "folder="+folder)

	_, out, errOut := runIn(t, args...)
	for _, want := range []string{"OPEN NETWORK. ⚠️ HIGH RISK", `allowOutbound: "@public": true`, "CAN REACH EVERY SERVER", "x  in its own MicroVM no network"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s%s", want, out, errOut)
		}
	}

	if strings.Contains(out, "all the other hosts are denied") || strings.Contains(out, "All the others are denied") {
		t.Errorf("the text says that the network is closed:\n%s", out)
	}
}

// Each agent has its own step: with the commands for the three that la-boiste
// knows, and with a research for the others.
func TestOnboardDeclaresTheServersInEachAgent(t *testing.T) {
	defer func(old func(context.Context, string) ([]string, error)) { onboarding.LookupHost = old }(onboarding.LookupHost)

	onboarding.LookupHost = func(context.Context, string) ([]string, error) { return []string{"20.1.1.1"}, nil }

	_, out, errOut := runIn(t, "onboarding", "agent=claude,codex,gemini,opencode,plandex", "network=closed", "lang=none", "install=apk:plandex,state:.plandex", "hosts=none", "git-provider=none", "author=none", "mcp=docs,files,time",
		"mcp.docs.where=remote", "mcp.docs.url=https://mcp.example.com/mcp", "mcp.docs.hosts=none", "mcp.docs.secrets=DOCS_TOKEN@mcp.example.com",
		"mcp.files.where=isolated", "mcp.files.image=npm:files@1", "mcp.files.hosts=none",
		"mcp.time.where=isolated", "mcp.time.image=npm:time@1", "mcp.time.hosts=none", "mcp.time.port=8000",
		"size=small", "folder="+filepath.Join(t.TempDir(), "x"), "write=yes")

	for _, want := range []string{
		"codex mcp add docs --url https://mcp.example.com/mcp --bearer-token-env-var DOCS_TOKEN\n", "codex mcp add files -- lbguest mcp connect files\n", "codex mcp add time --url http://127.0.0.1:8000/mcp\n",
		"gemini mcp add --scope user --transport http docs https://mcp.example.com/mcp --header \"Authorization: Bearer $DOCS_TOKEN\"\n", "gemini mcp add --scope user files lbguest mcp connect files\n",
		"for opencode, plandex.", "<REPLACE: the commands for opencode>", "<REPLACE: the commands for plandex>",
		"- docs: streamable HTTP, https://mcp.example.com/mcp, with the header Authorization: Bearer and the value of the variable DOCS_TOKEN\n", "- files: stdio, the command is: lbguest mcp connect files\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s%s", want, out, errOut)
		}
	}
}

// A server that has a URL is not in the toolset: the sandbox opens its hosts, and
// the agent gets its URL. A private address needs allowPrivateDomains.
func TestOnboardRemoteServers(t *testing.T) {
	addresses := map[string]string{"mcp.example.com": "20.1.1.1", "n8n.corp.example": "10.0.0.72", "auth.corp.example": "10.0.0.73", "me.example": "127.0.0.1"}

	defer func(old func(context.Context, string) ([]string, error)) { onboarding.LookupHost = old }(onboarding.LookupHost)

	onboarding.LookupHost = func(_ context.Context, name string) ([]string, error) {
		if a, ok := addresses[name]; ok {
			return []string{a}, nil
		}

		return nil, errors.New("no such host")
	}

	folder := filepath.Join(t.TempDir(), "x")
	public := []string{"onboarding", "agent=claude", "network=closed", "lang=none", "git-provider=none", "author=none", "mcp=docs,n8n", "size=small", "folder=" + folder,
		"mcp.docs.where=remote", "mcp.docs.url=https://mcp.example.com/mcp", "mcp.docs.hosts=none", "mcp.docs.secrets=DOCS_TOKEN@mcp.example.com"}

	if _, out, _ := runIn(t, append(slices.Clone(public), "mcp=docs")...); strings.Contains(out, "allowPrivateDomains") || strings.Contains(out, "toolset") {
		t.Errorf("a public server changes more than its hosts:\n%s", out)
	}

	args := append(slices.Clone(public), "mcp.n8n.where=remote", "mcp.n8n.url=https://n8n.corp.example/mcp", "mcp.n8n.hosts=auth.corp.example", "mcp.n8n.secrets=none", "write=yes")

	_, out, errOut := runIn(t, args...)
	for _, want := range []string{
		"claude mcp add --transport http --scope user docs https://mcp.example.com/mcp --header \"Authorization: Bearer $DOCS_TOKEN\"\n",
		"--scope user n8n https://n8n.corp.example/mcp\n", "cat > ~/.config/la-boiste/docs-docs_token\n", "allowPrivateDomains: true, next to allowOutbound",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s%s", want, out, errOut)
		}
	}

	// The check fails until the user saves the token: the agent runs it two times.
	if strings.Count(out, "la-boiste check -c "+"'"+filepath.Join(folder, "Boistefile.cue")+"'") != 2 || !strings.Contains(out, "This is normal now") {
		t.Errorf("no check before and after the secrets:\n%s", out)
	}

	if strings.Contains(out, "REPLACE") {
		t.Errorf("a research for Claude Code:\n%s", out)
	}

	src, _ := os.ReadFile(filepath.Join(folder, "Boistefile.cue"))
	for _, want := range []string{`"mcp.example.com:443": true`, `"n8n.corp.example:443": true`, `"auth.corp.example:443": true`, "allowPrivateDomains: true"} {
		if !strings.Contains(strings.Join(strings.Fields(string(src)), " "), want) {
			t.Errorf("no %s in\n%s", want, src)
		}
	}

	// plan loads the file: check needs the file of the token.
	if _, out, errOut := runIn(t, "plan", "-c", filepath.Join(folder, "Boistefile.cue")); !strings.Contains(out, "allow_private_domains") {
		t.Errorf("plan:\n%s%s", out, errOut)
	}

	for _, answer := range []string{"mcp.docs.url=https://10.0.0.72/mcp", "mcp.docs.url=https://me.example/mcp", "mcp.docs.url=https://unknown.example/", "mcp.docs.url=https://a:b@mcp.example.com/", "mcp.docs.url=https://mcp.example.com/?key=x", "mcp.docs.url=https://mcp.example.com/;id", "mcp.docs.url=ftp://mcp.example.com/", "mcp.docs.secrets=X@other.example"} {
		if code, _, errOut := runIn(t, append(slices.Clone(public), answer)...); code != 2 {
			t.Errorf("%s: exit code %d\n%s", answer, code, errOut)
		}
	}
}

func TestOnboardRefusesServers(t *testing.T) {
	isolated := []string{"onboarding", "mcp=x", "mcp.x.where=isolated", "mcp.x.hosts=a.com"}
	for _, answer := range []string{"mcp=Git Hub", "mcp.y.where=host", "mcp.x.where=cloud", "mcp.x.image=image:ghcr.io/a/b", `mcp.x.image=npm:a"@1`, "mcp.x.image=npm:a", "mcp.x.image=pypi:a", "mcp.x.image=npm:a@1 && curl", "mcp.x.port=0", "mcp.x.env=A", "mcp.x.command=a\nb", "mcp.x.command=nono", "mcp.x.command=nono run --silent", "mcp.x.secrets=KEY", "mcp.x.secrets=KEY@b.com", "mcp.x.secrets=ghp-abc"} {
		if code, _, errOut := runIn(t, append(isolated, answer)...); code != 2 {
			t.Errorf("%s: exit code %d\n%s", answer, code, errOut)
		}
	}
}

func TestOnboardRefuses(t *testing.T) {
	for _, args := range [][]string{{"-c", "x.cue", "onboarding"}} {
		if code, _, errOut := runIn(t, args...); code != 2 {
			t.Errorf("%v: exit code %d\n%s", args, code, errOut)
		}
	}

	for _, answer := range []string{"claude", "x=y", "agent=", "preset=nope", "ide=nope", "install=apk:x,state:../y", "install=apk:x,state:/etc", "git-provider=git.corp.example", "network=air-gapped", "lang=Cobol", "lang=java", "install=elixir", "install=mise:elixir", "install=ca:HEX_CACERTS_PATH", "install=apk:x,ca:PATH", `install=apk:a"b`, "hosts=http://a.com", "hosts=a.com:22", "author=Zoé", `author=a"b <z@example.com>`, "git-access=token", "size=huge", "folder="} {
		if code, _, errOut := runIn(t, "onboarding", answer); code != 2 {
			t.Errorf("%s: exit code %d\n%s", answer, code, errOut)
		}
	}
}

// The git identity of the Host is a proposal. With none, or one that the file
// cannot hold, nothing is proposed.
func TestOnboardProposesTheAuthor(t *testing.T) {
	config := filepath.Join(t.TempDir(), "gitconfig")
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)

	for _, c := range []struct{ config, first string }{
		{"[user]\nname = Zoé X\nemail = z@example.com\n", "'Zoé X <z@example.com>': from the git configuration of this computer (recommended)"},
		{"[user]\nname = Zoé X\n", "none: decide later (recommended)"},
		{"", "none: decide later (recommended)"},
	} {
		if err := os.WriteFile(config, []byte(c.config), 0o600); err != nil {
			t.Fatal(err)
		}

		if _, out, _ := runIn(t, "onboarding", "agent=claude", "network=open", "lang=none", "git-provider=none"); !strings.Contains(out, "  - "+c.first+"\n") {
			t.Errorf("%q: no %q in\n%s", c.config, c.first, out)
		}
	}
}

// In a folder with a Boistefile, the onboarding leads a change.
func TestOnboardOfAnExistingFile(t *testing.T) {
	code, out, _ := runWith(t, []byte("package lb\n"), "onboarding")
	if code != 0 || !strings.Contains(out, "what do you want to change?") {
		t.Errorf("exit code %d\n%s", code, out)
	}

	// The first step of a new sandbox checks the computer, which CI cannot pass.
	if !strings.Contains(out, "WHERE TO LOOK") || !strings.Contains(out, "WRITE PLAIN TEXT") {
		t.Errorf("no pages or no rule of the form:\n%s", out)
	}
}

// The help and the suggestions do not name the command.
func TestOnboardIsHidden(t *testing.T) {
	for _, arg := range []string{"--help", "onboardin"} {
		if _, out, errOut := runIn(t, arg); strings.Contains(out+errOut, "onboarding") {
			t.Errorf("%s:\n%s%s", arg, out, errOut)
		}
	}
}

// In a terminal, a person gets the command for a person. An agent can have a
// terminal.
func TestOnlyForAgents(t *testing.T) {
	for _, v := range []string{"LB_AGENT", "CLAUDECODE", "AI_AGENT", "GEMINI_CLI", "CURSOR_AGENT", "CODEX_SANDBOX"} {
		t.Setenv(v, "")
	}

	if onlyForAgents(true) == nil || onlyForAgents(false) != nil {
		t.Error("only a terminal is refused")
	}

	t.Setenv("LB_AGENT", "1")

	if err := onlyForAgents(true); err != nil {
		t.Errorf("an agent in a terminal: %v", err)
	}
}

// Every product of the library is used as it is: init and onboarding write a file
// that check and plan accept. The table comes from the library, so it follows it.
func TestEveryProductOfTheLibrary(t *testing.T) {
	library, err := config.Library()
	if err != nil {
		t.Fatal(err)
	}

	// The flag of init and the answer of the onboarding.
	keys := map[string][2]string{
		"agentic": {"agent", "agent"}, "lang": {"lang", "lang"}, "scm": {"git-provider", "git-provider"},
		"preset": {"preset", "preset"}, "ade": {"ade", "ade"}, "ide": {"ide", "ide"},
	}

	for _, c := range library {
		for _, p := range c.Products {
			t.Run(c.Package+"."+p.Name, func(t *testing.T) {
				flag, key := keys[c.Package][0], keys[c.Package][1]
				expr := scaffold.Product{Package: c.Package, Name: p.Name}.Expr()

				byInit, byOnboarding := filepath.Join(t.TempDir(), "x"), filepath.Join(t.TempDir(), "x")
				if code, out, errOut := runIn(t, "init", byInit, "--"+flag, p.Name); code != 0 {
					t.Fatalf("init: exit code %d\n%s%s", code, out, errOut)
				}

				args := []string{"onboarding", "agent=claude", "network=closed", "lang=none", "git-provider=none", "author=none", "mcp=none", "size=small", key + "=" + p.Name, "folder=" + byOnboarding, "write=yes"}
				if c.Package == "scm" {
					args = append(args, "git-access=public")
				}

				if code, out, errOut := runIn(t, args...); code != 0 || strings.Contains(out, "gh issue") {
					t.Fatalf("onboarding: exit code %d\n%s%s", code, out, errOut)
				}

				for _, folder := range []string{byInit, byOnboarding} {
					file := filepath.Join(folder, "Boistefile.cue")

					src, _ := os.ReadFile(file)
					if !strings.Contains(string(src), expr+".#use") && !strings.Contains(string(src), "("+expr+" & {") {
						t.Fatalf("no %s in\n%s", expr, src)
					}

					if code, out, errOut := runIn(t, "check", "-c", file); code != 0 {
						t.Fatalf("check: exit code %d\n%s%s\n%s", code, out, errOut, src)
					}

					if code, out, errOut := runIn(t, "plan", "-c", file); !strings.Contains(out, "Plan · x") {
						t.Fatalf("plan: exit code %d\n%s%s", code, out, errOut)
					}
				}
			})
		}
	}
}

// All the products of each package together, and products that mount the same
// folders.
func TestProductsTogether(t *testing.T) {
	library, err := config.Library()
	if err != nil {
		t.Fatal(err)
	}

	flags := map[string]string{"agentic": "agent", "lang": "lang", "preset": "preset", "ade": "ade", "ide": "ide"}

	var all []string

	for _, c := range library {
		if flag, ok := flags[c.Package]; ok {
			// One container engine at most: "podman" cannot go with "docker".
			names := slices.DeleteFunc(c.Names(), func(n string) bool { return n == "container.podman" })
			all = append(all, "--"+flag, strings.Join(names, ","))
		}
	}

	folder := filepath.Join(t.TempDir(), "x")
	if code, out, errOut := runIn(t, append([]string{"init", folder}, all...)...); code != 0 {
		t.Fatalf("exit code %d\n%s%s", code, out, errOut)
	}

	if code, out, errOut := runIn(t, "check", "-c", filepath.Join(folder, "Boistefile.cue")); code != 0 {
		t.Errorf("check: exit code %d\n%s%s", code, out, errOut)
	}
}

// The answer of a user with three agents, one of them with no host.
func TestOnboardThreeAgents(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "x")

	code, out, errOut := runIn(t, "onboarding", "agent=claude,opencode,devin", "network=closed", "lang=elixir,node.deno", "git-provider=github", "git-access=public", "author=none", "mcp=none", "size=small", "folder="+folder, "write=yes")
	if code != 0 || !strings.Contains(out, "run the agent (claude, then opencode, then devin)") || strings.Contains(out, "gh issue") {
		t.Fatalf("exit code %d\n%s%s", code, out, errOut)
	}

	file := filepath.Join(folder, "Boistefile.cue")
	src, _ := os.ReadFile(file)

	flat := strings.Join(strings.Fields(string(src)), " ")
	for _, want := range []string{
		`(agentic.claude & {#state: volumes.claude}).#use`,
		`(agentic.opencode & {#state: volumes.opencode, #config: volumes["opencode-config"]}).#use`,
		`(agentic.devin & {#state: volumes.devin, #config: volumes["devin-config"]}).#use`,
		`lang.elixir.#use`, `lang.node.deno.#use`,
		`"devin-config": {kind: "dir"}`,
		`The library opens no host for devin`,
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("no %s in\n%s", want, src)
		}
	}

	if code, out, errOut := runIn(t, "check", "-c", file); code != 0 {
		t.Errorf("check: exit code %d\n%s%s", code, out, errOut)
	}

	if _, out, errOut := runIn(t, "plan", "-c", file); !strings.Contains(out, "Plan · x") || !strings.Contains(out, "static.devin.ai") {
		t.Errorf("plan:\n%s%s", out, errOut)
	}
}

// Usual names and short names lead to the product; a group asks which one. A
// name that the library does not have is still unknown, and a part of a name is
// not a name.
func TestOnboardNamesOfTheLibrary(t *testing.T) {
	for v, want := range map[string]string{
		"agentic/claude-code": "claude", "agentic/mistral-vibe": "mistralvibe", "lang/deno": "node.deno", "lang/golang": "go",
		"lang/python": "python", "lang/uv": "python.uv", "scm/azure-devops": "azuredevops", "preset/rust-native": "dev.rust-native",
	} {
		pkg, name, _ := strings.Cut(v, "/")
		if p, found, err := scaffold.FindProduct(pkg, name); err != nil || !found || p.Name != want {
			t.Errorf("%s: %q, %v, %v", v, p.Name, found, err)
		}
	}

	if _, _, err := scaffold.FindProduct("lang", "java"); err == nil || !strings.Contains(err.Error(), "java.gradle or java.maven") {
		t.Errorf("java: %v", err)
	}

	for _, l := range []string{"gleam", "script"} {
		if code, out, errOut := runIn(t, "onboarding", "agent=claude", "network=closed", "lang="+l); code != 0 || !strings.Contains(out, "la-boiste does not know "+l+" yet") {
			t.Errorf("lang=%s: exit code %d\n%s%s", l, code, out, errOut)
		}
	}

	t.Chdir(t.TempDir())

	// Each question has the names that it can take, and no other.
	for _, c := range []struct {
		answers     []string
		has, hasNot []string
	}{
		// With an answer, the first question comes without the check of the computer, which fails on a CI with no KVM.
		{[]string{"network=closed"}, []string{"- agents (`agentic.`): aider, ", "- ADEs (`ade.`): "}, []string{"- languages", "- forges"}},
		{[]string{"agent=claude", "network=closed"}, []string{"- languages (`lang.`): bash, ", "- presets (`preset.`): ", "- IDEs (`ide.`): "}, []string{"- agents", "- forges"}},
		{[]string{"agent=claude", "network=closed", "lang=none"}, []string{"- forges (`scm.`): "}, []string{"- agents", "- languages", "- presets"}},
	} {
		_, out, errOut := runIn(t, append([]string{"onboarding"}, c.answers...)...)
		for _, w := range c.has {
			if !strings.Contains(out, w) {
				t.Errorf("%v: no %q\n%s%s", c.answers, w, out, errOut)
			}
		}

		for _, w := range c.hasNot {
			if strings.Contains(out, w) {
				t.Errorf("%v: has %q\n%s", c.answers, w, out)
			}
		}
	}
}
