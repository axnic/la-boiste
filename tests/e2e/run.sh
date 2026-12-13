#!/usr/bin/env bash
# End-to-end suite: installs the agent-sandbox from zero in an isolated place, starts it with two test MCP servers, and checks
# what an agent-sandbox client sees. See tests/e2e/README.md.
#
# The run is isolated from any live install on the machine, which it never starts, stops or reads:
#   1. its own compose project (boiste-e2e-<pid>): containers, network, volumes and images are distinct from the live ones;
#   2. its own sshd port on 127.0.0.1, picked free at start;
#   3. its own HOME, config and state in a temporary directory, and a test ssh agent;
#   4. a copy of the working tree, built there, with test MCP servers added;
#   5. a cleanup (trap) that brings down the e2e project only, and deletes the temporary directory.
#
# E2E_SPEC=<file.bats> runs only this spec file; it must exist, otherwise the script exits with code 2.
# E2E_FILTER=<regex> runs only the tests whose name matches (bats --filter), in E2E_SPEC or in all the specs.
# E2E_CHECK_LIVE=0 skips the detection of a live install (a read-only look at docker ps) and the check that the other
#   containers and volumes are the same after the run. A running live install stops the run (boiste down first). The checks on the project name, the port and the directories stay.
# E2E_SET=quick|lifecycle|all picks the specs (see QUICK and LIFECYCLE below); E2E_FILES overrides it.
# E2E_KEEP=1 keeps the temporary directory after a passing run; it is kept after a failing one in any case.
# Example: E2E_SPEC=$PWD/tests/e2e/specs/065-superviseur.bats E2E_FILTER='agent-sandbox arrêté' bash tests/e2e/run.sh
set -euo pipefail

E2E_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
REPO=$(cd "$E2E_DIR/../.." && pwd)
E2E_CHECK_LIVE=${E2E_CHECK_LIVE:-1}
[ -z "${E2E_SPEC:-}" ] || [ -f "$E2E_SPEC" ] || {
	echo "e2e: E2E_SPEC n'est pas un fichier existant : $E2E_SPEC" >&2
	exit 2
}

die() {
	echo "e2e: $*" >&2
	exit 1
}
# phase TEXT prints the phase and the seconds since the run started, so the slow part of a run is read from its log.
T0=$SECONDS
phase() { echo "e2e: $1 (t=$((SECONDS - T0)) s)"; }

# The Go toolchain, bats and jq are resolved now, under the real config. Under the isolated HOME a mise shim cannot find
# its config or its trust, so the run calls the binaries themselves. jq is the system one.
GO_BIN=$( (cd "$REPO" && mise which go) 2>/dev/null || command -v go || true)
# GOROOT comes from the binary the run uses, not from the calling shell: a stale GOROOT makes every go command fail.
unset GOROOT # go env answers with this variable when it is set
if [ -x "$GO_BIN" ]; then GOROOT=$("$GO_BIN" env GOROOT); export GOROOT; fi
BATS_BIN=$( (cd "$REPO" && mise which bats) 2>/dev/null || command -v bats || true)
JQ_BIN=$(PATH=/usr/bin:/bin command -v jq || true) # not the mise shim: it reads the real config
for tool in docker rsync perl ssh ssh-agent ssh-add ssh-keygen; do
	command -v "$tool" >/dev/null || die "$tool introuvable (mise install)"
done
for bin in "$GO_BIN" "$BATS_BIN" "$JQ_BIN"; do
	[ -x "$bin" ] || die "go, bats ou jq introuvable (mise install go bats jq)"
done
docker info >/dev/null 2>&1 || die "le démon Docker ne répond pas"

REAL_HOME=$HOME
# The settings of the calling shell, taken before the run overrides them: they may point at a real install.
SHELL_XDG_CONFIG=${XDG_CONFIG_HOME:-} SHELL_XDG_STATE=${XDG_STATE_HOME:-}
SHELL_STATE=${BOISTE_STATE:-} SHELL_ZOT=${BOISTE_ZOT_DIR:-} SHELL_CREDS=${BOISTE_CREDS_DIR:-} SHELL_BUILDKIT=${BOISTE_BUILDKIT_DIR:-}
SHELL_CONFIG=${BOISTE_CONFIG:-} SHELL_MCP_CONFIG=${BOISTE_MCP_CONFIG:-}
# The Go caches stay where they are: under the isolated HOME they would be empty and every module downloaded again.
GOMODCACHE=$("$GO_BIN" env GOMODCACHE)
GOCACHE=$("$GO_BIN" env GOCACHE)
export GOMODCACHE GOCACHE
HOST_ARCH=$("$GO_BIN" env GOARCH)

