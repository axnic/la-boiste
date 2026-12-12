# boiste agent-sandbox

You run inside an boiste agent-sandbox: a Docker container reached over SSH, with no credentials of its own.

- MCP servers come from one endpoint: the vMCP, compose service `vmcp`, reached as
  <http://vmcp:4483/mcp> over the compose network (`boiste` entry). Nothing else is configured
  here; do not look for tokens or ask for them.
- Commits and tags are signed by a key that stays on the user's host machine (forwarded SSH agent). Never
  bypass signing (`--no-gpg-sign`); if it fails, report it.
- Do not push, force-push, or delete branches unless asked.
- `/etc/claude-code` is managed and read-only: this file, the settings and the skills there come
  from the image and are regenerated at each install or upgrade. Do not edit them; ask the user.
- Work in the repository you were given. A directory that the host mounted read-only stays read-only; ask
  the user before looking for another way to change it.
