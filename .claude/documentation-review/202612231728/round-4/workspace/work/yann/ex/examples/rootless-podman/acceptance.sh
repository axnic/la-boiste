#!/bin/sh
# Real MicroVM check of rootless Podman behind the registry proxy.
# Usage: examples/rootless-podman/acceptance.sh   (run `mise run build` first)
set -u
cd "$(dirname "$0")"
L=../../bin/la-boiste
fail=0
ok() { if [ "$1" = 0 ]; then echo "PASS $2"; else echo "FAIL $2"; fail=1; fi; }
cleanup() { $L stop >/dev/null 2>&1; $L remove >/dev/null 2>&1; msb volume rm rl-podman_containers >/dev/null 2>&1; }
trap cleanup EXIT
# start refuses to run without the ids of the items to validate. It prints
# them as --allow-<id> flags: run it again with them, as a user who validated.
start() {
	ids=$($L start </dev/null 2>&1 | grep -o -- '--allow-[0-9a-f]\{8,\}' | sort -u | tr '\n' ' ')
	# shellcheck disable=SC2086
	$L start $ids </dev/null >/dev/null
}

start || { echo "FAIL start"; exit 1; }

$L ssh -- sh -c 'id -un' | grep -qx agent; ok $? "the shell is the agent user, not root"
$L ssh -- sh -c "podman info 2>/dev/null" | grep -q 'rootless: true'; ok $? "podman info: rootless: true"
$L ssh -- sh -c 'podman pull docker.io/library/alpine >/dev/null 2>&1 && podman run --rm alpine echo hello-from-podman' | grep -qx hello-from-podman; ok $? "pull through the proxy, run rootless"
$L ssh -- sh -c 'podman pull quay.io/libpod/alpine:latest >/dev/null 2>&1'; ok $? "pull from another public registry (the proxy is open)"
# a push to a registry that is not declared must fail, and nothing is written
$L ssh -- sh -c 'podman tag alpine docker.io/nobody/nothing:1 && podman push docker.io/nobody/nothing:1' >/dev/null 2>&1; [ $? != 0 ]; ok $? "push to an undeclared registry refused"
# plain HTTP to a registry does not go through the proxy
$L ssh -- sh -c 'podman pull 127.0.0.1:5000/x' 2>&1 | grep -q 'HTTP response to HTTPS client'; ok $? "no plain-HTTP registry"
exit $fail
