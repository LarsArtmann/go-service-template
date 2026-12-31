#!/usr/bin/env bash
# docs-command smoke check — every command the living docs name must either
# run clean or carry an explicit, machine-checked skip reason.
#
# Modes:
#   (no flag)      full local run: executes the RUN_SAFE list under timeout,
#                  proves the MUTATING binaries are installed, then runs the
#                  same classified checks as --self-test (never executed).
#   --self-test    sandbox-safe subset for `nix build` checks: syntax-check
#                  this script, then run EVERY classified check — the INVENTORY
#                  rows and the MUTATING / NEEDS_RUNTIME rows (a grep over the
#                  living docs: no runtime, no network) — and verify the
#                  FEATURES.md "**Row count:**" prose still matches its
#                  tables (summary drift alarm). Until 2026-12-30 the two
#                  modes checked different contracts: three classified rows
#                  vanished from every living doc and this flag stayed green.
#
# Inventory upkeep: add a command to the docs and it lands in exactly one
# class below; remove it from the docs and --self-test fails until the
# inventory row is removed too.

set -uo pipefail

# Repo root when run from a checkout; in the nix sandbox ($0 is a bare store
# path, so dirname/.. is /) keep the derivation cwd instead — the README
# marker tells the two apart. DOCS_DIR overrides both for callers that stage
# the docs elsewhere.
_from="$(pwd)"
cd "$(dirname "$0")/.." 2>/dev/null || true
[ -f "README.md" ] || cd "$_from" || true
DOCS_DIR="${DOCS_DIR:-.}"

# CHANGELOG.md is history, not documentation: a command whose only mention
# is a past entry is undocumented (`nix run .#app-image-push` sat on that
# false green until 2026-12-30).
DOCS=(README.md AGENTS.md CONTRIBUTING.md FEATURES.md TODO_LIST.md ROADMAP.md docs/DOMAIN_LANGUAGE.md)

failures=0
note() { printf '%s\n' "$*"; }
bail() {
	printf 'FAIL: %s\n' "$*" >&2
	failures=$((failures + 1))
}

run_safe() { # cmd... — executed under timeout; nonzero exit = failure
	local cmd="$*"
	if ! command -v "${cmd%% *}" >/dev/null 2>&1; then
		bail "RUN_SAFE binary missing: ${cmd%% *}"
		return
	fi
	if timeout 600 bash -c "$cmd" >/dev/null 2>&1; then
		note "ok    $cmd"
	else
		bail "RUN_SAFE command failed: $cmd"
	fi
}

classified() { # class cmd — must appear in docs; never executed
	local class="$1"
	shift
	local cmd="$*"
	local hit=0
	local doc
	for doc in "${DOCS[@]}"; do
		[ -f "$doc" ] || continue
		if grep -qF -- "$cmd" "$DOCS_DIR/$doc"; then
			hit=1
			break
		fi
	done
	if [ "$hit" -eq 1 ]; then
		note "ok    [$class] documented: $cmd"
	else
		bail "[$class] inventory row not found in living docs: $cmd"
	fi
}

classified_rows() { # every non-executed row: documented or the gate is red.
	# Hermetic by construction (a grep over DOCS), so both modes run it.
	# --- MUTATING: proven present in the full run, never executed here ------
	classified MUTATING "buildflow precommit install"
	classified MUTATING "nix run .#logo" # rewrites the committed brand files

	# --- NEEDS_RUNTIME: classified skips, each with its documented reason ---
	classified NEEDS_RUNTIME "docker load"
	classified NEEDS_RUNTIME "docker run --rm -p 8080:8080"
	classified NEEDS_RUNTIME "scripts/image-smoke.sh"
	classified NEEDS_RUNTIME "nix run .#app-image-push"
	classified NEEDS_RUNTIME "gh workflow run image-push.yml" # also needs a pushed commit
	classified NEEDS_RUNTIME "systemd-run"
	classified NEEDS_RUNTIME "scripts/systemd-smoke.sh"
	classified NEEDS_RUNTIME "scripts/adopter-smoke.sh"      # clones, renames and boots a copy of the repo: minutes, network and the host toolchain (documented: CONTRIBUTING "Template changes", README "Start")
	classified NEEDS_RUNTIME "systemd-analyze --user verify" # needs the binary at %h/.local/bin/app (the documented user install step); the flake check systemd-unit-verify verifies the unit with a store-path ExecStart instead
}

