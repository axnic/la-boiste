#!/usr/bin/env bats
# The cold wake: a client's ssh starts the supervisor if needed, which starts a stopped agent-sandbox, opens the session and relays
# the connection. A burst of ssh starts the agent-sandbox once. The agent-sandbox is stopped first, the way it stays after an idle stop.

load '../lib/common'

@test "la-boiste down arrête l'agent-sandbox avant le réveil" {
  run la-boiste down
  [ "$status" -eq 0 ]
  wait_until 120 sandbox_stopped
}

@test "réveil à froid : ssh la-boiste démarre l'agent-sandbox arrêtée et ouvre la session" {
  sandbox_stopped
  run ssh_sandbox 'echo reveil-ok'
  [ "$status" -eq 0 ]
  [[ "$output" == *reveil-ok* ]]
  sandbox_running
  wait_until 240 sandbox_healthy
}

@test "le réveil lance le superviseur : il répond sur sa socket après le premier ssh" {
  [ -S "$BOISTE_STATE/supervisor.sock" ]
  supervisor_up
}

@test "trois ssh simultanés à froid démarrent l'agent-sandbox une seule fois" {
  run la-boiste down
  [ "$status" -eq 0 ]
  wait_until 120 sandbox_stopped
  id=$(sandbox_id)
  t0=$(date +%s)
  pids=()
  for i in 1 2 3; do
    ssh_sandbox "echo burst-$i" >"$BATS_TEST_TMPDIR/burst-$i.out" 2>&1 &
    pids+=("$!")
  done
  rc=0
  for p in "${pids[@]}"; do wait "$p" || rc=1; done
  [ "$rc" -eq 0 ]
  for i in 1 2 3; do
    grep -q "burst-$i" "$BATS_TEST_TMPDIR/burst-$i.out"
  done
  sandbox_running
  [ "$(starts_since "$id" "$t0")" -eq 1 ]
}
