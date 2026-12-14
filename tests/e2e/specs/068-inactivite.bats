#!/usr/bin/env bats
# The idle stop: an ssh session keeps the agent-sandbox up past the idle limit. Once it ends and nothing else is active, the
# supervisor stops agent-sandbox and vMCP and leaves. The limit is one minute here: BOISTE_IDLE_MINUTES is set on the supervisor alone.
# A relayed port keeps the agent-sandbox up while it is open, and it goes with the supervisor.

load '../lib/common'

# Each test runs in its own shell: the limit is set for the whole file, so a supervisor that a later test starts (ssh starts
# one on demand) gets it too. Without it, that supervisor idles 30 min.
export BOISTE_IDLE_MINUTES=1

@test "le superviseur repart avec BOISTE_IDLE_MINUTES=1, l'agent-sandbox étant debout, et un listener de l'agent-sandbox est relayé" {
  stop_supervisor
  ensure_sandbox_up
  run la-boiste wake
  [ "$status" -eq 0 ]
  supervisor_up
  host_port_free 47006
  box_listen 47006
  wait_until 15 host_reaches 47006
}

@test "une session ssh ouverte garde l'agent-sandbox debout au-delà de la limite d'une minute" {
  ssh_sandbox 'sleep 80' >/dev/null 2>&1 </dev/null &
  session=$!
  sleep 80
  local up=0
  sandbox_running || up=1
  kill "$session" 2>/dev/null || true
  wait "$session" 2>/dev/null || true
  [ "$up" -eq 0 ]
}

@test "sans session, l'agent-sandbox s'arrête : agent-sandbox et vMCP arrêtés, le superviseur sort et le journal le dit" {
  log="$BOISTE_STATE/supervisor.log"
  before=$(wc -l <"$log")
  # The ssh master of the client keeps the session open for ControlPersist (10 min, written by ssh:config) after the last ssh
  # command. Closing it here is what the client does when it is done: the idle clock then starts at once.
  # A relayed port keeps the agent-sandbox up while it is open: the listener of the first test goes first.
  box_unlisten 47006
  wait_until 30 host_port_free 47006
  ssh -F "$HOME/.ssh/config" -O exit la-boiste >/dev/null 2>&1 || true
  wait_until 120 sandbox_stopped
  wait_until 30 supervisor_stopped
  grep -q 'inactivité : pas de session depuis 1 min, agent-sandbox arrêté' "$log"
  vmcp_stopped
  # The relay goes with the supervisor: the host port is freed, the socket disappears, and this output logs no relay-closing error.
  wait_until 15 host_port_free 47006
  [ ! -e "$BOISTE_STATE/supervisor.sock" ]
  tail -n +$((before + 1)) "$log" | grep -q 'relais fermé'
  [ -z "$(tail -n +$((before + 1)) "$log" | grep 'relais : fermeture')" ]
}

# The listener on 47006 dies with the agent-sandbox. If it survives (a failure mid-spec), it is stopped here.
teardown_file() {
  box_unlisten 47006
}