# --- the project name -------------------------------------------------------------------------------------------------
# The names a live install can have: the default one, and the ones this shell sets for it. They are read before the run
# replaces the variables.
LIVE_NAMES=(boiste)
for v in "${BOISTE_PROJECT:-}" "${COMPOSE_PROJECT_NAME:-}"; do
	[ -z "$v" ] || LIVE_NAMES+=("$v")
done
E2E_PROJECT=boiste-e2e-$$
for n in "${LIVE_NAMES[@]}"; do
	[ "$E2E_PROJECT" != "$n" ] || die "le projet compose du run ($E2E_PROJECT) est celui de l'installation live : refus"
done
# A leftover of an earlier run with the same name would be taken over by this run.
if [ -n "$(docker ps -aq --filter "label=com.docker.compose.project=$E2E_PROJECT")" ]; then
	die "des conteneurs du projet $E2E_PROJECT existent déjà : refus"
fi

# --- the live install: detected, then left alone ------------------------------------------------------------------------
# live_inventory prints the containers and volumes that are not the e2e project's, without their state (a live container can
# go idle or restart by itself). docker ps and docker volume ls only read.
live_inventory() {
	docker ps -a --format '{{.ID}} {{.Names}} {{.Label "com.docker.compose.project"}}' | awk -v p="$E2E_PROJECT" '$3 != p {print $1, $2}' | sort
	docker volume ls -q | grep -v "^${E2E_PROJECT}_" | sort || true
}

LIVE_PROJECTS=()
if [ "$E2E_CHECK_LIVE" != 0 ]; then
	# A live install that runs holds the ports the run publishes (the guard's 4484, the sshd port): the run stops and says
	# what to do. A stopped one holds nothing: it is left alone, as the checks below verify.
	while IFS='|' read -r project name ports; do
		[ -n "$project" ] || continue
		LIVE_PROJECTS+=("$project")
		echo "e2e: installation live détectée : projet compose $project (conteneur $name, ports ${ports:-aucun}), en cours."
	done < <(docker ps --filter label=com.docker.compose.service=guard \
		--format '{{.Label "com.docker.compose.project"}}|{{.Names}}|{{.Ports}}')
	if [ "${#LIVE_PROJECTS[@]}" -gt 0 ]; then
		die "l'installation live tourne : arrêtez-la d'abord (boiste down), puis relancez l'e2e. Pour un run sans ce contrôle : E2E_CHECK_LIVE=0."
	fi
	echo "e2e: aucune installation live en cours"
	for n in "${LIVE_PROJECTS[@]+"${LIVE_PROJECTS[@]}"}"; do
		[ "$E2E_PROJECT" != "$n" ] || die "le projet compose du run ($E2E_PROJECT) est celui de l'installation live : refus"
	done
fi

# --- the sshd port ------------------------------------------------------------------------------------------------------
# port_in_use succeeds when something listens on 127.0.0.1:PORT. lsof is authoritative when it is there (a connection test
# is not: some sandboxes accept any connection on localhost); a connection is only the fallback without lsof.
port_in_use() {
	if command -v lsof >/dev/null; then
		lsof -nP -iTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1
		return
	fi
	perl -MIO::Socket::INET -e 'exit(IO::Socket::INET->new(PeerAddr => "127.0.0.1:$ARGV[0]", Timeout => 1) ? 0 : 1)' "$1"
}
# free_port asks the kernel for a free port on 127.0.0.1.
free_port() {
	perl -MIO::Socket::INET -e 'my $s = IO::Socket::INET->new(Listen => 1, LocalAddr => "127.0.0.1", LocalPort => 0) or die "bind: $!"; print $s->sockport'
}
SSH_PORT=${E2E_SSH_PORT:-}
if [ -z "$SSH_PORT" ]; then
	# Not 2222 (the live one), and not the ports the relay specs use (47001 to 47006).
	while :; do
		SSH_PORT=$(free_port)
		if [ "$SSH_PORT" -ne 2222 ] && { [ "$SSH_PORT" -lt 47000 ] || [ "$SSH_PORT" -gt 47010 ]; }; then break; fi
	done
fi
case "$SSH_PORT" in '' | *[!0-9]*) die "port ssh invalide : $SSH_PORT" ;; esac
[ "$SSH_PORT" -ne 2222 ] || die "le port 2222 est celui de l'installation live : refus"
[ "$SSH_PORT" != "${BOISTE_SSH_PORT:-}" ] || die "le port $SSH_PORT est celui de BOISTE_SSH_PORT de ce shell : refus"
if port_in_use "$SSH_PORT"; then die "le port $SSH_PORT est déjà en écoute sur l'hôte : refus"; fi

