#!/usr/bin/env bats
# sshd refuses what it must refuse: a key that is not certified, a certificate of another CA, an expired one, a password.
# Each refusal is a failed authentication, and sshd penalises the source that makes them: the connections after these tests
# from the same host are dropped for a while. So this spec runs at the end of the suite, after every spec that logs in.

load '../lib/common'

@test "une clé non certifiée est refusée : sshd n'accepte que les certificats de la CA" {
  plain="$BATS_TEST_TMPDIR/plain"
  ssh-keygen -q -t ed25519 -N '' -f "$plain"
  run ssh -F /dev/null -p "$BOISTE_SSH_PORT" -i "$plain" -o IdentitiesOnly=yes -o IdentityAgent=none \
    -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o BatchMode=yes agent@127.0.0.1 true
  [ "$status" -ne 0 ]
  [[ "$output" == *"Permission denied"* ]]
}

@test "un certificat signé par une autre CA est refusé" {
  other="$BATS_TEST_TMPDIR/other-ca"
  ssh-keygen -q -t ed25519 -N '' -f "$other"
  cp "$E2E_SIGN_PUB" "$BATS_TEST_TMPDIR/other.pub"
  ssh-keygen -q -s "$other" -I e2e-other -n agent -V +10m -O clear -O permit-pty "$BATS_TEST_TMPDIR/other.pub"
  run ssh_probe_direct "$BATS_TEST_TMPDIR/other-cert.pub"
  [ "$status" -ne 0 ]
  [[ "$output" == *"Permission denied"* ]]
}

@test "un certificat expiré est refusé par sshd" {
  ssh_cert_sign '-20m:-10m'
  run ssh_probe_direct "$BATS_TEST_TMPDIR/probe-cert.pub"
  [ "$status" -ne 0 ]
  [[ "$output" == *"Permission denied"* ]]
}

@test "sshd refuse une connexion par mot de passe" {
  run sshd_probe
  [ "$status" -ne 0 ]
  [[ "$output" == *"Permission denied"* ]]
}