if [ "${1:-}" = "--self-test" ]; then
	bash -n "$0" || bail "script has syntax errors"
	for cmd in \
		"go build ./..." \
		"go vet ./..." \
		"nix build .#app-image" \
		"docs-gates run ." \
		"docker load" \
		"scripts/image-smoke.sh" \
		"scripts/systemd-smoke.sh" \
		"gh workflow run image-push.yml" \
		"buildflow precommit install" \
		"buildflow -s nix-hash-fix --fix" \
		"gh pr checkout" \
		"nix run .#logo" \
		"systemd-run"; do
		classified INVENTORY "$cmd"
	done
	classified_rows

	# FEATURES.md row-count gate: the prose "**Row count:**" line summarizes
	# the tables by hand and has drifted before, so recount them. A row's
	# status is its SECOND cell — the Status legend table carries prose there
	# and the header rows carry "Status", so neither ever matches. The prose
	# may wrap over lines: read from its marker line until the period.
	features="$DOCS_DIR/FEATURES.md"
	prose=$(sed -n '/\*\*Row count:\*\*/{:wrap;/\.$/!{N;bwrap;};p;}' "$features" | tr '\n' ' ' | sed 's/[*`]//g' | tr -s ' ')
	drifted=0
	counted_total=0
	counted_list=''
	stated_list=''
	if [ -z "$prose" ]; then
		drifted=1
	else
		stated_total=$(printf '%s\n' "$prose" | sed -n 's/^.*Row count:[[:space:]]*\([0-9][0-9]*\) rows.*$/\1/p')
	fi
	for status in FULLY_FUNCTIONAL PARTIALLY_FUNCTIONAL BROKEN DISABLED PLANNED; do
		counted=$(sed -n 's/^[[:space:]]*|[^|]*|[[:space:]]*\([^|]*[^[:space:]]\)[[:space:]]*|.*/\1/p' "$features" | grep -c "^$status\$")
		counted_total=$((counted_total + counted))
		counted_list="$counted_list $counted $status,"
		stated=$(printf '%s\n' "$prose" | sed -n "s/^.*[^0-9]\([0-9][0-9]*\) $status.*$/\1/p")
		stated_list="$stated_list ${stated:-?} $status,"
		if [ -z "$stated" ] || [ "$counted" -ne "$stated" ]; then
			drifted=1
		fi
	done
	if [ -z "${stated_total:-}" ] || [ "$counted_total" -ne "$stated_total" ]; then
		drifted=1
	fi
	if [ "$drifted" -ne 0 ]; then
		bail "FEATURES.md row count drift — tables say $counted_total rows,${counted_list%,}; prose says ${stated_total:-?} rows,${stated_list%,}"
	else
		note "ok    FEATURES.md row count: $counted_total rows =${counted_list%,}"
	fi
	[ "$failures" -eq 0 ] && note "self-test: clean"
	exit "$failures"
fi

# --- RUN_SAFE: executed here, under timeout --------------------------------
run_safe "go build ./..."
run_safe "go vet ./..."
run_safe "go build -tags events ./..."
run_safe "go vet -tags events ./..."
run_safe "dprint check"
run_safe "gitleaks git ."
run_safe "go tool templ --version"
run_safe "golangci-lint --version"
run_safe "nix flake show --all-systems --json"
run_safe "docs-gates run ."
run_safe "python3 scripts/audit-series.py"
run_safe "python3 scripts/ci-nix-out-links.py"
# Compares the committed brand files with scripts/logo.py's output (the
# flake check logo-drift is the same comparison in the sandbox).
run_safe "nix run .#logo -- --check"

# --- MUTATING: the binaries must exist on a full-run host -------------
# (their rows are classified in both modes; presence needs the host toolchain)
command -v dprint >/dev/null 2>&1 || bail "MUTATING binary missing: dprint (dprint fmt)"
command -v go >/dev/null 2>&1 || bail "MUTATING binary missing: go (go mod tidy, go tool templ generate)"
command -v buildflow >/dev/null 2>&1 || bail "MUTATING binary missing: buildflow (buildflow --fix)"

if command -v docker >/dev/null 2>&1 || command -v podman >/dev/null 2>&1; then
	note "note  container runtime present; image boot runs via scripts/image-smoke.sh, not here"
else
	note "skip  docker load / docker run: no container runtime on this host (documented: README, AGENTS)"
fi
classified_rows

if [ "$failures" -eq 0 ]; then
	note "docs-command smoke: clean"
	exit 0
fi
printf 'docs-command smoke: %d failure(s)\n' "$failures" >&2
exit 1
