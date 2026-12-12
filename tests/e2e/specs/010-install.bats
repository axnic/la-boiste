#!/usr/bin/env bats
# From zero: the install tasks (mise run install) write into the isolated HOME and the copy of the repo, never the live ones.
# The git identity comes from the run's GIT_USER_* variables: a task without a terminal asks nothing.

load '../lib/common'

@test "mise run install crée les dossiers de l'état et la config MCP" {
  run mise_task install
  [ "$status" -eq 0 ]
  [ -d "$BOISTE_STATE/share" ]
  [ -d "$BOISTE_STATE/vmcp" ]
  [ -f "$BOISTE_MCP_CONFIG" ]
}

@test "mise run install met le dossier vMCP en 0700 et le mcp.json vide en 0600" {
  has_mode "$BOISTE_STATE/vmcp" 700
  has_mode "$BOISTE_MCP_CONFIG" 600
  [ "$(jq -c '.mcpServers' "$BOISTE_MCP_CONFIG")" = '{}' ]
}

@test "mise run install crée la CA gRPC dans run/pki, clé en 0600 et dossier en 0700" {
  has_mode "$BOISTE_STATE/run/pki" 700
  has_mode "$BOISTE_STATE/run/pki/ca.key" 600
  [ -f "$BOISTE_STATE/run/pki/ca.crt" ]
}

@test "mise run install crée la CA SSH et le certificat de l'utilisateur" {
  has_mode "$BOISTE_STATE/secrets/ssh-ca" 600
  [ -f "$BOISTE_STATE/ssh/ca.pub" ]
  [ -f "$BOISTE_STATE/ssh/boiste" ]
  [ -f "$BOISTE_STATE/ssh/boiste-cert.pub" ]
}

@test "mise run install écrit le bloc ssh, dans le HOME isolé" {
  [ -f "$HOME/.ssh/config.d/boiste" ]
  grep -qF "ProxyCommand $E2E_REPO/bin/boiste ssh %h %p" "$HOME/.ssh/config.d/boiste"
}

@test "mise run install relancé garde la CA et écrit le même bloc" {
  ca_before=$(shasum -a 256 "$BOISTE_STATE/secrets/ssh-ca" | cut -d' ' -f1)
  block_before=$(shasum -a 256 "$HOME/.ssh/config.d/boiste" | cut -d' ' -f1)
  run mise_task install
  [ "$status" -eq 0 ]
  [ "$ca_before" = "$(shasum -a 256 "$BOISTE_STATE/secrets/ssh-ca" | cut -d' ' -f1)" ]
  [ "$block_before" = "$(shasum -a 256 "$HOME/.ssh/config.d/boiste" | cut -d' ' -f1)" ]
}

@test "mise run install relancé garde un certificat valable plus de 30 jours" {
  cert_before=$(shasum -a 256 "$BOISTE_STATE/ssh/boiste-cert.pub" | cut -d' ' -f1)
  run mise_task install
  [ "$status" -eq 0 ]
  [ "$cert_before" = "$(shasum -a 256 "$BOISTE_STATE/ssh/boiste-cert.pub" | cut -d' ' -f1)" ]
}

@test "mise run install renouvelle un certificat qui expire dans moins de 30 jours" {
  ssh-keygen -q -s "$BOISTE_STATE/secrets/ssh-ca" -I e2e-short -n agent -V +10d -O clear -O permit-pty \
    -O permit-agent-forwarding -O permit-port-forwarding "$BOISTE_STATE/ssh/boiste.pub"
  cert_before=$(shasum -a 256 "$BOISTE_STATE/ssh/boiste-cert.pub" | cut -d' ' -f1)
  run mise_task install
  [ "$status" -eq 0 ]
  [ "$cert_before" != "$(shasum -a 256 "$BOISTE_STATE/ssh/boiste-cert.pub" | cut -d' ' -f1)" ]
  end=$(ssh-keygen -L -f "$BOISTE_STATE/ssh/boiste-cert.pub" | sed -n 's/.*Valid: from [^ ]* to \([^ ]*\).*/\1/p')
  [[ "$end" > "$(date -v+300d +%Y-%m-%dT%H:%M:%S)" ]]
}

@test "ssh:config écrase le bloc boiste sans condition, sans copie .bak" {
  block="$HOME/.ssh/config.d/boiste"
  printf 'Host etranger\n  HostName x\n' >"$block"
  run mise_task ssh:config
  [ "$status" -eq 0 ]
  ! grep -qF 'Host etranger' "$block"
  grep -qF "ProxyCommand $E2E_REPO/bin/boiste ssh %h %p" "$block"
  [ ! -e "$block.bak" ]
}

@test "ssh:config ajoute Include config.d/* en tête de ~/.ssh/config, une seule fois" {
  printf 'Host perso\n  HostName p\n' >"$HOME/.ssh/config"
  run mise_task ssh:config
  [ "$status" -eq 0 ]
  [ "$(head -n 1 "$HOME/.ssh/config")" = 'Include config.d/*' ]
  grep -qF 'Host perso' "$HOME/.ssh/config"
  run mise_task ssh:config
  [ "$(grep -c '^Include config.d' "$HOME/.ssh/config")" -eq 1 ]
}
