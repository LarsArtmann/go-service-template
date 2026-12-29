#!/usr/bin/env bash
# Adopter smoke: clone -> rename -> build -> boot -> probe.
#
# Plays an adopter on a throwaway clone: it walks the README's "Start"
# section (module path, names, package name, command name, brand, tidy,
# format, build), runs the section's proofs, then boots the flake-built
# binary. Run it after any scaffold change, beside scripts/probe.sh —
# the rename is the one flow a change can break without touching a test.
# It only ever renames a clone of the archetype: README "Start" rewrites its
# patterns too, so in a renamed adopter it refuses (delete it there).
#
# Usage:
#   scripts/adopter-smoke.sh [workdir] [service-name] [--keep-command] [--image]
#
#   workdir       where the clone goes (default: a fresh directory under
#                 ~/.cache/<repo-name>-adopter-smoke)
#   service-name  the adopter's name (default: wobble)
#   --keep-command  rename the package but keep the generic `app` command
#                 directory and binary (README "Start", step 4's skip note)
#   --image       also boot the OCI image through scripts/image-smoke.sh
#
# Needs the host toolchain (go, nix, rg, curl), like scripts/probe.sh. The
# README's rewrites pipe grep into `xargs perl -pi`; the same rewrite runs
# here as a read loop so the script also works where `xargs` is refused.
set -uo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$HERE/.." && pwd)"
POSITIONAL=()
KEEP_COMMAND=0
RUN_IMAGE=0
for arg in "$@"; do
	case "$arg" in
	--keep-command) KEEP_COMMAND=1 ;;
	--image) RUN_IMAGE=1 ;;
	*) POSITIONAL+=("$arg") ;;
	esac
done
NAME="${POSITIONAL[1]:-wobble}"
WORKDIR="${POSITIONAL[0]:-$HOME/.cache/$(basename "$REPO_ROOT")-adopter-smoke}"
DISPLAY="$(printf '%s' "$NAME" | cut -c1-1 | tr '[:lower:]' '[:upper:]')$(printf '%s' "$NAME" | cut -c2-)"
OLD_MODULE='github.com/LarsArtmann/stargazer-log'
NEW_MODULE="github.com/you/$NAME"
COMMAND="app"
[ "$KEEP_COMMAND" -eq 1 ] || COMMAND="$NAME"

failures=0
ok() { printf 'ok    %s\n' "$*"; }
bad() {
	printf 'FAIL: %s\n' "$*" >&2
	failures=$((failures + 1))
}
heading() {
	printf '\n=== %s\n' "$*"
}
rewrite() { # extended-regex, perl expression — the README's grep | perl -pi
	grep -rlE "$1" --exclude-dir=.git --exclude-dir=result . | while IFS= read -r file; do
		perl -pi -e "$2" "$file"
	done
}
suite() { # label, go test args...
	local label="$1"
	shift
	local out
	out=$(go test "$@" 2>&1 | rg -v 'no test files' | rg -v '^ok ' || true)
	if [ -n "$out" ]; then
		bad "$label"
		printf '%s\n' "$out" | head -20
	else ok "$label passes"; fi
}
grep_is_empty() { # label, extended-regex
	local left
	left=$(grep -rlE "$2" --exclude-dir=.git --exclude-dir=result .)
	if [ -z "$left" ]; then ok "$1: zero matches"; else bad "$1 still in:"$'\n'"$left"; fi
}

heading "clone $REPO_ROOT -> $WORKDIR/$NAME"
# The prefix stops short of the full module path on purpose: README "Start"
# step 1 rewrites the full path in every file, this script included.
grep -q '^module github.com/example/go-' "$REPO_ROOT/go.mod" || {
	bad "$REPO_ROOT is not the archetype (its module path is already renamed): this smoke renames a clone of the archetype; delete the script here"
	exit 1
}
mkdir -p "$WORKDIR"
[ -e "$WORKDIR/$NAME" ] && {
	bad "$WORKDIR/$NAME exists; remove it first"
	exit 1
}
git clone --quiet "$REPO_ROOT" "$WORKDIR/$NAME" || {
	bad "git clone failed"
	exit 1
}
cd "$WORKDIR/$NAME" || exit 1

heading "step 1: module path"
rewrite "$OLD_MODULE" "s|$OLD_MODULE|$NEW_MODULE|g"

heading "step 2: names"
perl -pi -e 's|^(\tName\s*=\s*)"app"|$1\x22'"$DISPLAY"'\x22|; s|"the <name> service|\x22the '"$NAME"' service|' internal/app/service.go
perl -pi -e 's|^// Command stargazer-log is the <name> service|// Command stargazer-log is the '"$NAME"' service|' cmd/stargazer-log/main.go
perl -pi -e 's|^Description=the <name> service|Description=the '"$NAME"' service|' systemd/app.service systemd/app-user.service
perl -pi -e 's|^  description = "the <name> service|  description = \x22the '"$NAME"' service|; s|^(\s*description = )"the <name> service";|$1\x22the '"$NAME"' service\x22;|' flake.nix
if rg -n '<name>' --glob '!*.md' --glob '!scripts/ci-nix-out-links.py' --glob '!scripts/adopter-smoke.sh' .; then bad "a <name> placeholder survived"; else ok "no <name> placeholder left outside markdown"; fi

heading "step 3: package name"
perl -pi -e 's|^(\s*pname = )"app";|$1\x22'"$NAME"'\x22;|' flake.nix
# shellcheck disable=SC2016  # ${1} is perl's capture group, not a shell variable
rewrite '\.#stargazer-log\b|packages\.app\b|apps\.app\b' 's{(\.#|packages\.|apps\.)app\b}{${1}'"$NAME"'}g'

