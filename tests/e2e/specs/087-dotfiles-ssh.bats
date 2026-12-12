#!/usr/bin/env bats
# Private dotfiles over ssh: the image build clones DOTFILES_REPO through the host's ssh agent (compose build.ssh, the Dockerfile's
# ssh mount). The test repo is E2E_DOTFILES_SSH_REPO, a private repo the test agent can read; its mise.toml deploys a marker file
# through [dotfiles]. Not run here: it needs Docker, a reachable private repo and SSH_AUTH_SOCK with its key loaded.

load '../lib/common'

setup() {
  [ -n "${E2E_DOTFILES_SSH_REPO:-}" ] || skip "E2E_DOTFILES_SSH_REPO n'est pas défini (dépôt privé de test en ssh)"
  [ -n "${SSH_AUTH_SOCK:-}" ] || skip "SSH_AUTH_SOCK absent : pas d'agent ssh à transmettre au build"
}

@test "le build importe un dépôt privé en ssh par l'agent ssh transmis, sans clé dans l'image" {
  stamp="e2e-$(date +%s)"
  run env DOTFILES_REPO="$E2E_DOTFILES_SSH_REPO" DOTFILES_STAMP="$stamp" \
    docker compose -p "$E2E_PROJECT" -f "$E2E_REPO/compose.yaml" build agent-sandbox
  [ "$status" -eq 0 ]

  # the marker of the test repo is in the agent's home
  run compose run --rm --no-deps --entrypoint sh agent-sandbox -c 'test -e /home/agent/.e2e-dotfiles-marker'
  [ "$status" -eq 0 ]

  # no private key was copied into the image
  run compose run --rm --no-deps --entrypoint sh agent-sandbox -c 'ls /home/agent/.ssh/id_* /root/.ssh/id_* 2>/dev/null'
  [ -z "$output" ]
}

@test "sans agent ssh transmis, le build d'un dépôt ssh échoue et ne livre rien de partiel" {
  run env -u SSH_AUTH_SOCK DOTFILES_REPO="$E2E_DOTFILES_SSH_REPO" DOTFILES_STAMP="nossh-$(date +%s)" \
    docker compose -p "$E2E_PROJECT" -f "$E2E_REPO/compose.yaml" build agent-sandbox
  [ "$status" -ne 0 ]
}