# --- the directories ----------------------------------------------------------------------------------------------------
# phys prints the physical path of a directory, or the path as given when it does not exist.
phys() { if [ -d "$1" ]; then (cd "$1" && pwd -P); else echo "$1"; fi; }
# protected_dirs prints the places of a real install: nothing of the run may be in, or equal to, one of them.
protected_dirs() {
	printf '%s\n' "$REAL_HOME/.config/boiste" "$REAL_HOME/.local/state/boiste" "$REAL_HOME/.ssh"
	[ -z "$SHELL_XDG_CONFIG" ] || echo "$SHELL_XDG_CONFIG/boiste"
	[ -z "$SHELL_XDG_STATE" ] || echo "$SHELL_XDG_STATE/boiste"
	for v in "$SHELL_STATE" "$SHELL_ZOT" "$SHELL_CREDS" "$SHELL_BUILDKIT"; do
		[ -z "$v" ] || echo "$v"
	done
	for v in "$SHELL_CONFIG" "$SHELL_MCP_CONFIG"; do
		[ -z "$v" ] || dirname "$v"
	done
}
# check_not_protected fails when PATH is in or equal to a protected place.
check_not_protected() {
	local p d
	p=$(phys "$1")
	while read -r d; do
		d=$(phys "$d")
		case "$p/" in "$d"/*) die "$1 est dans $d, un dossier de l'installation réelle : refus" ;; esac
	done < <(protected_dirs)
}
# A short base, not TMPDIR: the relay's control socket lives under TMP/state, and a Unix socket path holds 104 bytes at most.
# The macOS TMPDIR alone takes most of them. The cd and pwd -P give the one path every file and the ssh block share.
TMP=$(cd "$(mktemp -d /tmp/boiste-e2e.XXXXXX)" && pwd -P)
TMP_CHECKED=
check_not_protected "$TMP"
TMP_CHECKED=1
mkdir -p "$TMP/tools"
ln -s "$JQ_BIN" "$TMP/tools/jq"
# The directory of the real go: the build task (mise run build, under mise run upgrade) compiles the binaries with the go found
# in the PATH, and the mise shim of go cannot run under the isolated HOME.
PATH="$TMP/tools:$(dirname "$GO_BIN"):$PATH"
export PATH

# --- cleanup ------------------------------------------------------------------------------------------------------------
# compose_e2e runs docker compose on the e2e project only: -p is always there.
compose_e2e() {
	docker compose -p "$E2E_PROJECT" -f "$TMP/repo/compose.yaml" -f "$TMP/repo/tests/e2e/fixtures/compose.mcp.yaml" "$@"
}

LIVE_BEFORE=$TMP/live.before
if [ "$E2E_CHECK_LIVE" != 0 ]; then live_inventory >"$LIVE_BEFORE"; fi

# shellcheck disable=SC2329 # run by the EXIT trap below
cleanup() {
	local status=$?
	set +e
	trap - EXIT INT TERM
	if [ -n "${PROJECT_STARTED:-}" ]; then
		# A failed run keeps the logs of its containers: they are gone once the project is down.
		if [ "$status" -ne 0 ]; then compose_e2e logs --no-color >"$TMP/compose.log" 2>&1; fi
		# boiste down stops the e2e containers (its environment is the e2e one) and ends the supervisor of the e2e state.
		if [ -x "${E2E_BOISTE:-}" ]; then "$E2E_BOISTE" down >/dev/null 2>&1; fi
		# The relay's ssh master, when the supervisor left it.
		ssh -F "$TMP/home/.ssh/config" -S "$TMP/state/forward.sock" -O exit boiste-direct >/dev/null 2>&1
		# The whole e2e project, volumes and the images it built included. Never without -p.
		compose_e2e down -v --remove-orphans --rmi local >/dev/null 2>&1
		docker rmi "$E2E_VMCP_IMAGE" >/dev/null 2>&1
	fi
	if [ -n "${SSH_AGENT_PID:-}" ]; then
		kill "$SSH_AGENT_PID" 2>/dev/null
	fi
	if [ -f "$LIVE_BEFORE" ]; then
		live_inventory >"$TMP/live.after"
		if ! cmp -s "$LIVE_BEFORE" "$TMP/live.after"; then
			echo "e2e: les conteneurs ou les volumes hors du projet $E2E_PROJECT ont changé :" >&2
			diff "$LIVE_BEFORE" "$TMP/live.after" >&2
			status=1
		fi
	fi
	if [ -z "$TMP_CHECKED" ]; then
		echo "e2e: $TMP gardé : il n'a pas passé le contrôle des dossiers" >&2
	elif [ "$status" -eq 0 ] && [ "${E2E_KEEP:-0}" != 1 ]; then
		rm -rf "$TMP"
	else
		echo "e2e: fichiers gardés dans $TMP" >&2
	fi
	exit "$status"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

echo "e2e: projet compose $E2E_PROJECT, sshd sur 127.0.0.1:$SSH_PORT, dossier $TMP"
phase "copie du dépôt et environnement isolé"
rsync -a --exclude .git --exclude bin --exclude .env --exclude compose.override.yaml "$REPO/" "$TMP/repo/"
# The override the relay spec relies on: processes run from a directory that matches BOISTE_RELAY_IGNORE_EXE are a client's
# runtime, and are not relayed. The copy never reads the override of the real repo (excluded above).
cat >"$TMP/repo/compose.override.yaml" <<'YAML'
services:
  agent-sandbox:
    environment:
      BOISTE_RELAY_IGNORE_EXE: "*/client-runtime/*"
      BOISTE_CLIENT_DIRS: /home/agent/client-runtime
YAML
mkdir -p "$TMP/repo/bin" "$TMP/bin" "$TMP/config" "$TMP/state" "$TMP/home/.ssh/config.d"

# Nothing a shell may have set for another project is kept.
unset COMPOSE_FILE COMPOSE_PROFILES COMPOSE_ENV_FILES COMPOSE_PATH_SEPARATOR
export HOME=$TMP/home
export DOCKER_CONFIG=${DOCKER_CONFIG:-$REAL_HOME/.docker} # read for the buildx plugins; never written by the run
export XDG_CONFIG_HOME=$HOME/.config XDG_STATE_HOME=$HOME/.local/state
export BOISTE_ROOT=$TMP/repo BOISTE_STATE=$TMP/state
export BOISTE_LANG=fr # the e2e expectations are the French messages
export BOISTE_MCP_CONFIG=$TMP/config/mcp.json BOISTE_CONFIG=$TMP/config/config.json
export BOISTE_ZOT_DIR=$TMP/config/zot BOISTE_CREDS_DIR=$TMP/config/creds BOISTE_BUILDKIT_DIR=$TMP/config/buildkit
# compose.yaml names the project and its network from BOISTE_PROJECT, and publishes sshd on BOISTE_SSH_PORT. COMPOSE_PROJECT_NAME
# is set too: the specs and the CLI call compose without -p, and it takes precedence over the name in the file.
export BOISTE_PROJECT=$E2E_PROJECT COMPOSE_PROJECT_NAME=$E2E_PROJECT BOISTE_SSH_PORT=$SSH_PORT
# The tag the CLI validates vmcp.yaml with: the run's own, so that it never retags the image of a live install.
E2E_VMCP_IMAGE=boiste-e2e-vmcp:$$
export BOISTE_VMCP_IMAGE=$E2E_VMCP_IMAGE
export E2E_PROJECT E2E_REPO=$TMP/repo E2E_BOISTE=$TMP/repo/bin/boiste E2E_MCP_BIN=$TMP/bin/mcp-fake
# The test MCP servers are services of the overlay only: without it, compose calls them orphans of the agent-sandbox, on every up
# and down of the run. Test-only: the user's own commands keep the warning.
export COMPOSE_IGNORE_ORPHANS=true
printf 'Include %s/.ssh/config.d/*\nUserKnownHostsFile %s/.ssh/known_hosts\n' "$HOME" "$HOME" >"$HOME/.ssh/config"

# Every place the run writes must be out of the real install, and compose must resolve to the e2e names and port.
for p in "$HOME" "$BOISTE_STATE" "$BOISTE_MCP_CONFIG" "$BOISTE_CONFIG" "$BOISTE_ZOT_DIR" "$BOISTE_CREDS_DIR" "$BOISTE_BUILDKIT_DIR" "$BOISTE_ROOT"; do
	check_not_protected "$p"
done
resolved=$(compose_e2e config --format json | "$JQ_BIN" -r '[.name, .networks.default.name, (.services.guard.ports[0].published | tostring)] | join(" ")')
[ "$resolved" = "$E2E_PROJECT $E2E_PROJECT $SSH_PORT" ] ||
	die "compose ne résout pas les noms du run : '$resolved', attendu '$E2E_PROJECT $E2E_PROJECT $SSH_PORT'"

# The test agent holds one key, generated for the run. Nothing of the real agent is read or written.
eval "$(ssh-agent -s -a "$TMP/agent.sock")" >/dev/null
export SSH_AUTH_SOCK=$TMP/agent.sock
ssh-keygen -q -t ed25519 -N '' -C boiste-e2e -f "$TMP/id_e2e"
ssh-add -q "$TMP/id_e2e"
# The public half of the test key: it is the key of the test agent, certified by the CA of the run (ssh_cert_sign).
export E2E_SIGN_PUB=$TMP/id_e2e.pub
# The author of the commits made in the agent-sandbox: install types it on a real machine, the run takes a test one.
export GIT_USER_NAME="boiste e2e" GIT_USER_EMAIL=e2e@example.invalid

phase "build de l'agent-sandbox, du serveur MCP de test et de l'image vMCP"
(cd "$TMP/repo" && "$GO_BIN" build -trimpath -o bin/boiste ./cmd/boiste &&
	# mcp-fake runs in a Linux container of the host's architecture: not a macOS binary.
	GOOS=linux GOARCH="$HOST_ARCH" CGO_ENABLED=0 "$GO_BIN" build -trimpath -o "$E2E_MCP_BIN" ./tests/e2e/fixtures/mcp-fake)
# boiste validates vmcp.yaml with this image (mcp add): it is the image of images/vmcp, under the run's own tag.
docker build -q -t "$E2E_VMCP_IMAGE" "$TMP/repo/images/vmcp" >/dev/null

phase "serveurs MCP de test (mcp-echo, mcp-flaky)"
PROJECT_STARTED=1
compose_e2e up -d --wait mcp-echo mcp-flaky

phase "suite bats"
bats_filter=()
if [ -n "${E2E_FILTER:-}" ]; then bats_filter=(--filter "$E2E_FILTER"); fi
# E2E_FILES="010-install.bats 040-mcp-backends.bats" runs these specs of specs/, in that order (010 installs the stack the others
# need: keep it first). E2E_ABORT=1 (default) stops at the first failed test, so a fix is checked before the rest runs.
# E2E_SET=quick runs the specs that need no sandbox restart (QUICK), lifecycle those that stop and start it (LIFECYCLE), and
# all (default) both, quick first: the sandbox they need is up after the quick part.
QUICK="010-install.bats 020-mcp-config.bats 030-sandbox-up.bats 050-ssh.bats 055-identite-git.bats 070-registry.bats 075-credentials.bats 080-buildkit.bats 087-dotfiles-ssh.bats"
LIFECYCLE="040-mcp-backends.bats 045-sandbox-outils.bats 060-reveil.bats 065-superviseur.bats 067-relais.bats 068-inactivite.bats 082-self-test.bats 085-upgrade.bats 090-down.bats 095-mcp-vide.bats 099-refus-sshd.bats"
case "${E2E_SET:-all}" in
quick) set_files="$QUICK" ;;
lifecycle) set_files="$LIFECYCLE" ;;
all) set_files="$QUICK $LIFECYCLE" ;;
*) die "E2E_SET : quick, lifecycle ou all attendu, reçu $E2E_SET" ;;
esac
bats_files=("${E2E_SPEC:-$E2E_DIR/specs}")
if [ -n "${E2E_FILES:-}" ]; then set_files=$E2E_FILES; fi
if [ -z "${E2E_SPEC:-}" ]; then
	bats_files=()
	for f in $set_files; do bats_files+=("$E2E_DIR/specs/$f"); done
fi
bats_abort=()
if [ "${E2E_ABORT:-1}" = 1 ]; then bats_abort=(--abort); fi
# The run has a ceiling: a test that waits on nothing would hold the whole run. perl's alarm ends bats after E2E_BATS_TIMEOUT
# seconds (SIGALRM, status 142); the cleanup above still runs, since this script ends with it.
E2E_BATS_TIMEOUT=${E2E_BATS_TIMEOUT:-$([ "${E2E_SET:-}" = all ] && echo 1800 || echo 240)}
bats_status=0
perl -e 'alarm shift; exec @ARGV' "$E2E_BATS_TIMEOUT" "$BATS_BIN" --print-output-on-failure --timing ${bats_abort[@]+"${bats_abort[@]}"} ${bats_filter[@]+"${bats_filter[@]}"} "${bats_files[@]}" || bats_status=$?
if [ "$bats_status" -eq 142 ]; then echo "e2e: délai de ${E2E_BATS_TIMEOUT} s dépassé : bats arrêté" >&2; fi
phase "fin, bats code $bats_status"
exit "$bats_status"
