#!/usr/bin/env bats
# The registries the agent-sandbox reads through zot: the list in config.json and the zot config it generates, the refusal of a
# wildcard, zot itself on the compose network, and the tokens kept out of the agent-sandbox.

load '../lib/common'

@test "registry add : un préfixe entre dans la config et dans zot ; un joker est refusé" {
  run la-boiste registry add 'ghcr.io/*'
  [ "$status" -ne 0 ]
  [[ "$output" == *"joker"* ]]
  run bash -c "printf '%s' 'ghp_E2E_070' | \"\$E2E_BOISTE\" registry add ghcr.io/e2e/app --creds static"
  [ "$status" -eq 0 ]
  run la-boiste registry add example.invalid/team
  [ "$status" -eq 0 ]
  jq -e '.registries[] | select(.host == "ghcr.io") | .prefixes | index("e2e/app")' "$BOISTE_CONFIG"
  grep -q 'e2e/app' "$BOISTE_ZOT_DIR/config.json"
}

@test "registry list affiche chaque préfixe avec son mode d'accès" {
  run la-boiste registry list
  [ "$status" -eq 0 ]
  [[ "$output" == *"ghcr.io/e2e/app"*"token static"* ]]
  [[ "$output" == *"example.invalid/team"*"anonyme"* ]]
}

@test "registry remove retire le préfixe de la liste et de la config de zot" {
  run la-boiste registry remove example.invalid/team
  [ "$status" -eq 0 ]
  run la-boiste registry list
  [[ "$output" != *"example.invalid/team"* ]]
  ! grep -q 'example.invalid' "$BOISTE_ZOT_DIR/config.json"
}

@test "registry add et remove font recréer le registre par le superviseur" {
  ensure_sandbox_up
  before=$(compose ps -aq registry)
  run la-boiste registry add example.invalid/team
  [ "$status" -eq 0 ]
  [ "$before" != "$(compose ps -aq registry)" ]
  registry_running=$(docker inspect -f '{{.State.Running}}' "$(compose ps -aq registry)")
  [ "$registry_running" = true ]
  before=$(compose ps -aq registry)
  run la-boiste registry remove example.invalid/team
  [ "$status" -eq 0 ]
  [ "$before" != "$(compose ps -aq registry)" ]
}

@test "zot répond dans l'agent-sandbox sur registry:5000, et ne publie aucun port" {
  compose up -d --wait registry
  ensure_sandbox_up
  run sandbox_exec curl -fsS http://registry:5000/v2/
  [ "$status" -eq 0 ]
  [[ "$output" == *"{}"* ]]
  [ -z "$(compose port registry 5000)" ]
}

@test "les tokens ne sont montés que dans registry : l'agent-sandbox ne les voit pas" {
  agent_mounts=$(mounts_of "$(sandbox_id)")
  ! grep -qF "$BOISTE_ZOT_DIR" <<<"$agent_mounts"
  ! grep -qF "$BOISTE_CREDS_DIR" <<<"$agent_mounts"
  reg_mounts=$(docker inspect -f '{{range .Mounts}}{{.Source}} {{.RW}}{{"\n"}}{{end}}' "$(compose ps -aq registry)")
  grep -qF "$BOISTE_ZOT_DIR false" <<<"$reg_mounts"
  run sandbox_exec test -e /etc/zot
  [ "$status" -ne 0 ]
}
