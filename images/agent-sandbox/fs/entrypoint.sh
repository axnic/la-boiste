#!/bin/sh
# Entrypoint of the agent-sandbox: prepares the agent's environment (commit signing, buildx),
# then runs sshd in the foreground. Runs as root; setup steps run as the agent user and
# never stop the agent-sandbox when they fail.
# The agent's server runs as boiste-agent (as_server), never as root.
set -eu

AGENT_PATH=/home/agent/.local/share/mise/shims:/home/agent/.local/bin:/usr/local/bin:/usr/bin:/bin
CLAUDE_CONFIG_DIR=/home/agent/.claude

# as_agent SCRIPT: run SCRIPT with sh as the agent user, keeping the container env (GIT_SIGNING_KEY...).
as_agent() {
	setpriv --reuid=1000 --regid=1000 --init-groups \
		env HOME=/home/agent USER=agent LOGNAME=agent PATH="$AGENT_PATH" CLAUDE_CONFIG_DIR="$CLAUDE_CONFIG_DIR" \
		sh -c "$1"
}

# as_server ARGS: run ARGS as boiste-agent, the user of the agent's server (not root). Its only capability is CHOWN: it
# hands the certificate of the CLI to the agent user.
as_server() {
	setpriv --reuid="$(id -u boiste-agent)" --regid="$(id -g boiste-agent)" --init-groups \
		--inh-caps=+chown --ambient-caps=+chown env HOME=/nonexistent "$@"
}

# ssh_setup: host key on a volume (a client's known_hosts stays valid across rebuilds), and the env
# SSH sessions get: the container env does not reach them, so sshd hands it over (SetEnv).
# CLAUDE_CONFIG_DIR puts .claude.json inside ~/.claude, a volume: the `claude login` done in the agent-sandbox
# survives rebuilds. Claude's version is mise's: no auto-update.
ssh_setup() {
	key=/etc/ssh/keys/ssh_host_ed25519_key
	[ -f "$key" ] || ssh-keygen -q -t ed25519 -N '' -f "$key"
	printf 'SetEnv PATH=%s DISABLE_AUTOUPDATER=1 CLAUDE_CONFIG_DIR=%s\n' "$AGENT_PATH" "$CLAUDE_CONFIG_DIR" \
		>/run/sshd-env.conf
}

# machine_id_setup: a client may key the agent-sandbox's identity (pairing, sealed credentials, which home it uses)
# on /etc/machine-id, which a package generates at build time: a rebuild would make the agent-sandbox a new,
# unpaired machine. Keep the first one on the host-key volume and restore it at each start.
machine_id_setup() {
	saved=/etc/ssh/keys/machine-id
	if [ -f "$saved" ]; then
		cp "$saved" /etc/machine-id
	elif [ -f /etc/machine-id ]; then
		cp /etc/machine-id "$saved"
	fi
}

# identity_setup: the git identity of the commits made in the agent-sandbox, typed at `mise run install` and
# passed by compose (see .env). GIT_USER_NAME and GIT_USER_EMAIL are the author. GIT_SIGNING_KEY is the public half
# of the key that signs the commits; its private half is reached through the SSH agent forwarded by the client's
# connection, and signing is on only when it is set. GIT_PUSH_KEY is the public half of the key that pushes: ssh
# is told to use that key alone, when it is set and differs from GIT_SIGNING_KEY. A signing key is not always a key
# GitLab accepts for login: pinned, it makes the fetch fail, so ssh then takes the keys of the forwarded agent.
# Written to the XDG git config (~/.config/git/config), rewritten at each start.
# allowed_signers lets `git log --show-signature` verify the commits signed in the agent-sandbox.
identity_setup() {
	# shellcheck disable=SC2016  # expanded by the agent's shell, not here
	as_agent '
    mkdir -p ~/.config/git ~/.ssh
    config=~/.config/git/config
    : > "$config"
    if [ -n "${GIT_USER_NAME:-}" ]; then git config --file "$config" user.name "$GIT_USER_NAME"; fi
    if [ -n "${GIT_USER_EMAIL:-}" ]; then git config --file "$config" user.email "$GIT_USER_EMAIL"; fi
    if [ -n "${GIT_PUSH_KEY:-}" ] && [ "$GIT_PUSH_KEY" != "${GIT_SIGNING_KEY:-}" ]; then
      printf "%s\n" "$GIT_PUSH_KEY" > ~/.ssh/boiste-push.pub
      git config --file "$config" core.sshCommand "ssh -i ~/.ssh/boiste-push.pub -o IdentitiesOnly=yes"
    fi
    if [ -n "${GIT_SIGNING_KEY:-}" ]; then
      git config --file "$config" user.signingkey "key::$GIT_SIGNING_KEY"
      git config --file "$config" gpg.format ssh
      git config --file "$config" commit.gpgsign true
      git config --file "$config" tag.gpgsign true
      if [ -n "${GIT_USER_EMAIL:-}" ]; then
        echo "$GIT_USER_EMAIL $GIT_SIGNING_KEY" > ~/.config/git/allowed_signers
        git config --file "$config" gpg.ssh.allowedSignersFile ~/.config/git/allowed_signers
      fi
    fi
  '
}

# registry_setup: images are built by the buildkit service, through the buildx remote driver. The
# agent-sandbox holds no registry credentials: it cannot push, and reads registries through zot only (the
# `registry` compose service, plain HTTP on registry:5000).
registry_setup() {
	as_agent "
    docker buildx inspect boiste > /dev/null 2>&1 ||
      docker buildx create --name boiste --driver remote tcp://buildkit:1234 > /dev/null
    docker buildx use --default boiste
  "
}

# A fresh named volume is root-owned. BOISTE_CLIENT_DIRS lists the directories a client keeps in volumes (compose.override.yaml).
chown agent:agent /home/agent/work "$CLAUDE_CONFIG_DIR"
for dir in ${BOISTE_CLIENT_DIRS:-}; do
	mkdir -p "$dir" && chown agent:agent "$dir"
done

ssh_setup
machine_id_setup
identity_setup || echo "git identity setup failed, continuing" >&2
registry_setup || echo "registry/buildx setup failed, continuing" >&2

# The server's files, owned by its user. Its copy of the CA key: the key is mounted at /etc/boiste/private, a directory
# only root can open, so root copies it out for the server alone. The agent never sees the key nor this copy (0700 dir).
# The CLI's directory is fresh or root-owned on a volume from before.
install -d -m 0700 -o boiste-agent -g boiste-agent /run/boiste-agent
install -d -m 0755 -o boiste-agent -g boiste-agent /run/boiste-cli
install -m 0600 -o boiste-agent -g boiste-agent /etc/boiste/private/ca.key /run/boiste-agent/ca.key ||
	echo "clé de la CA gRPC non copiée, le serveur de l'agent ne démarrera pas" >&2
# The agent's server runs beside sshd, as boiste-agent: it answers the status and the motd over mTLS.
as_server boiste-agent _ serve &

exec /usr/sbin/sshd -D -e
