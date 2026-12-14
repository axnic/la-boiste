#!/usr/bin/env bats
# mise run upgrade: the build task recompiles the two binaries with go (go build), then la-boiste up --upgrade rebuilds the images
# with --pull, the agent-sandbox starts again, and its profile is back. up --upgrade itself compiles nothing. go is the owner's,
# on the PATH of the run (run.sh). The pulls need the network, as the rest of the suite does.

load '../lib/common'

@test "mise run upgrade recompile les binaires, reconstruit l'image, relance l'agent-sandbox, et remet le profil géré" {
  # The binaries are not deleted: la-boiste runs them. The marker tells rebuilt binaries from the ones that were there before.
  # The build skips the binaries when no Go source changed: touch one, so that the rebuild is what the test checks.
  touch "$E2E_REPO/cmd/la-boiste/main.go" "$E2E_REPO/cmd/la-boiste-agent/main.go"
  touch "$BATS_TEST_TMPDIR/avant"
  run mise_task upgrade
  [ "$status" -eq 0 ]
  for b in la-boiste la-boiste-agent; do
    [ -x "$E2E_REPO/bin/$b" ]
    [ -n "$(find "$E2E_REPO/bin/$b" -newer "$BATS_TEST_TMPDIR/avant")" ]
  done
  wait_until 240 sandbox_healthy
  [ "$(sandbox_exec cat /etc/claude-code/CLAUDE.md)" = "$(cat "$E2E_REPO/images/agent-sandbox/fs/usr/share/boiste/profile/CLAUDE.md")" ]
}
