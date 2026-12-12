#!/usr/bin/env bats
# Commit signing and the identity of the agent-sandbox. Without GIT_SIGNING_KEY nothing is signed. With it, a commit made in the
# agent-sandbox is signed with the forwarded agent and verifies. Recreating the agent-sandbox keeps its host key and its machine-id.
# The key is the public half of the test agent's key, as the owner's key is the public half of theirs. The login itself goes
# through the owner's certificate (ssh_sandbox): what is checked here is the signing of commits, not the login.

load '../lib/common'

# signing_identity KEY: the signing key goes to the .env of the copy, as `mise run git:identity` writes it from the environment,
# with the name and email already there. The supervisor that runs compose was started earlier, so it reads the .env, not the
# environment of this test. An empty KEY keeps the line (set_env skips empty values): signing_off removes it.
signing_identity() {
  (
    set -a
    . "$E2E_REPO/.env"
    set +a
    GIT_SIGNING_KEY="$1" mise_task git:identity
  )
}

signing_off() {
  sed -i.bak '/^GIT_SIGNING_KEY=/d' "$E2E_REPO/.env" && rm -f "$E2E_REPO/.env.bak"
}

@test "avant la recréation : la clé d'hôte et le machine-id de l'agent-sandbox sont relevés" {
  sandbox_running
  sandbox_exec ssh-keygen -lf /etc/ssh/keys/ssh_host_ed25519_key.pub >"$BATS_FILE_TMPDIR/hostkey.before"
  sandbox_exec cat /etc/machine-id >"$BATS_FILE_TMPDIR/machine-id.before"
  [ -s "$BATS_FILE_TMPDIR/hostkey.before" ]
  [ -s "$BATS_FILE_TMPDIR/machine-id.before" ]
}

@test "sans GIT_SIGNING_KEY, un commit fait dans l'agent-sandbox n'est pas signé" {
  run ssh_sandbox 'set -e; d=~/work/sig-off; rm -rf "$d"; mkdir -p "$d"; cd "$d"; git init -q; git commit -q --allow-empty -m off; git cat-file -p HEAD | grep -c "^gpgsig" || true'
  [ "$status" -eq 0 ]
  [ "$output" = 0 ]
}

@test "avec GIT_SIGNING_KEY, un commit fait dans l'agent-sandbox est signé par l'agent transmis, et se vérifie" {
  signing_identity "$(cat "$E2E_SIGN_PUB")"
  run boiste up
  [ "$status" -eq 0 ]
  wait_until 240 sandbox_healthy
  run ssh_sandbox 'git config --global user.email'
  [ -n "$output" ]
  run ssh_sandbox 'git config --global --get commit.gpgsign'
  [ "$output" = true ]
  run ssh_sandbox 'set -e; d=~/work/sig-on; rm -rf "$d"; mkdir -p "$d"; cd "$d"; git init -q; git commit -q --allow-empty -m on; git cat-file -p HEAD | grep -q "^gpgsig"; git verify-commit HEAD 2>&1'
  [ "$status" -eq 0 ]
}

@test "après la recréation : la clé d'hôte et le machine-id sont les mêmes" {
  sandbox_exec ssh-keygen -lf /etc/ssh/keys/ssh_host_ed25519_key.pub | diff - "$BATS_FILE_TMPDIR/hostkey.before"
  sandbox_exec cat /etc/machine-id | diff - "$BATS_FILE_TMPDIR/machine-id.before"
}

@test "retour à la configuration de base : l'agent-sandbox est recréée sans clé de signature" {
  signing_off
  run boiste up
  [ "$status" -eq 0 ]
  wait_until 240 sandbox_healthy
  run ssh_sandbox 'set -e; d=~/work/sig-back; rm -rf "$d"; mkdir -p "$d"; cd "$d"; git init -q; git commit -q --allow-empty -m back; git cat-file -p HEAD | grep -c "^gpgsig" || true'
  [ "$output" = 0 ]
}
