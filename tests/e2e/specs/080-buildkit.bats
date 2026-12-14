#!/usr/bin/env bats
# BuildKit: the agent-sandbox builds through the buildx builder la-boiste (driver remote, tcp://buildkit:1234). It cannot push: it holds
# no registry credentials, and zot answers anonymous requests on the declared repositories for reads only.

load '../lib/common'

@test "le builder la-boiste de l'agent-sandbox pointe sur buildkit:1234" {
  ensure_sandbox_up
  run sandbox_agent docker buildx inspect la-boiste
  [ "$status" -eq 0 ]
  [[ "$output" == *"buildkit:1234"* ]]
}

@test "un build via BuildKit réussit dans l'agent-sandbox, sans push" {
  run ssh_sandbox 'd=~/work/bk; rm -rf "$d"; mkdir -p "$d"; cd "$d"; printf "FROM scratch\nCOPY hello /hello\n" > Dockerfile; echo hi > hello; docker buildx build --builder la-boiste --output type=oci,dest="$d/image.tar" . >"$d/build.log" 2>&1; echo "rc=$?"; test -s "$d/image.tar" && echo tar-ok'
  [[ "$output" == *"rc=0"* ]]
  [[ "$output" == *"tar-ok"* ]]
}

@test "l'agent-sandbox ne peut pas pousser une image vers zot" {
  compose up -d --wait registry
  run ssh_sandbox 'cd ~/work/bk && docker buildx build --builder la-boiste --push --tag registry:5000/e2e/push:1 . >"$PWD/push.log" 2>&1; echo "rc=$?"'
  echo "$output" | grep -q '^rc=[1-9]'
  # The proof is in zot, not in the text of the refusal: a manifest that answers 200 means the image went in.
  run ssh_sandbox 'curl -s -o /dev/null -w "%{http_code}" http://registry:5000/v2/e2e/push/manifests/1'
  [ "$output" != 200 ]
}
