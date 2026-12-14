#!/usr/bin/env bats
# The tokens zot uses to read the registries. registry add --creds static takes a PAT on stdin for a prefix; registry refresh
# asks gcloud for the gcr tokens; registry status shows what is there. A token goes to a 0600 file and is never printed.
# gcloud is the fixture fixtures/gcloud-fake, not the owner's: GCLOUD_BIN points at it.

load '../lib/common'

export GCLOUD_BIN="$E2E_REPO/tests/e2e/fixtures/gcloud-fake"

@test "registry add n'accepte pas de token en argument, et le module gh est refusé hors ghcr.io" {
  run la-boiste registry add ghcr.io/e2e/argument --creds static 'ghp_E2E_ARG'
  [ "$status" -ne 0 ]
  ! grep -rq -- 'ghp_E2E_ARG' "$BOISTE_CREDS_DIR" "$BOISTE_ZOT_DIR" 2>/dev/null
  run la-boiste registry add example.org/e2e/gh --creds gh
  [ "$status" -ne 0 ]
  [[ "$output" == *"gh"* ]]
  run la-boiste registry list
  [[ "$output" != *"ghcr.io/e2e/argument"* ]]
}

@test "registry add --creds static : le token lu sur stdin est rangé en 0600 hors du dépôt, et n'est jamais affiché" {
  token="ghp_E2E_$(date +%s)"
  # A host keeps the token it has: this host is new, so its token is read on stdin.
  run bash -c "printf '%s' '$token' | \"\$E2E_BOISTE\" registry add static-a.example.invalid/e2e --creds static"
  [ "$status" -eq 0 ]
  [[ "$output" != *"$token"* ]]
  stored=$(grep -rl -- "$token" "$BOISTE_CREDS_DIR" "$BOISTE_ZOT_DIR" 2>/dev/null | head -1)
  [ -n "$stored" ]
  has_mode "$stored" 600
  ! grep -rq -- "$token" "$E2E_REPO"
}

@test "registry add --creds static : un jeton vide n'écrit rien et sort en erreur" {
  stored=$(grep -rl -- 'ghp_E2E_' "$BOISTE_CREDS_DIR" "$BOISTE_ZOT_DIR" 2>/dev/null | head -1)
  [ -n "$stored" ]
  before=$(files_sum "$stored")
  # Another new host: the empty token is read, not skipped because the host already has one.
  run bash -c "printf '' | \"\$E2E_BOISTE\" registry add static-b.example.invalid/e2e --creds static"
  [ "$status" -ne 0 ]
  [[ "$output" == *"token vide"* ]]
  [ "$before" = "$(files_sum "$stored")" ]
}

@test "registry status : module, santé et date par hôte, jamais la valeur" {
  run la-boiste registry status
  [ "$status" -eq 0 ]
  [[ "$output" == *"ghcr.io"*"static"* ]]
  [[ "$output" != *"ghp_E2E_"* ]]
}

@test "registry refresh <hôte> écrit le token de gcloud (factice), sans l'afficher" {
  run la-boiste registry add europe-west9-docker.pkg.dev/e2e/depot
  [ "$status" -eq 0 ]
  token="ya29.E2E-A-$(date +%s)"
  run bash -c "FAKE_GCLOUD_TOKEN='$token' \"\$E2E_BOISTE\" registry refresh europe-west9-docker.pkg.dev"
  [ "$status" -eq 0 ]
  [[ "$output" == *"europe-west9-docker.pkg.dev"*"écrit"* ]]
  [[ "$output" != *"$token"* ]]
  grep -q -- "$token" "$BOISTE_ZOT_DIR/credentials.json"
  has_mode "$BOISTE_ZOT_DIR/credentials.json" 600
}

@test "registry refresh sans argument rafraîchit tous les hôtes, sans afficher le token" {
  token="ya29.E2E-ALL-$(date +%s)"
  run bash -c "FAKE_GCLOUD_TOKEN='$token' \"\$E2E_BOISTE\" registry refresh"
  [ "$status" -eq 0 ]
  [[ "$output" != *"$token"* ]]
  grep -q -- "$token" "$BOISTE_ZOT_DIR/credentials.json"
}

@test "un refresh qui échoue garde l'ancien token et sort en erreur" {
  tokenA="ya29.E2E-KEEP-$(date +%s)"
  run bash -c "FAKE_GCLOUD_TOKEN='$tokenA' \"\$E2E_BOISTE\" registry refresh europe-west9-docker.pkg.dev"
  [ "$status" -eq 0 ]
  tokenB="ya29.E2E-LOST-$(date +%s)"
  run bash -c "FAKE_GCLOUD_FAIL=1 FAKE_GCLOUD_TOKEN='$tokenB' \"\$E2E_BOISTE\" registry refresh europe-west9-docker.pkg.dev"
  [ "$status" -ne 0 ]
  [[ "$output" == *"token précédent gardé"* ]]
  grep -q -- "$tokenA" "$BOISTE_ZOT_DIR/credentials.json"
  ! grep -q -- "$tokenB" "$BOISTE_ZOT_DIR/credentials.json"
}

@test "registry refresh refuse un hôte non déclaré, et gh (qui n'est pas un module)" {
  run la-boiste registry refresh evil.example
  [ "$status" -ne 0 ]
  [[ "$output" == *"Hôte non déclaré"* ]]
  run la-boiste registry refresh gh
  [ "$status" -ne 0 ]
  [[ "$output" == *"gh"* ]]
}
