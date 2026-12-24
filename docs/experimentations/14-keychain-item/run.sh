#!/bin/sh
# Experiment 14: what msb writes in the macOS login keychain for "secrets".
# Usage: sh run.sh <dir> <step>
#   <dir>: a new private folder, for example "$(mktemp -d /private/tmp/x14.XXXXXX)".
#   <step>: setup nosecrets one read two cycle remove repeat replace cleanup
# MSB_HOME and XDG_RUNTIME_DIR are in <dir>. HOME is NOT redirected (but for the
# install script): the login keychain needs the session of the user.
# No value of a keychain item that existed before the test is read.
set -eu
E=$1
STEP=$2
REPO=$(cd "$(dirname "$0")/../../.." && pwd)
SVC=dev.microsandbox.managed-secret
mkdir -p "$E/home" "$E/state" "$E/src" "$E/bin" "$E/proj" "$E/kc"
chmod 700 "$E" "$E/state" "$E/kc"

x() {
    env -i HOME="$HOME" MSB_HOME="$E/msb" XDG_RUNTIME_DIR="$E/state" \
        PATH="$E/msb/bin:$E/bin:/usr/bin:/bin:/usr/sbin:/sbin" \
        TMPDIR=/private/tmp TERM=dumb USER="$USER" LOGNAME="$USER" "$@"
}
r() {
    printf '\n$ %s\n' "$*"
    rc=0
    (cd "$E/proj" && x "$@" 2>&1) || rc=$?
    printf '[exit %s]\n' "$rc"
}
guard() {
    [ "$(x sh -c 'command -v msb')" = "$E/msb/bin/msb" ] || { echo "STOP: not the experiment msb"; exit 1; }
    x msb --version
}
allow() {
    out=$(cd "$E/proj" && x la-boiste "$@" 2>&1) && { printf '\n$ la-boiste %s\n%s\n' "$*" "$out"; return 0; }
    ids=$(printf '%s\n' "$out" | grep -oE -- '--allow-[0-9a-f]{16}' | sort -u | tr '\n' ' ')
    # shellcheck disable=SC2086
    r la-boiste "$@" $ids
}

# watch / unwatch <label>: count the samples with a SecurityAgent window on screen
# (a dialog). The process alone can run with no window.
watch() {
    [ -x "$E/bin/dialogs" ] || { cat >"$E/dialogs.swift" <<'SWIFT'
import CoreGraphics
let w = CGWindowListCopyWindowInfo(.optionOnScreenOnly, kCGNullWindowID) as? [[String: Any]] ?? []
print(w.filter { $0["kCGWindowOwnerName"] as? String == "SecurityAgent" }.count)
SWIFT
    swiftc -o "$E/bin/dialogs" "$E/dialogs.swift"; }
    : >"$E/kc/agent"
    (while :; do [ "$("$E/bin/dialogs")" = 0 ] || date -u +%H%M%S >>"$E/kc/agent"; sleep 0.5; done) &
    w=$!
}
unwatch() {
    kill "$w"
    wait "$w" 2>/dev/null || true
    printf '# samples with a SecurityAgent window during %s: %s\n' "$1" "$(wc -l <"$E/kc/agent" | tr -d ' ')"
}
# items: "account cdat mdat" of each item of the service. Metadata only (no -d).
items() {
    security dump-keychain login.keychain-db 2>/dev/null | awk -v svc="$SVC" '
        function val(s) { sub(/^[^=]*=/, "", s); if (match(s, /"[^"]*"/)) s = substr(s, RSTART + 1, RLENGTH - 2); sub(/\\000$/, "", s); return s }
        function flush() { if (s == svc) print a, c, m; s = a = c = m = "" }
        /^keychain:/ { flush() }
        /"svce"<blob>=/ { s = val($0) }
        /"acct"<blob>=/ { a = val($0) }
        /"cdat"<timedate>=/ { c = val($0) }
        /"mdat"<timedate>=/ { m = val($0) }
        END { flush() }' | sort
}
# new: items that were not there before the test.
new() {
    items >"$E/kc/now"
    awk 'NR == FNR { old[$1] = 1; next } !($1 in old)' "$E/kc/before" "$E/kc/now"
}
report() {
    n=$(new | wc -l | tr -d ' ')
    printf '\n# keychain: %s item(s) now, %s of them made by the test (account cdat mdat)\n' \
        "$(wc -l <"$E/kc/now" | tr -d ' ')" "$n"
    new
    attribute
}
# attribute: which new accounts have a UUID in the msb home of the test.
attribute() {
    new | while read -r acct _; do
        grep -qx "$acct" "$E/kc/mine" 2>/dev/null && continue
        for u in $(printf '%s' "$acct" | cut -d/ -f2- | tr '/' ' '); do
            if grep -rqa "$u" "$E/msb"; then
                printf '# %s: UUID %s is in the msb home of the test\n' "$acct" "$u"
                echo "$acct" >>"$E/kc/mine"
                break
            fi
        done
    done
}
# start: la-boiste start, and look for a keychain dialog.
start() {
    date -u '+# start at %Y%m%d%H%M%SZ'
    watch
    allow start
    sleep 5
    unwatch start
    date -u '+# start returned at %Y%m%d%H%M%SZ'
}
# read the data of the items that the test made, and only of them. Never prints a value.
compare() {
    new | while read -r acct _; do
        printf '\n# read %s\n' "$acct"
        rc=0
        t0=$(date +%s)
        v=$(perl -e 'alarm 120; exec @ARGV' security find-generic-password -s "$SVC" -a "$acct" -w "$HOME/Library/Keychains/login.keychain-db" 2>/dev/null) || rc=$?
        echo "read returned in $(($(date +%s) - t0)) s"
        if [ "$rc" != 0 ]; then echo "read did not work in the test (exit $rc)"; continue; fi
        # security prints data that is not text as hexadecimal.
        if printf '%s' "$v" | grep -qE '^([0-9a-f]{2})+$'; then v=$(printf '%s' "$v" | xxd -r -p); echo "printed as hexadecimal"; fi
        res="no dummy value in it"
        for f in "$E"/proj/dummy*; do
            d=$(cat "$f")
            case $v in
            "$d") res="same as the dummy value of $(basename "$f")" ;;
            *"$d"*) res="holds the dummy value of $(basename "$f"), with other data" ;;
            esac
        done
        echo "length ${#v}: $res (dummy length ${#d})"
    done
}
secret() { # secret <n>: add one secret, its value is a dummy in a file
    printf 'lbexp-dummy-%s' "$(openssl rand -hex 8)" >"$E/proj/dummy$1"
    printf '\nsandbox: secrets: LBEXP_%s: {from: file: "./dummy%s", sendTo: ["api.anthropic.com"]}\n' "$1" "$1" >>"$E/proj/Boistefile.cue"
}

