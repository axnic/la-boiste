#!/usr/bin/env bats
# The git config of the agent-sandbox is the user's: what they set with git config survives the recreation of the
# agent-sandbox (the git-config volume). The host key and the machine-id are kept too. No SSH key is configured for the
# commits here: the git identity is only the seeds of .env, used while the git config has no value.

load '../lib/common'

@test "avant la recréation : l'agent-sandbox tourne, et l'utilisateur règle sa config git" {
  sandbox_running
  sandbox_exec ssh-keygen -lf /etc/ssh/keys/ssh_host_ed25519_key.pub >"$BATS_FILE_TMPDIR/hostkey.before"
  sandbox_exec cat /etc/machine-id >"$BATS_FILE_TMPDIR/machine-id.before"
  run ssh_sandbox 'git config --global user.name "Ana Test" && git config --global alias.st status && git config --global --get alias.st'
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | tail -n 1)" = status ]
}

@test "les graines du .env ne remplacent pas une valeur déjà posée par l'utilisateur" {
  run ssh_sandbox 'git config --global --get user.name'
  [ "$output" = "Ana Test" ]
}

@test "après la recréation : la config git de l'utilisateur et l'identité de l'hôte sont les mêmes" {
  run compose up -d --force-recreate agent-sandbox
  [ "$status" -eq 0 ]
  wait_until 240 sandbox_healthy
  run ssh_sandbox 'git config --global --get user.name'
  [ "$output" = "Ana Test" ]
  run ssh_sandbox 'git config --global --get alias.st'
  [ "$output" = status ]
  sandbox_exec ssh-keygen -lf /etc/ssh/keys/ssh_host_ed25519_key.pub | diff - "$BATS_FILE_TMPDIR/hostkey.before"
  sandbox_exec cat /etc/machine-id | diff - "$BATS_FILE_TMPDIR/machine-id.before"
}

@test "aucune clé de signature n'est configurée : un commit fait dans l'agent-sandbox n'est pas signé" {
  run ssh_sandbox 'set -e; d=~/work/sig-off; rm -rf "$d"; mkdir -p "$d"; cd "$d"; git init -q; git commit -q --allow-empty -m off; git cat-file -p HEAD | grep -c "^gpgsig" || true'
  [ "$status" -eq 0 ]
  [ "$output" = 0 ]
}
