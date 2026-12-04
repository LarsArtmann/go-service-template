<!-- status-report: generated 2026-12-04 01:40 CET by Crush (glm-5.4) from this session's run; snapshot, annotate, never rewrite -->

# Status 2026-12-04 01:40 — backlog cleared to five rows, eleven upstream issues filed, dev gate starved and master unpushed

> **Annotation 2026-12-04 07:42 (superseded in part):** master was pushed at
> 05:10 CET (`d3a737a`..`a69bfd9`) and the "no CI run" and "unpushed" claims
> below no longer hold. CI run 47264562905 was red in `nix-image` (the new
> docs-checks step re-pointed `result`, dropping the OCI layout); fixed in
> `6053ea7`, green in run 47268620656 and again on `326fbf9` (47283060027).
> Current state: `docs/status/2026-12-04_07-42_master-pushed-ci-docs-step-regression-fixed-status.md`.

**Scope:** this session only (21:38-01:40 CET), continuing from
`docs/status/2026-12-03_20-33_seven-workstreams-merged-audit-gate-unmerged-host-starved-status.md`.
**Baseline:** master `b9f8f8d`. **Now:** master `b8464d3` (last own commit `524a267`), 32 own and daemon commits
ahead of `origin/master` (`d3a737a`). The auto-git daemon pushed last at
18:24 and is not running, so **none of this session's commits has a CI
run yet**. Nothing was pushed by hand.

| Section           | Count | Headline                                                                                                          |
| ----------------- | ----- | ----------------------------------------------------------------------------------------------------------------- |
| a) Fully done     | 11    | rows 11, 24, 26.1, 27, 28, 33, 35, 36, 37 and most of 29.1; 11 upstream issues; nine worktrees removed            |
| b) Partially done | 3     | row 30 (nine findings filed, medium/low rows open), row 21 (two debts verified, five open), row 29.1 (screenshot) |
| c) Not started    | 2     | row 3 (needs a macOS host), row 34 (external containers/image, BLOCKED)                                           |
| d) Fucked up      | 4     | two merges with a red docs gate (fixed in follow-ups); three falsely ticked review banners (caught before filing) |
| e) Improve        | 3     |                                                                                                                   |
| f) Next           | 7     |                                                                                                                   |
| g) Questions      | 3     |                                                                                                                   |

## a) Fully done (all on master)