case $STEP in
setup)
    t=v0.8.5
    mkdir -p "$E/dl"
    gh release download "$t" -R superradcompany/microsandbox -D "$E/dl" \
        -p install.sh -p microsandbox-darwin-aarch64.tar.gz --clobber
    for f in "$E/dl"/*; do
        gh release verify-asset "$t" "$f" -R superradcompany/microsandbox
        shasum -a 256 "$f"
    done
    env -i HOME="$E/home" MSB_HOME="$E/msb" PATH=/usr/bin:/bin:/usr/sbin:/sbin TMPDIR=/private/tmp \
        sh "$E/dl/install.sh" --version 0.8.5
    guard
    git -C "$REPO" rev-parse HEAD
    git -C "$REPO" archive HEAD | tar -x -C "$E/src"
    (cd "$E/src" && for a in arm64 amd64; do
        CGO_ENABLED=0 GOOS=linux GOARCH=$a go build -trimpath -ldflags='-s -w' \
            -o internal/runtime/sandbox/lbguest/lbguest-$a.bin ./cmd/lbguest
    done && go build -o "$E/bin/la-boiste" ./cmd/la-boiste)
    cp "$E/src/examples/quickstart/Boistefile.cue" "$E/proj/Boistefile.cue"
    items >"$E/kc/before"
    printf 'items of the service before the test: %s\n' "$(wc -l <"$E/kc/before" | tr -d ' ')"
    touch "$E/kc/marker"
    sw_vers; uname -m
    ;;
nosecrets)
    guard
    r la-boiste check
    start
    report
    r la-boiste stop quickstart
    start
    report
    ;;
one)
    guard
    r la-boiste stop quickstart
    secret 1
    start
    report
    compare
    ;;
two)
    guard
    r la-boiste stop quickstart
    secret 2
    start
    report
    compare
    ;;
read) # read the items of the test again, and time it
    compare
    ;;
cycle) # same file: stop, start. New items, or the same ones?
    guard
    r la-boiste stop quickstart
    report
    start
    report
    ;;
remove)
    guard
    r la-boiste stop quickstart
    report
    r msb remove --force quickstart
    r msb list
    report
    r msb stop lb-builder
    r msb remove --force lb-builder
    r msb list
    report
    ;;
repeat) # new sandbox with 2 secrets, no read of the items, then msb remove
    guard
    r la-boiste stop quickstart
    grep -q '^sandbox: secrets:' "$E/proj/Boistefile.cue" || { secret 1; secret 2; }
    start
    report
    r la-boiste stop quickstart
    watch
    r msb remove --force quickstart
    sleep 5
    unwatch "msb remove"
    sleep 5
    report
    ;;
replace) # la-boiste removes a sandbox with secrets: the file loses its secrets
    guard
    start
    report
    r la-boiste stop quickstart
    sed -i.bak '/^sandbox: secrets:/d' "$E/proj/Boistefile.cue"
    start
    report
    ;;
cleanup)
    guard
    r la-boiste stop quickstart
    r msb remove --force quickstart
    r msb remove --force lb-builder
    r msb list
    printf '\n# items before the delete\n'
    report
    watch
    new | while read -r acct _; do
        if ! grep -qx "$acct" "$E/kc/mine"; then echo "$acct: not attributed to the test, kept"; continue; fi
        printf '\n# delete %s\n' "$acct"
        security delete-generic-password -s "$SVC" -a "$acct" "$HOME/Library/Keychains/login.keychain-db" >/dev/null 2>&1 &&
            echo deleted || echo "delete returned an error"
    done
    unwatch "the delete"
    items >"$E/kc/now"
    if cmp -s "$E/kc/now" "$E/kc/before"; then echo "keychain items: same list as before the test";
    else echo "keychain items: the list is NOT the same as before the test"; fi
    printf 'files changed in the real ~/.microsandbox during the test: %s\n' \
        "$(find "$HOME/.microsandbox" -type f -newer "$E/kc/marker" 2>/dev/null | wc -l | tr -d ' ')"
    sleep 3
    ps -axo pid=,command= | grep -F "$E" | grep -v -e grep -e run.sh | cut -c1-200 || true
    ;;
*) echo "unknown step: $STEP"; exit 2 ;;
esac
