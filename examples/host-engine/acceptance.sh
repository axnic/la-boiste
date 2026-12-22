#!/bin/sh
# Real MicroVM check of the registry proxy, the relays and the stop sequence.
# Usage: examples/host-engine/acceptance.sh   (builds nothing: run `mise run build` first)
set -u
cd "$(dirname "$0")"
L=../../bin/la-boiste
export HOST_FAKE_PW=fake-registry-password
D=${XDG_RUNTIME_DIR:-$HOME/.local/state}/la-boiste/host-eng
fail=0
ok() { if [ "$1" = 0 ]; then echo "PASS $2"; else echo "FAIL $2"; fail=1; fi; }
cleanup() { $L remove >/dev/null 2>&1; msb volume rm host-eng_docker >/dev/null 2>&1; }
trap cleanup EXIT
# start refuses to run without the ids of the items to validate. It prints
# them as --allow-<id> flags: run it again with them, as a user who validated.
start() {
	ids=$($L start </dev/null 2>&1 | grep -o -- '--allow-[0-9a-f]\{8,\}' | sort -u | tr '\n' ' ')
	# shellcheck disable=SC2086
	$L start $ids </dev/null >/dev/null
}

start || { echo "FAIL start"; exit 1; }

# 1. the engine pulls through the proxy; a push outside the globs is refused
$L ssh -- sh -c 'docker pull alpine >/dev/null 2>&1 && docker run --rm alpine true'; ok $? "pull through the proxy"
$L ssh -- sh -c 'docker tag alpine registry.example.invalid/other/app:1; docker push registry.example.invalid/other/app:1 2>&1' | grep -q "matches no push glob"; ok $? "push outside the globs refused"
$L ssh -- sh -c 'docker tag alpine nobody/nothing:1; docker push nobody/nothing:1 2>&1' | grep -q "not configured"; ok $? "push to an undeclared registry refused"
grep -q "$(cat $D/token)\|$HOST_FAKE_PW" $D/daemon.log $D/frozen.json; [ $? = 1 ]; ok $? "token and password absent from log and frozen copy"

# 3. kill -9 the daemon: ssh brings it back, the relay works
kill -9 "$(cat $D/ready)"; sleep 1
$L ssh -- sh -c 'docker pull busybox >/dev/null 2>&1'; ok $? "pull after kill -9 of the daemon"

# 4. stop: a process of uid 1000 that ignores TERM is killed and named; the disk volume survives
$L ssh -- sh -c 'adduser -D -u 1000 agent; touch /var/lib/docker/SURVIVES; printf "trap \"\" TERM\nwhile :; do sleep 1; done\n" > /tmp/ign.sh; setsid su agent -s /bin/sh -c "/bin/sh /tmp/ign.sh" >/dev/null 2>&1 </dev/null &'
$L stop 2>&1 | tee /tmp/host-stop.log; ok $? "stop with a TERM-ignoring agent process"
grep -q "killed after TERM timeout: sh" $D/daemon.log; ok $? "the killed process is named in the log"
start; $L ssh -- sh -c 'test -f /var/lib/docker/SURVIVES && docker images -q alpine | grep -q .'; ok $? "start again: disk volume survives"
# 4b. a process that survives: dockerd stopped (never killed) -> non-zero, names it
$L ssh -- sh -c 'kill -STOP $(pidof dockerd)'
out=$($L stop 2>&1); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q dockerd; ok $? "surviving dockerd: exit $rc, $out"
exit $fail