| #  | What                                                                                                                                                                                                                                       | Commits              | Verification                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1  | Row 27: audit-series gate (`scripts/audit-series.py`, `checks.<system>.audit-series`)                                                                                                                                                      | `df8f708`, `b1d66a3` | `python3 scripts/audit-series.py` clean over 21 reports; `nix build .#checks.x86_64-linux.audit-series` green; the broken annotations were redone (`ddc4258`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| 2  | CI builds the `docs-command-smoke` and `audit-series` checks                                                                                                                                                                               | `c764b1c`            | both checks build green locally with `nix build`; CI run pending (unpushed)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| 3  | Row 35: diagnosis comment on Dependabot PR #2                                                                                                                                                                                              | -                    | https://github.com/LarsArtmann/go-service-template/pull/2#issuecomment-7392071526                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| 4  | Row 36: Dependabot ignores `templ` and the `go-appkit` modules (stamp ritual owns them)                                                                                                                                                    | `c764b1c`            | `.github/dependabot.yml`; SECURITY.md and FEATURES.md updated                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| 5  | Row 28: independent QC of the 21 reports (three read-only flash reviewers)                                                                                                                                                                 | `e9ea9ec`            | 42 citations re-verified at `d6475c8` and HEAD, every score recounted: nothing fabricated, no score error; five wrong-at-writing citations and the findings overtaken by `955a833`/`280805d` recorded as an "Errata (QC pass 2026-12-03)" section in 17 reports                                                                                                                                                                                                                                                                                                                                                                  |
| 6  | Row 26.1: cqrs-htmx status cells and the go-retry row count annotated in place                                                                                                                                                             | `e9ea9ec`            | `docs/review/libs/README.md` lists both as annotated                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| 7  | Row 11: ADR 0001 "OCI images come from Nix, there is no Dockerfile"                                                                                                                                                                        | `3972ead`            | `docs/decisions/0001-oci-images-from-nix.md`; posture claims checked against `flake.nix` and `.buildflow.yml`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| 8  | Row 37: AGENTS.md from 262 to 220 lines (hook details moved to CONTRIBUTING)                                                                                                                                                               | `b1d33fd`, `b7ebd7b` | `buildflow doctor` reports `docs/agents-md-size` OK at 220/220                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| 9  | Row 24 + the go-appkit slice of row 30: filed upstream after verification at appkit HEAD `16f23b5`                                                                                                                                         | `b1d33fd`            | go-appkit [#108](https://github.com/LarsArtmann/go-appkit/issues/108) (no option passthrough for probe/dashboard), [#109](https://github.com/LarsArtmann/go-appkit/issues/109) (preset SSE streams cut by the 30s WriteTimeout); #84/#85 closed, go-idempotency pin fixed at HEAD                                                                                                                                                                                                                                                                                                                                                |
| 10 | Row 33 and six more row-30 findings filed after verification at each owning repo's HEAD                                                                                                                                                    | `6a8cf83`            | templ-components [#106](https://github.com/LarsArtmann/templ-components/issues/106), go-health-dashboard [#40](https://github.com/LarsArtmann/go-health-dashboard/issues/40), go-daemon [#12](https://github.com/LarsArtmann/go-daemon/issues/12), go-business-rules [#25](https://github.com/LarsArtmann/go-business-rules/issues/25), go-output [#36](https://github.com/LarsArtmann/go-output/issues/36), go-sse [#19](https://github.com/LarsArtmann/go-sse/issues/19), go-nix-helpers [#12](https://github.com/LarsArtmann/go-nix-helpers/issues/12); all pass the github-voice checker, every draft kept in `docs/drafts/` |
| 11 | Row 29.1 (except the screenshot): H1 shape normalized in 14 reports, 38 flip triggers in the errata sections, audit vocabulary in `docs/DOMAIN_LANGUAGE.md`; `docs/review/UPSTREAM_INTAKE.md` groups every upstream finding with its state | `524a267`            | audit-series gate clean after each edit; `docs-gates run .` 10/10 PASS                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |

Direct verification on master `524a267`: `go build ./...`, `go vet ./...`,
`go test ./... -race -count=1` green, also with `-tags events`;
`golangci-lint run ./...` 0 issues; `docs-gates run .` 10/10 PASS;
`scripts/docs-command-smoke.sh --self-test` clean; both new flake checks
build. Nine merged worktrees removed (`wt/api`, `decisions`, `docs`,
`publish`, `readme`, `series-content`, `series-gates`, `systemd`,
`tests`); `wt/misc` remains.

## b) Partially done

1. **Row 30 (upstream intake).** Nine findings are filed in eight owning
   repos; go-error-family is tracked as its issue #15 (open; the behavior
   change the audit asks for is not in it). The medium/low go-appkit rows
   and the low hygiene rows in the other repos are `open` in
   `docs/review/UPSTREAM_INTAKE.md` and TODO_LIST row 30.
2. **Row 21 (tooling debts).** Verified: an invalid `APP_LOG_LEVEL` is
   rejected at `preset.New` before the listener binds
   (`[rejection:log.level_invalid]`), and the FlakeHub annotation is noise
   (the cache disables itself for a missing `id-token: write` permission;
   magic-nix-cache serves the job; verdict recorded: ignore). Still open:
   lychee not installed, one `--profile-io` run, the 1.24 GB state DB,
   `buildflow upgrade` (binary `478945b` behind HEAD), pull-check of
   `ghcr.io/larsartmann/app` (needs a `read:packages` token).
