# Status: CI green, systemd path proven, image published, fan-out lessons

> **Scope.** This report covers the execution of 2026-11-26 12:00 to
> 2026-11-27 02:00 CET (the six days before this report; Crush exited and
> was only resumed on 2026-12-03) and was written on 2026-12-03 from that
> session's own command outputs, the git history and `gh`. **Verified this
> pass, with the artifact named beside each claim in (a):** master history
> (`git log`), CI runs (`gh run view`), the four filed issues (`gh issue
> view`), the open rows of `TODO_LIST.md`, and the dirty state of every
> worktree (`git -C <worktree> status`). **Not verified:** nothing was
> rebuilt or re-run on 2026-12-03 (no gate, no nix build, no smoke); the
> uncommitted edits in the four agent worktrees were inventoried by file
> name only, not read; the published image was never pulled (the dev
> machine could not resolve `ghcr.io` on 2026-11-27 and no retry happened
> since); the package visibility on GHCR is unknown; the two 2026-11-28
> commits on master (`134478f`, `20f2456`) were read by subject and diff
> stat only. **Describes master at `20f2456`** (`git rev-parse --short HEAD`
> at report time); this report and its doc edits land on top of it.

## a) FULLY DONE

| Item                                                                 | Evidence                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| -------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| CI green again (G1): run 45809437610 on `7ff6c8e`, all five jobs     | `gh run view 45809437610`: nix-image, build-vet-test, secrets, lint, nix-eval-all-systems all ok. Master is still green at `20f2456` (run 46234488355).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| The templ drift root cause, corrected                                | Not a templ version difference (0.3.1100, 0.3.1118 and the host's 0.3.1123 emit the same two `import` lines, checked with `go run ...@v0.3.1100 generate` and a bare host regen): treefmt's goimports merges the two lines while CI compared against `gofmt` output. Fix in `7ff6c8e`: `flake.nix` excludes `*_templ.go` from gofumpt and goimports (`nix build .#checks.x86_64-linux.format` exit 0, `formatted 9 files (0 changed)`), and `go.mod` declares `tool github.com/a-h/templ/cmd/templ`, so the generator is the module's own pin (BuildFlow's dry run shows `go tool templ generate`; 18 fleet repos pin templ this way). CI's check is `go tool templ generate`, `git diff --exit-code views/`, plus a gofmt-clean assertion; a bare host regen flips only the version line and fails it. |
| docker-safe image smoke, first boot in CI on real docker             | `scripts/image-smoke.sh` converts an OCI layout to a docker archive for docker (stock skopeo via `nix shell nixpkgs#skopeo` when absent) and asks the runtime to resolve the loaded ref. Proven on every branch (podman + layout, podman + archive, docker branch through a podman shim, the untagged-load guard with a stub runtime, the missing-skopeo message). CI log of run 45809437610: `image app:latest`, `/version stamp = 7ff6c8e5...`, five phases, `PASS image-smoke`. The check itself cannot emit a docker archive (skopeo's `docker-archive:` destination hard-codes `/var/tmp`, reproduced in the nix sandbox, 2026-11-26).                                                                                                                                                             |
| README fixes found on sight                                          | `nix develop` ships neither templ nor treefmt (checked with `command -v` in the devShell); the documented `skopeo copy ... docker-archive:/tmp/app.tar` loaded an untagged image (podman printed `Loaded image: sha256:...`), so `docker run app:latest` could never work. Both fixed in `7ff6c8e`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| TODO row 19: the systemd deploy path is proven                       | `10e5447` adds `scripts/systemd-smoke.sh`. Run on the rebased commit by this session: 24 ok lines, `PASS systemd-smoke`, stamp `10e5447...`; the agent's green and negative runs are quoted in its report (READY=1 before running, four WATCHDOG=1 receipts at 1.50 s gaps over two 3 s intervals, STOPPING=1 5.00 s before a clean exit, five phases in the journal; a wrong stamp exits 1). User manager only: `systemd/app.service` as a system unit is still unbooted.                                                                                                                                                                                                                                                                                                                              |
| TODO row 5: publish path wired and proven                            | `7b7f6f8` adds `.github/workflows/image-push.yml` (tag `v*` or manual dispatch, built-in token, content-hash tag plus the commit's short sha; actionlint 0 findings after one real fix: `runner` is not allowed in job-level `env`). Dispatch run 45918411494 succeeded and logged `pushed ghcr.io/larsartmann/app:7ni89vl8q0jiq361ng90ww8njmxmi5f0 and ghcr.io/larsartmann/app:7b7f6f8913be`.                                                                                                                                                                                                                                                                                                                                                                                                          |
| Decision rows 6 and 10, applied in `a2f1f72`                         | Row 6: the floor stays `go 1.27.4` and `.buildflow.yml` sets `tool_options.go-version-auto-configure.respect_patch_floor: true`; `buildflow -s go-version-auto-configure --format finding` reports 0 findings (was the `go-directive-patch-form` warning). Row 10: `dprint.json` pins the four plugins by remote URL, byte-identical to what BuildFlow generates without the plugin bundle (`diff` against a generated default in a scratch git repo).                                                                                                                                                                                                                                                                                                                                                  |
| `scripts/probe.sh` is honest and hang-free (`a2f1f72`)               | The bind-failure case needed a python3 no devShell provides and blocked forever without it; the binary now squats its own port and the second boot is bounded. Run with a PATH holding no python3: `probe: clean` in 16 s; a wrong expected stamp fails with exit 1. `buildflow -s shellcheck` reports nothing (was 11 lines); `stdenv.isLinux` warning gone.                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| Four BuildFlow issues filed, each verified at source before drafting | #123 nix-hash-fix pairs `goTarballHash` with `go.sum` (`modules/nix-checker/stale_hash_check.go:60`); #124 go-mod-normalize rewrites the live `go.mod` (`tools/gomod/module_2.go:178`, caught by a 10 ms md5 watcher: `go 1.27.4` flips to `go 1.27` and back twice per run); #125 `buildflow doctor` still fails 28 tool checks on a Go-only repo (23 for absent stacks; #65 fixed the pipeline phase only); #126 erraudit reports "project enforces samber/oops" without oops in `go.mod` (`tools/providers/erraudit_sdk.go:65`). Duplicates searched open and closed; all four drafts pass `check-draft.go`; drafts kept in `docs/drafts/`.                                                                                                                                                          |
| Backlog corrected                                                    | Rows 12, 13 and 18 were already shipped in `dc563f2` and left TODO_LIST earlier in the session; rows 5, 6, 10, 19 and 20 left it in this pass through `docs-gates purge` (pre-flight SAFE); rows 14 and 21 are re-scoped; rows 32 to 34 are new. CHANGELOG carries one dated entry per closed row plus the probe and issue work.                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| Blob purge: decided, not done                                        | Keep the reflogs. The 38 MB blob is unreachable from every branch and expires with git's default retention; a `reflog expire` plus `gc --prune=now` would trade the local recovery net for 38 MB. No work item.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |

## b) PARTIALLY DONE

1. **Living docs.** CHANGELOG and TODO_LIST are current as of this pass.
   FEATURES.md is provably stale (the CI rows still say DISABLED with "zero
   runs observed", the OCI image row says never booted, there is no row for
   the image smoke, the systemd smoke, the publish workflow or the templ
   pin), and README, AGENTS.md and CONTRIBUTING.md do not mention
   `scripts/systemd-smoke.sh`, `image-push.yml` or the hook decision. That
   is new row 32.
2. **TODO row 15 (tests).** The interrupted agent left `cmd/stargazer-log/main_test.go`,
   `internal/app/load_test.go`, `internal/app/service_test.go`,
   `views/views_test.go` and edits to `cmd/stargazer-log/main.go` and
   `internal/app/service.go` uncommitted in the `tests` worktree. Nobody
   reviewed, built or ran them.
3. **TODO row 25 (POST example, Conditional demo, events skeleton).** The
   interrupted agent left edits to `internal/api/routes.go`,
   `routes_test.go`, `internal/events/events.go` and a new
   `events_test.go` uncommitted in the `api` worktree. Unreviewed.
4. **TODO rows 26.3 and 29.1 (series errata and index).** The agent that
   died at the concurrency limit left 22 reports, `index.html` and a new
   `docs/review/libs/README.md` modified in the `series-content` worktree.
   Unreviewed; provenance headers and index errata may or may not be complete.
5. **TODO row 21.** The `nix-hash-fix` debt is isolated and filed (#123, #124);
   the state DB triage, `APP_LOG_LEVEL`, `buildflow upgrade`, the lychee
   token, the `--profile-io` run and the pull check of the published image
   are open.
6. **TODO row 14.** Decided and proven in a scratch clone (the hook refused a
   badly formatted staged file); the paragraph for CONTRIBUTING and README is
   not written.
7. **TODO row 22.** Still blocked on the preset tag. A Dependabot branch now
   bumps templ, go-appkit and go-appkit/cqrs together and its CI run is red;
   it was not looked at.

## c) NOT STARTED

- TODO row 27: the audit-series gate scripts and the flake check. Two agents
  were assigned and both died before writing a file; the `series-gates`
  worktree is clean.
- TODO row 25.1: the README routing box and adopter pointers. The agent died at
  the usage limit before any edit.
- TODO row 28: the independent QC of the 21 reports and the cross-report
  contradiction pass. Three QC agents and one contradiction agent died at the
  usage limit.
- TODO row 30: grouping the upstream findings and filing the batches. The
  evidence agent died at the usage limit.
- TODO row 24: the preset option passthroughs in go-appkit.
- TODO rows 7, 8 and 9: the `.dockerignore` reproduction, the positive
  no-Dockerfile proposal, the analyzer Go pin.
- TODO row 11: the Nix-OCI ADR. TODO row 3: a darwin build (no host).
- Rows 33 and 34 added by this pass: the go-nix-helpers treefmt-versus-templ-freshness
  contradiction, and the containers/image `/var/tmp` draft.

## d) TOTALLY FUCKED UP

1. **The fan-out.** Thirteen subagents were dispatched at once; all thirteen
   died within minutes on the 5-hour usage limit. The second wave of five died
   on the provider's concurrency limit, and the remaining two were cut off when
   Crush exited. One agent (the systemd probe) delivered; the other sixteen
   left four worktrees of unreviewed partial edits and nothing merged. The
   quota was spent for roughly a tenth of the intended output.
2. **An hour lost on a tool quirk.** From 13:29 to 23:37 I chased a
   "rewrite" of `dprint.json` that never happened: in the bash tool's shell,
   `jq <relative-file>` resolves against the session's original directory,
   so every jq read inside a worktree returned the main checkout's file. The
   first anomaly (an md5 and a jq reading of the same file disagreeing) should
   have stopped me; instead I built theories about watchers and hooks.
3. **Inherited diagnosis carried too long.** The handoff's templ story
   (0.3.1123 emits another import shape) was wrong; I found the real cause
   only when a `--fix` run showed treefmt re-merging the file. A two-minute
   generator diff would have settled it before any decision.
4. **Docs lagged the merges.** Three code commits (`a2f1f72`, `10e5447`,
   `7b7f6f8`) landed with no doc change; FEATURES.md has been wrong since
   2026-11-24 and still is.
5. **Two rule slips, no damage.** One `git checkout -- views/` on my own
   minute-old regen in a worktree (the rules name `git restore`), and one
   CHANGELOG/TODO edit made directly in the main checkout, which the
   auto-commit daemon split into `daaef0a` and `08e7fba`.
6. **A mis-aimed batch edit.** A README edit was sent in a CHANGELOG
   `multiedit`; it failed harmlessly, but it was luck, not design.
7. **Wall-clock.** Ten hours passed between the quota lock (13:42) and the
   resumed turn (23:29); the plan had no answer for it.

## e) WHAT WE SHOULD IMPROVE

1. **Cap the fan-out at three concurrent subagents**, each with one bounded
   deliverable and one commit, and never dispatch read-only research agents
   alongside write agents in the same quota window.
2. **Absolute paths for `jq` (and any file-argument tool) inside worktrees**;
   prefer `grep`/`sed` for quick reads. Worth a line in the global lessons,
   since it is an environment property, not a repo one.
3. **Cheapest experiment first on inherited diagnoses.** Diff the generator
   outputs before theorising about versions.
4. **No doc-free merges.** A merge that changes behaviour carries its
   CHANGELOG line in the same commit, or the doc commit follows before the
   next merge.
5. **Keep the worktree-per-task plus fast-forward pattern.** Adopted after
   12:48, it produced five clean, attributed commits on master with no daemon
   interference.
6. **A polling md5 watcher settles "who rewrites this file" in minutes.** It
   found the `go.mod` flip that three sessions had explained away.
7. **Document the `buildflow --fix` hazards in AGENTS.md** (the go.mod race,
   the lock bump, the go.sum ping-pong) and point at the targeted
   `-s <step> --fix` form; today the gotcha lives only in this report.
8. **Treat the watcher-verified BuildFlow findings as the template for
   upstream issues:** source quote at a named commit, one reproduction, one
   ask. All four passed the voice checker on the first or second try.

## f) NEXT (ordered)

1. Row 32: rebuild FEATURES.md and write the systemd smoke, the publish workflow and the hook recommendation into README, AGENTS.md and CONTRIBUTING.md. <!-- fresh:skip: routed to TODO_LIST row 32 -->
2. Read, finish and merge the four uncommitted test files and two source edits in the `tests` worktree, or discard them. <!-- fresh:skip: routed to TODO_LIST row 15 -->
3. Read, finish and merge the four uncommitted files in the `api` worktree, or discard them. <!-- fresh:skip: routed to TODO_LIST row 25 -->
4. Review the 23 uncommitted files in the `series-content` worktree (provenance headers, index errata, the markdown index) and merge or discard. <!-- fresh:skip: routed to TODO_LIST row 26 -->
5. Row 27: write the audit-series gate scripts and the flake check, single stream or with one agent. <!-- fresh:skip: routed to TODO_LIST row 27 -->
6. Row 25.1: the README routing box and adopter pointers. <!-- fresh:skip: routed to TODO_LIST row 25 -->
7. Row 28: the independent QC of the 21 reports, at most three reports per agent and three agents at a time. <!-- fresh:skip: routed to TODO_LIST row 28 -->
8. Row 28: the cross-report contradiction pass and the dashboard audit. <!-- fresh:skip: routed to TODO_LIST row 28 -->
9. Row 30: group the upstream findings by owning repo, verify each at its HEAD, file the batches. <!-- fresh:skip: routed to TODO_LIST row 30 -->
10. Row 33: verify the treefmt-versus-templ-freshness contradiction at the go-nix-helpers HEAD and file it. <!-- fresh:skip: routed to TODO_LIST row 33 -->
11. Row 34: draft the containers/image `/var/tmp` issue for the owner's review. <!-- fresh:skip: routed to TODO_LIST row 34 -->
12. Row 24: the preset option passthroughs in go-appkit. <!-- fresh:skip: routed to TODO_LIST row 24 -->
13. Row 22: watch for the preset tag and look at the red Dependabot branch that bumps templ and appkit together. <!-- fresh:skip: routed to TODO_LIST row 22 -->
14. Rows 7, 8 and 9: the `.dockerignore` reproduction, the positive no-Dockerfile proposal, the analyzer Go pin. <!-- fresh:skip: routed to TODO_LIST row 7 -->
15. Row 11: the Nix-OCI ADR. <!-- fresh:skip: routed to TODO_LIST row 11 -->
16. Row 14: the hook paragraph in CONTRIBUTING and README. <!-- fresh:skip: routed to TODO_LIST row 14 -->
17. Row 21: the remaining debts, including a pull of the published image. <!-- fresh:skip: routed to TODO_LIST row 21 -->
18. Row 3: a darwin build, when a macOS host exists. <!-- fresh:skip: routed to TODO_LIST row 3 -->
19. Boot `systemd/app.service` as a system unit once (needs root on a systemd host). <!-- fresh:skip: residual of closed row 19, ROADMAP candidate -->
20. Remove the worktrees and branches under `/home/lars/.cache/gst-wt` once each is merged or discarded. <!-- fresh:skip: housekeeping of this arc, no row -->
21. Final pass: full gate on the last commit, green CI, closing status report. <!-- fresh:skip: closing step of this arc, no row -->

## g) QUESTIONS FOR THE OWNER

1. **The published package.** The proof push created `ghcr.io/larsartmann/app`
   with two tags (`7ni89vl8q0jiq361ng90ww8njmxmi5f0` and `7b7f6f8913be`).
   Keep it as the template's standing image, or delete the package and leave
   the workflow shipped-but-unused? I could not check its visibility: the dev
   machine could not resolve `ghcr.io`, and the `gh` token lacks
   `read:packages`.
2. **Fan-out budget.** Subagents died on the 5-hour usage limit and then on
   the concurrency limit. Should I keep using them (three at a time), or work
   single-stream and accept the longer wall-clock?
3. **Row 6.** The commits `134478f` and `20f2456` on 2026-11-28 declared
   `go 1.27` and reverted it within the same minute. Was that a deliberate
   re-test of the floor ruling (patch pin plus `respect_patch_floor`), or an
   accident? It left the ruling as I set it; I only need to know whether row 6
   counts as settled.
