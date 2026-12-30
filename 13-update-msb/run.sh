#!/bin/sh
# Experiment 13: update msb 0.8.5 -> 0.8.7 with existing data, then go back.
# Usage: sh run.sh <dir> <step>
#   <dir>: a new private folder, for example "$(mktemp -d /private/tmp/x13.XXXXXX)".
#          Keep it short: msb makes Unix sockets under it.
#   <step>: setup install085 phaseA control phaseB cached phaseC cached cleanup
# HOME, MSB_HOME and XDG_RUNTIME_DIR are in <dir>: the real ~/.microsandbox is not used.
set -eu
E=$1
STEP=$2
REPO=$(cd "$(dirname "$0")/../../.." && pwd)
mkdir -p "$E/home" "$E/state" "$E/bin" "$E/src" "$E/proj" "$E/logs"
chmod 700 "$E" "$E/home" "$E/state"

# x <cmd>: run a command in the isolated environment.
x() {
    env -i HOME="$E/home" MSB_HOME="$E/msb" XDG_RUNTIME_DIR="$E/state" \
        PATH="$E/msb/bin:$E/bin:/usr/bin:/bin:/usr/sbin:/sbin" \
        TMPDIR=/private/tmp TERM=dumb USER="$USER" LOGNAME="$USER" "$@"
}
# r <cmd>: print, run in the project folder, print the exit code. Does not stop on error.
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
# Commands that validate: give back each ID that the first run lists.
allow() {
    out=$(cd "$E/proj" && x la-boiste "$@" 2>&1) && { printf '\n$ la-boiste %s\n%s\n' "$*" "$out"; return 0; }
    ids=$(printf '%s\n' "$out" | grep -oE -- '--allow-[0-9a-f]{16}' | sort -u | tr '\n' ' ')
    # shellcheck disable=SC2086
    r la-boiste "$@" $ids
}
insb() { r la-boiste ssh quickstart -- sh -c "$1"; }
markers='/home/agent/work/marker /home/agent/.claude/marker /home/agent/data/marker /home/agent/rootfs-marker'
checksum() { insb "sha256sum $markers"; }
state() {
    guard
    r msb list
    r msb volume list
    r msb image list
    r du -sh "$E/msb"
    r sh -c "du -sh $E/msb/*"
}
filtered_ps() { ps -axo pid=,command= | grep -F "$E" | grep -v -e grep -e run.sh | cut -c1-220 || true; }
builder_probe() { # state of the builder disk and of its BuildKit cache
    r msb exec lb-builder -- sh -c 'ls /root; du -sk /var/lib/buildkit'
}
cache_hits() { # steps of the last build that BuildKit took from its cache
    log=$E/state/la-boiste/quickstart/build-sandbox.log
    r sh -c "cat $log | cut -c1-120; echo cached steps: \$(grep -c '(cached)\$' $log)"
}
install() { # install <version>: the step 2 of how-to-install.md#update-msb
    r sh "$E/installer/install.sh" --version "$1"
    guard
    shasum -a 256 "$E/msb/bin/msb"
}

case $STEP in
setup)
    for t in v0.8.5 v0.8.7; do
        mkdir -p "$E/dl/$t"
        gh release download "$t" -R superradcompany/microsandbox -D "$E/dl/$t" \
            -p install.sh -p microsandbox-darwin-aarch64.tar.gz --clobber
        for f in "$E/dl/$t"/*; do
            gh release verify-asset "$t" "$f" -R superradcompany/microsandbox
            shasum -a 256 "$f"
        done
        mkdir -p "$E/ref/$t" && tar -xzf "$E/dl/$t/microsandbox-darwin-aarch64.tar.gz" -C "$E/ref/$t"
        shasum -a 256 "$E/ref/$t/msb"
    done
    mkdir -p "$E/installer" && cp "$E/dl/v0.8.7/install.sh" "$E/installer/"
    git -C "$REPO" rev-parse HEAD
    git -C "$REPO" archive HEAD | tar -x -C "$E/src"
    # As "mise run build": the CLI embeds the guest binary lbguest.
    (cd "$E/src" && for a in arm64 amd64; do
        CGO_ENABLED=0 GOOS=linux GOARCH=$a go build -trimpath -ldflags='-s -w' \
            -o internal/runtime/sandbox/lbguest/lbguest-$a.bin ./cmd/lbguest
    done && go build -o "$E/bin/la-boiste" ./cmd/la-boiste)
    # The quickstart example, plus one small disk volume.
    sed -e 's|claude: {kind: "dir"}.*|&\n	data: {kind: "disk", size: "512M"}|' \
        -e 's|mounts: "/home/agent/work": volumes.work|mounts: {"/home/agent/work": volumes.work, "/home/agent/data": volumes.data}|' \
        "$E/src/examples/quickstart/Boistefile.cue" >"$E/proj/Boistefile.cue"
    cat "$E/proj/Boistefile.cue"
    sw_vers; uname -m; sysctl -n machdep.cpu.brand_string hw.memsize
    ;;
install085)
    install 0.8.5
    ;;
phaseA)
    guard
    r la-boiste check
    r la-boiste plan
    allow start
    insb "for f in $markers; do head -c 1048576 /dev/urandom > \$f; done; sync; grep /home/agent /proc/mounts"
    checksum
    r msb exec lb-builder -- touch /root/marker-A
    builder_probe
    allow rebuild   # baseline: does a rebuild hit the cache while the builder runs?
    cache_hits
    checksum        # the rebuild makes a new sandbox: rootfs-marker goes
    insb "head -c 1048576 /dev/urandom > /home/agent/rootfs-marker; sync"
    checksum
    builder_probe
    state
    filtered_ps
    ;;
control) # no update: stop the builder as the doc says, then rebuild on 0.8.5
    guard
    r la-boiste stop quickstart
    r msb stop lb-builder
    r la-boiste start
    checksum
    r la-boiste stop quickstart
    allow rebuild
    cache_hits
    checksum
    builder_probe
    r msb exec lb-builder -- touch /root/marker-A
    insb "head -c 1048576 /dev/urandom > /home/agent/rootfs-marker; sync"
    checksum
    ;;
phaseB | phaseC)
    if [ "$STEP" = phaseB ]; then V=0.8.7; else V=0.8.5; fi
    guard
    r la-boiste list
    r la-boiste stop quickstart
    r msb stop lb-builder
    install "$V"
    r la-boiste check
    r msb list
    r msb volume list
    r la-boiste start
    filtered_ps
    checksum
    builder_probe   # builder stopped since the update: expected to fail
    allow rebuild
    cache_hits
    checksum
    builder_probe
    r msb exec lb-builder -- touch /root/marker-A
    insb "head -c 1048576 /dev/urandom > /home/agent/rootfs-marker; sync"
    checksum
    state
    r sh -c "ls -lR $E/msb/lib $E/msb/bin"
    filtered_ps
    r sh -c "grep -rihE 'error|warn|migrat' $E/state/la-boiste/quickstart/daemon.log | tail -30"
    ;;
cached) # builder running: a second rebuild must take its steps from the cache
    guard
    allow rebuild
    cache_hits
    insb "head -c 1048576 /dev/urandom > /home/agent/rootfs-marker; sync"
    checksum
    ;;
cleanup)
    guard
    r la-boiste stop quickstart
    r msb stop lb-builder
    r msb remove --force quickstart
    r msb remove --force lb-builder
    r msb list
    sleep 3
    filtered_ps
    ;;
*) echo "unknown step: $STEP"; exit 2 ;;
esac