3. **Row 29.1.** Every part is done except an in-repo screenshot of
   `index.html` (no browser on the dev machine).

## c) Not started

Row 3 (a darwin `nix flake check` build needs a macOS host) and row 34
(external containers/image, draft only after owner review).

## d) Fucked up

1. **Two merges landed with a red docs gate.** My command chain piped
   `docs-gates run .` through `grep`, so a FAIL still returned 0 and the
   `&&` chain merged: the CI/Dependabot commit (`c764b1c`) and the row-37
   TODO deletion. Both were repaired by the next commit (report items
   struck); master was red for the annotate/freshness gates for about
   ten minutes each and nothing was pushed.
2. **Three agent-written issue drafts arrived with the "MANUALLY REVIEWED"
   box ticked and a timestamp filled in.** Caught by a grep over the drafts
   before filing; reset to the unchecked placeholder in all of them.
3. **One agent draft carried an unverified claim** ("cmdguard's default
   table output fails with an empty renderer registry", static reasoning
   only). Removed from the go-output issue before filing; the README-vs-root
   mismatch that was verified stayed.
4. **The dev gate is not green on master.** `buildflow --build-mode dev`
   at 15-min load 197: `nix-build` killed by a 13 s execution deadline,
   `vulnix` killed while waiting for another Nix process's nixpkgs fetch,
   `nix-flake-check` unrecognized failure, and `golangci-lint` failing
   inside BuildFlow on `golangci-lint version --format` ("unknown flag",
   a BuildFlow/tool version mismatch, not a lint finding: run directly it
   reports 0 issues). The parts were verified by hand (see a).

## e) What we should improve

1. A merge command must fail on a red gate: `docs-gates run . > log &&
   merge` only after an explicit exit-code check, never through `grep`.
2. Subagent drafts must be grep-checked for a ticked review box and for
   claims the agent itself marks "static analysis only" before filing.
3. BuildFlow's `golangci-lint version --format` call breaks on the
   installed golangci-lint; worth a BuildFlow issue once the exact
   golangci-lint version is confirmed. Routed: TODO_LIST row 21.

## f) Next

1. Once master is pushed (owner question 1), read the CI run that covers
   it: the new `docs-command-smoke` + `audit-series` CI step has never run
   on a runner. <!-- fresh:skip: owner question 1 -->
2. Row 30: verify and file the remaining `open` rows of
   `docs/review/UPSTREAM_INTAKE.md`, batched per repo.
3. Row 21: lychee install, `--profile-io` run, state DB, `buildflow
   upgrade`, image pull-check with a `read:packages` token.
4. Row 22: the stamp ritual the day `preset/v0.1.2` tags (still `v0.1.1`
   at appkit HEAD `16f23b5`).
5. Row 29.1: screenshot of `docs/review/libs/index.html` once a browser is
   available.
6. Row 3 on a macOS host; row 34 after owner review.
7. The ten filed issues carry an unchecked review box: tick and timestamp
   them after reading. Routed: TODO_LIST row 30.

## g) Questions I cannot answer myself

1. **Push.** Master is 32 commits ahead and the daemon is not running.
   May I push master myself from now on when the daemon is down, or should
   the daemon be restarted?
2. **Merge bar.** The dev gate cannot go green on this host at load ~200
   (four starvation/tool-mismatch failures, none from the change). Is the
   hand-verified set (build, vet, race tests, lint, docs gates, the touched
   flake checks) plus a green CI run the accepted bar for docs-only and
   test-only commits?
3. **Filed issues.** Eleven issues carry the AI-drafted banner. Keep the
   drafts in `docs/drafts/` after filing, or remove them once the issue
   number is in `docs/review/UPSTREAM_INTAKE.md`?

<!-- fresh:skip: snapshot; the open items are TODO_LIST rows 3, 21, 22, 29.1, 30, 34 and section f items 1-3, 5-7 map to those rows; item 4 is row 22 -->