heading "step 4: command name"
if [ "$KEEP_COMMAND" -eq 1 ]; then
	echo "/$NAME" >>.gitignore
	ok "kept cmd/stargazer-log; added /$NAME to .gitignore"
else
	git mv "cmd/stargazer-log" "cmd/$NAME" || {
		bad "git mv cmd/stargazer-log failed"
		exit 1
	}
	perl -pi -e 's|^(\s*command = )"app";|$1\x22'"$NAME"'\x22;|' flake.nix
	# shellcheck disable=SC2016  # ${1} is perl's capture group, not a shell variable
	rewrite '(cmd/|bin/|-o |\./|REPO_ROOT/|Command )app\b|^/app$' 's{(cmd/|bin/|-o |\./|REPO_ROOT/|Command )app\b}{${1}'"$NAME"'}g; s{^/app$}{/'"$NAME"'}'
fi

heading "step 5: brand"
nix run .#logo || bad "nix run .#logo failed"
if rg -q "\"name\": \"$DISPLAY\"" internal/brand/assets/manifest.webmanifest; then ok "manifest carries $DISPLAY"; else bad "manifest name"; fi

heading "step 6: tidy, format, build"
go mod tidy || bad "go mod tidy failed"
nix fmt >/dev/null 2>&1 || bad "nix fmt failed"
go build ./... || bad "go build failed"

heading "step 7: prove it"
grep_is_empty "old module path" "$OLD_MODULE"
grep_is_empty "old package name" '\.#stargazer-log\b|packages\.app\b|apps\.app\b'
[ "$KEEP_COMMAND" -eq 1 ] || grep_is_empty "old command name" '(cmd/|bin/|-o |\./|REPO_ROOT/|Command )app\b|^/app$'
left=$(gofmt -l . | tr '\n' ' ')
if [ -z "$left" ]; then ok "gofmt: nothing to reformat"; else bad "gofmt lists: $left"; fi
go vet ./... || bad "go vet failed"
suite "race suite under the new module path" ./... -race -count=1
suite "events-tag suite" -tags events ./... -race -count=1
if nix flake check >"$WORKDIR/flake-check-$NAME.log" 2>&1; then ok "nix flake check passes"; else
	bad "nix flake check (log: $WORKDIR/flake-check-$NAME.log)"
	tail -15 "$WORKDIR/flake-check-$NAME.log"
fi

heading "probe: flake-built binary"
REV=$(git rev-parse HEAD)
OUT=$(nix build --no-link --print-out-paths . 2>/dev/null)
[ -x "$OUT/bin/$COMMAND" ] || {
	ls "$OUT/bin"
	bad "flake-built binary is not $OUT/bin/$COMMAND"
}
if PROBE_EXPECT_VERSION="{\"version\":\"${REV}-dirty\"}" scripts/probe.sh "$OUT/bin/$COMMAND" >"$WORKDIR/probe-$NAME.log" 2>&1; then
	ok "scripts/probe.sh: clean"
else
	bad "scripts/probe.sh (log: $WORKDIR/probe-$NAME.log)"
fi

heading "brand on the wire"
PORT="${SMOKE_PORT:-18193}"
LOG="$WORKDIR/brand-$NAME.log"
APP_ADDR=":$PORT" "$OUT/bin/$COMMAND" serve >"$LOG" 2>&1 &
PID=$!
trap 'kill "$PID" 2>/dev/null' EXIT
for _ in $(seq 1 50); do
	code=$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:$PORT/healthz" || true)
	[ "$code" = "200" ] && break
	sleep 0.2
done
BASE="http://127.0.0.1:$PORT"
page=$(curl -s "$BASE/")
manifest=$(curl -s "$BASE/manifest.webmanifest")
has() { # needle, haystack, what
	if grep -qF -- "$1" <<<"$2"; then ok "$3"; else bad "$3"; fi
}
has "<title>Home · $DISPLAY " "$page" "page title carries the new name and the stamp"
has "<span>$DISPLAY</span>" "$page" "navigation lockup carries the new name"
has '<link rel="icon" href="/favicon.svg"' "$page" "head links the tab icon"
has '<link rel="apple-touch-icon" href="/apple-touch-icon.png"' "$page" "head links the touch icon"
has '<link rel="manifest"' "$page" "head links the manifest"
has '<meta name="theme-color" content="#0f172a"' "$page" "head carries the brand theme color"
has "\"name\": \"$DISPLAY\"" "$manifest" "manifest carries the new name"
head_mark=$(curl -sI "$BASE/mark.svg")
has 'image/svg+xml' "$head_mark" "mark served as image/svg+xml"
kill -TERM "$PID"
wait "$PID"
echo "exit after SIGTERM: $?"
phases=$(grep -c 'shutdown phase complete' "$LOG")
if [ "$phases" = "5" ]; then ok "five drain phases logged"; else bad "drain phase lines: $phases"; fi
trap - EXIT

if [ "$RUN_IMAGE" -eq 1 ]; then
	heading "image smoke"
	LAYOUT="$(nix build --no-link --print-out-paths .#checks.x86_64-linux.image-smoke-archive 2>/dev/null)/layout"
	if bash scripts/image-smoke.sh "$LAYOUT" "${REV}-dirty" >"$WORKDIR/image-smoke-$NAME.log" 2>&1; then ok "scripts/image-smoke.sh: PASS"; else bad "scripts/image-smoke.sh (log: $WORKDIR/image-smoke-$NAME.log)"; fi
fi

printf '\n'
if [ "$failures" -eq 0 ]; then printf 'ADOPTER SMOKE: CLEAN (%s in %s)\n' "$NAME" "$WORKDIR/$NAME"; else printf 'ADOPTER SMOKE: %s failure(s); clone kept at %s\n' "$failures" "$WORKDIR/$NAME"; fi
exit "$failures"
