#!/usr/bin/env bats
# The ssh path a client takes: the alias boiste, its ProxyCommand (wake), and the owner's key with its long-lived certificate,
# which install makes on the host from the CA of the host. The CA's private key never reaches a container: the agent-sandbox
# holds its public half only, and sshd trusts that half. No authorized_keys, no plain key.

load '../lib/common'

@test "ssh la-boiste ouvre une session dans l'agent-sandbox avec le certificat de l'hôte" {
  run ssh_sandbox 'echo box-ok'
  [ "$status" -eq 0 ]
  [[ "$output" == *box-ok* ]]
}

@test "le bloc ssh nomme la clé et le certificat de l'état, transmet l'agent ssh (ForwardAgent yes), sans IdentityAgent none ni Match exec" {
  block="$HOME/.ssh/config.d/la-boiste"
  grep -qF "IdentityFile $BOISTE_STATE/ssh/boiste" "$block"
  grep -qF "CertificateFile $BOISTE_STATE/ssh/boiste-cert.pub" "$block"
  # IdentityAgent none would disable the forwarding too (ssh_config(5)): the agent is kept, and only the key file authenticates.
  grep -qF "ForwardAgent yes" "$block"
  ! grep -qE 'IdentityAgent|Match exec' "$block"
}

@test "sshd fait confiance à la CA de l'hôte et n'a plus de authorized_keys" {
  run sandbox_exec sh -c "sshd -T 2>/dev/null"
  [ "$status" -eq 0 ]
  [[ "$output" == *"trustedusercakeys /etc/ssh/boiste-ca.pub"* ]]
  [[ "$output" == *"authorizedkeysfile none"* ]]
}

@test "la clé privée de la CA ne monte dans aucun conteneur : l'agent-sandbox ne reçoit que la moitié publique" {
  for svc in agent-sandbox vmcp registry buildkit guard; do
    run mounts_of "$(compose ps -aq "$svc")"
    [[ "$output" != *secrets/ssh-ca* ]]
  done

  run mounts_of "$(sandbox_id)"
  [[ "$output" == *"/ssh/ca.pub"* ]]
}

@test "ca.key n'est lisible ni par l'agent ni par sa copie : seul le serveur (la-boiste-agent) la lit" {
  # The key is mounted alone, on a root-only directory; the agent cannot list, open or find it.
  run sandbox_agent cat /etc/boiste/private/ca.key
  [ "$status" -ne 0 ]
  run sandbox_agent ls /etc/boiste/private
  [ "$status" -ne 0 ]
  run sandbox_agent cat /run/boiste-agent/ca.key
  [ "$status" -ne 0 ]

  # The server's copy is owned by its user, 0600, and that user reads it.
  run sandbox_exec stat -c '%U %a' /run/boiste-agent/ca.key
  [ "$output" = "la-boiste-agent 600" ]
  run docker exec -u la-boiste-agent "$(sandbox_id)" cat /run/boiste-agent/ca.key
  [ "$status" -eq 0 ]

  # No other copy of the key anywhere in the container (root's view).
  run sandbox_exec sh -c 'find / -name ca.key -not -path "/proc/*" 2>/dev/null | sort'
  [ "$output" = "$(printf '%s\n%s' /etc/boiste/private/ca.key /run/boiste-agent/ca.key)" ]
}

@test "la CA et la clé de l'utilisateur sont en 0600, le dossier de la CA en 0700" {
  has_mode "$BOISTE_STATE/secrets/ssh-ca" 600
  has_mode "$BOISTE_STATE/secrets" 700
  has_mode "$BOISTE_STATE/ssh/boiste" 600
}

@test "la-boiste ssh refuse un certificat de moins de 30 jours et demande le renouvellement" {
  ssh-keygen -q -s "$BOISTE_STATE/secrets/ssh-ca" -I e2e-short -n agent -V +10d -O clear -O permit-pty \
    -O permit-agent-forwarding -O permit-port-forwarding "$BOISTE_STATE/ssh/boiste.pub"
  run la-boiste ssh 127.0.0.1 "$BOISTE_SSH_PORT"
  [ "$status" -ne 0 ]
  [[ "$output" == *"ssh:certificate:renew"* ]]

  # The owner's certificate is back to a full year.
  run mise_task ssh:certificate:renew
  [ "$status" -eq 0 ]
}

@test "ssh:certificate:renew signe un nouveau certificat avec la même clé utilisateur" {
  before=$(shasum -a 256 "$BOISTE_STATE/ssh/boiste" | cut -d' ' -f1)
  run mise_task ssh:certificate:renew
  [ "$status" -eq 0 ]
  [ "$before" = "$(shasum -a 256 "$BOISTE_STATE/ssh/boiste" | cut -d' ' -f1)" ]
  run ssh-keygen -L -f "$BOISTE_STATE/ssh/boiste-cert.pub"
  [[ "$output" == *"permit-port-forwarding"* ]]
}

@test "la session entre en utilisateur agent, avec l'agent ssh transmis" {
  run ssh_sandbox 'id -un'
  [ "$status" -eq 0 ]
  [ "$output" = agent ]
  run ssh_sandbox 'ssh-add -L | wc -l'
  [ "$status" -eq 0 ]
  [ "$(echo "$output" | tr -d ' ')" -gt 0 ]
}

@test "l'agent-sandbox lance la-boiste-agent motd sans erreur" {
  run ssh_sandbox 'BOISTE_LANG=fr la-boiste-agent motd'
  [ "$status" -eq 0 ]
}
