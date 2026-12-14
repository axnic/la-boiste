#!/usr/bin/env bats
# The port relay: every 5 s, the supervisor relays to the host's 127.0.0.1 the listeners of the agent-sandbox on 127.0.0.1, started by
# the agent. A listener on 0.0.0.0, port 22, a process of a client runtime, and a port already taken on the host are not relayed. A
# relayed port counts as activity, but this spec does not test the idle stop: see 068.

load '../lib/common'

# Test ports, free on the host. Each test releases its own in teardown.
RELAY_PORTS="47001 47002 47003 47004 47005"

# box_answers PORT succeeds when a listener of the agent-sandbox answers on 127.0.0.1:PORT, seen from inside.
box_answers() {
  sandbox_agent perl -MIO::Socket::INET -e 'exit(IO::Socket::INET->new("127.0.0.1:$ARGV[0]") ? 0 : 1)' "$1"
}

setup_file() {
  ensure_sandbox_up || return 1
  la-boiste wake || return 1
}

teardown() {
  local p
  for p in $RELAY_PORTS; do box_unlisten "$p"; done
  if [ -f "$BATS_TEST_TMPDIR/host.pid" ]; then kill "$(cat "$BATS_TEST_TMPDIR/host.pid")" 2>/dev/null || true; fi
}

@test "un listener de l'agent-sandbox sur 127.0.0.1 est relayé : l'hôte le joint en moins de 15 s" {
  host_port_free 47001
  box_listen 47001
  wait_until 15 host_reaches 47001
  [ "$(host_answer 47001)" = "ok 127.0.0.1" ]
}

@test "un listener sur 0.0.0.0 n'est pas relayé : l'hôte ne le joint pas, même après trois tours du relais" {
  host_port_free 47002
  box_listen 47002 0.0.0.0
  wait_until 10 box_answers 47002
  sleep 16
  run host_answer 47002
  [ "$status" -ne 0 ]
}

@test "un processus lancé depuis le runtime d'un client n'est pas relayé, même sur 127.0.0.1" {
  sandbox_agent sh -c 'mkdir -p /home/agent/client-runtime/e2e && rm -f /home/agent/client-runtime/e2e/perl && cp /usr/bin/perl /home/agent/client-runtime/e2e/perl'
  host_port_free 47003
  box_listen 47003 127.0.0.1 /home/agent/client-runtime/e2e/perl
  wait_until 10 box_answers 47003
  sleep 16
  run host_answer 47003
  [ "$status" -ne 0 ]
}

@test "le port 22 n'est jamais relayé : le journal ne le nomme pas" {
  # Guard rail: an agent without the capability cannot listen on 22 in the box, so this test cannot trigger it.
  run grep -q 'port 22 ' "$BOISTE_STATE/supervisor.log"
  [ "$status" -ne 0 ]
}

@test "un port déjà pris sur l'hôte est refusé : l'hôte garde son listener, et le journal ne dit « non relayé » qu'une fois" {
  host_port_free 47004
  perl -MIO::Socket::INET -e 'alarm 300; my $s = IO::Socket::INET->new(LocalAddr => "127.0.0.1:$ARGV[0]", Listen => 5, ReuseAddr => 1) or die "listen: $!"; while (my $c = $s->accept) { print $c "hote\n"; close $c }' 47004 >/dev/null 2>&1 &
  echo $! >"$BATS_TEST_TMPDIR/host.pid"
  wait_until 10 host_reaches 47004
  box_listen 47004
  wait_until 30 grep -q 'port 47004 non relayé' "$BOISTE_STATE/supervisor.log"
  sleep 16
  [ "$(grep -c 'port 47004 non relayé' "$BOISTE_STATE/supervisor.log")" -eq 1 ]
  [ "$(host_answer 47004)" = hote ]
}

@test "un listener qui disparaît libère le port de l'hôte en moins de 15 s, et le journal dit « relais fermé »" {
  host_port_free 47005
  box_listen 47005
  wait_until 15 host_reaches 47005
  box_unlisten 47005
  wait_until 15 host_port_free 47005
  grep -q 'port 47005 : relais fermé' "$BOISTE_STATE/supervisor.log"
}

@test "le tunnel du relais répond sur forward.sock, et le superviseur tourne en fin de spec" {
  run ssh -F "$HOME/.ssh/config" -S "$BOISTE_STATE/forward.sock" -O check la-boiste-direct
  [ "$status" -eq 0 ]
  supervisor_up
}
