# Sandbox for one client project

Files: `Boistefile.cue` (this folder). Not validated: no `la-boiste check` or `plan` was run.

## Before `la-boiste start`

1. GitHub token: a fine-grained token, limited to the client repository, contents read/write. Save it on the Host:
   `mkdir -p ~/.config/la-boiste && chmod 700 ~/.config/la-boiste`, then `pbpaste > ~/.config/la-boiste/github-token && chmod 600 ~/.config/la-boiste/github-token`.
2. Client API key: save it the same way to `~/.config/la-boiste/client-api-key`, mode 600.
3. Replace `Your Name` and the noreply email in `image.from.mise.git`.
4. In the sandbox, after each rebuild: `git config --global credential.https://github.com.helper '!f() { echo username=<github-user>; echo "password=$GH_TOKEN"; }; f'`, then `git clone https://github.com/<owner>/<repo> ~/work/<repo>`.
5. Check the client API header. The config assumes `Authorization: Bearer` or `x-api-key`. If the API takes the key in a query string, the placeholder is sent unchanged and the call fails, which is safe but does not work.

## What the agent can reach

Port 443 only, to these hosts: `api.anthropic.com`, `claude.ai`, `platform.claude.com`, `api.openai.com`, `auth.openai.com`, `chatgpt.com`, `github.com`, `api.client-example.com`, `registry.npmjs.org`. Nothing else: no Host files beyond `work`, no SSH (no `github.com:22`), no local network.

## Narrowing

- Drop `boiste.codex` and its volume if you only need Claude Code.
- Node version: the harness brings Node 24. For another version, add `tools: {node: "<ver>"}` and `boiste.mise.tools` to `image.build.allowOutbound`.
- `api.openai.com` may not be needed for the ChatGPT sign-in of Codex. Not verified: the helper list is kept as is.
