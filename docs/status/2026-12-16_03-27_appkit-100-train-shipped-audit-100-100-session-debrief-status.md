# Status: appkit-100 train shipped — audit 53→100, two CI runs green, plus the session debrief you asked for

> **Scope.** VERIFIED this session (2026-12-15 06:26 → 2026-12-16 03:27): every
> claim below traces to a command run in this session — `go test` both trees
> (default and `-tags events`, `-race`), `go vet`, `gofmt -l`, buildflow dev
> mode (twice full, plus per-step finding runs), `docs-gates run .`,
> `scripts/audit-series.py`, `scripts/docs-command-smoke.sh --self-test`,
> `scripts/systemd-smoke.sh` (PASS), `scripts/probe.sh` full + `--edge` (clean
> on the nix-built binary whose `/version` stamp equals the pushed commit),
> flake checks `systemd-unit-verify` and `ci-nix-out-links`, headless-Firefox
> render of the dashboard, the QC subagent's independent pass, and CI runs
> 49625678573 (success, 3m18s, incl. the new `Test (events tag)` step) and
> 49629070812 (success, 4m15s). NOT verified, honestly: the image smoke
> (`scripts/image-smoke.sh` / `container-structure`) did NOT run this train —
> buildflow's earlier interrupted runs never reached it and I did not run it
> standalone; the unexplained race-battery failure (§d4) passed on rerun and
> was never root-caused; the FlakeHub auth warning in CI logs was seen, not
> investigated; the pma daemon's internals were not re-read (its behavior was
> observed, five folds); no fresh adopter scaffold (clone → rename → probe)
> was exercised against the new surface. Report written at HEAD
> `bc973d6` (2026-12-16 03:28).

## a) FULLY DONE

The whole utilization plan (21 L1 tasks / 95 L2 steps) executed to the end and
shipped. Master `92c1c4f` → `bc973d6`, 17 commits, pushed, CI green twice, the
worktree and branch removed, the plan's §9 execution record appended.

1. **Plan** `007293d` — Pareto breakdown, L1/L2 tables, mermaid graph.
2. **A-2.1 options seam** `fadc8a8` — `presetOption` on `newService`,
   `APP_LOG_FORMAT`, the `APP_METRICS_USER/PASS` pair with the
   `app.metrics_credentials_incomplete` rejection (core accepts a half pair;
   the template does not).
3. **A-1.1 registry seam** `812e745` — `internal/routing.Registrar`,
   `routingtest` double, `api.Register`/`views.Mount` through `svc.Handle`
   with summaries; bad patterns surface as wrapped errors, not panics.
4. **A-3.1** `51ae424` — the create example answers **201 Created** via
   `httpx.WithStatus`.
5. **A-4.1** `79eb470` — full-chain test walking every route through the real
   middleware stack (`testkit.Serve`, `NoDrainDelay`).
6. **A-5.1–A-5.4** `db7f508` — ten leg tests: security standard/strict (env +
   origins, the #84 fail-fast, 403 `ORIGIN_REJECTED`), the 1 MiB limit's real
   surface (**400 `bind.unreadable_body`** on bind routes — a discovery the
   plan's 413 guess corrected), otel env boot + one stdout-exporter span,
   realtime broadcast under `NoTimeout` (the #109 pairing) + env mount,
   metrics 401/200 with `appkit_build_info`, log-format grammar.
7. **A-7.1/A-7.2** `bf3d207`/`aca48a0` — the event skeleton wired into
   `app.Serve` behind `-tags events` (StartHook projections, ready check on
   /readyz, shutdown hook, `APP_EVENTS_DSN`), tagged tests, CI step.
8. **A-8.x living docs** `a17e290` — both systemd units ship
   `APPKIT_SECURITY=standard`; README (surface, repo map, verify block with
   201/metrics/tagged tests); FEATURES (51 rows, 41 FULLY_FUNCTIONAL, leg
   evidence, wired cqrs row); CHANGELOG entry; AGENTS preset facts; glossary
   `Registrar`/`Leg test`; TODO row 30 amended.
9. **A-9/A-10 re-audit** `c92802f`/`1440476` — `docs/review/libs/go-appkit.md`
   replaced at **100/100** (19/19 applicable fully leveraged, 10 N/A with
   reasons + flip triggers, supersession note, verify block replayed);
   dashboard rank 1, five issue cards carry dated resolution notes, train
   cells DONE; markdown index agrees; `go mod tidy` promoted otel/realtime/
   go-sse to direct requires.
10. **A-13.1 QC** `a12c094` — a read-only subagent re-derived the score,
    checked every citation, swept the intake and the dashboard; 3 corrections
    applied as dated errata (the missing intake rows, "current" overstating
    six newer submodule minors, two region bounds); the dashboard's rank-1
    row moved to the top of the tbody.
11. **Gate findings fixed** `a12c094` — `legs_test.go` split (164 + 260
    lines), `routes_test.go` split (315 + 51), AGENTS.md compressed 235→220
    without losing a fact, `.mypy_cache` removed.
12. **Gates at ship** — buildflow dev: the only error-level finding is the
    accepted docs-cadence gate; everything else green.
13. **A-11.2 dogfood** — probe full + `--edge` clean on the nix-built binary;
    `systemd-smoke` PASS (READY, four watchdog pings, STOPPING, five drain
    phases, clean exit).
14. **A-14.1 ship** — ff-merge, push, CI green (49625678573 with the events
    tag step, 49629070812), worktree + branch removed, execution record
    `bc973d6`.

## b) PARTIALLY DONE

1. **Upstream intake filing** — the three new findings are recorded as
   `open` rows in `docs/review/UPSTREAM_INTAKE.md` per your standing default
   (record only, no filing), but the verify-before-filing pass at the owning
   repos' HEADs has not run, so nothing is filed upstream.
2. **Dogfood probe coverage vs the new surface** — `scripts/probe.sh` is
   clean, but its matrix predates the train: it never asserts the POST 201,
   never exercises `/metrics` behind Basic Auth, never mounts a leg. The
   chain/leg tests cover all of that; the probe (the adopter-facing proof)
   does not.
3. **Image smoke** — not run this train (see scope). The image path
   (`app-image`, `image-smoke.sh`) is untouched by the code changes, but the
   ritual says prove it; the last proof is 2026-12-03 (public pull-back).
4. **TODO harvest** — this report's §f is HARVEST input; TODO_LIST.md has NOT
   been updated from it yet (row 30 was amended mid-train; rows 38-39/41
   unchanged).
5. **Docs cadence** — this report makes the unarchived count **17** against
   the 15 threshold (row 41): the ritual (ANNOTATE + ARCHIVE) has not run;
   the gate got worse because of my own two reports today.
6. **AGENTS.md compression** — 220/220 lines, but the `journalctl -u pma …`
   triage fact was demoted to a "Details: TODO rows 38-39" pointer; the
   immediate command is gone from the file an agent actually reads first.
7. **The six newer submodule minors** (errorpages v0.1.4, health v0.4.0, otel
   v0.4.1, realtime v0.2.1, security v0.3.1, systemd v0.2.1) — named in the
   report's Latest-tag row; deliberately unpinned, awaiting the next preset
   tag.
8. **`.mypy_cache`** — the directory buildflow's mypy step creates and the
   structure linter then flags was removed with `trash`, but no exclude was added: it
   will reappear on the next mypy run and the finding will return.
9. **Preset `[Unreleased]` adoption** (`Config.Endpoints`, `APPKIT_UI` leg) —
   documented as the next train's payload; nothing started.

## c) NOT STARTED

1. Filing the three new upstream issues (needs the verify-before-filing
   pass; your default says park in the intake).
2. The cadence ritual itself (ANNOTATE the 17 live reports, archive the
   resolved ones, manifest + README table sync).
3. `probe.sh` extension (201 assertion, metrics leg, maybe a tagged-tree
   probe variant).
4. Image smoke on this train's image.
5. A fresh-adopter dogfood (clone → rename → build → probe) proving the
   rename instructions still hold with the registry seam and the new env
   keys.
6. FlakeHub auth warning triage (CI log noise, pre-existing).
7. TODO_LIST harvest of §f below.

## d) TOTALLY FUCKED UP

1. **I shipped a false provenance claim.** The re-audit's Gaps preamble said
   every upstream item "lives in UPSTREAM_INTAKE.md" — but the three rows it
   referenced had never been written: my first multiedit failed on the
   read-first guard and I never re-issued it; the TODO row 30 text landed
   while the intake rows did not. Two commits carried the lie for ~2.5 hours
   until the QC subagent caught it. Worst failure of the session: an audit
   report whose own cross-reference was fabricated by omission.
2. **The sed truncation broke the file twice.** After the import edit shifted
   line numbers, I truncated `legs_test.go` by stale arithmetic — cut into a
   doc comment (169), then cut the closing brace (164), and only noticed via
   vet failures. I computed line numbers against a file I had just edited.
3. **`$?` after a pipe masked the buildflow exit code** — `buildflow … | tail;
   echo $?` reports tail's status. This exact trap is documented in the
   session's own notes (no PIPESTATUS in the bash tool; redirect to a file
   instead), and I walked into it anyway on the first dev-gate run.
4. **A race-battery FAIL was destroyed and left unexplained** — the 0CC job's
   `tail -1` kept only `FAIL`; the rerun passed. I cannot say what failed or
   whether it was load, timing, or a real flake. The evidence is gone.
5. **I ran a commit in parallel with the edit it depended on** — the edit
   tool refused (dprint had touched the file), the chained commit ran anyway,
   and master briefly carried a FEATURES row count the self-test had already
   called wrong. Needed a follow-up amend on the unpushed branch. Dependent
   steps must be sequential.
6. **`legs_test.go` was born oversized** — 412 lines against a 350-line cap
   that has existed all along; the split was avoidable rework caused by
   writing a new file past a known gate instead of splitting by leg from the
   start.
7. **The commit message said "without losing a fact"** while the AGENTS
   compression did drop one immediate fact (the journalctl command) to a
   pointer. The compression was right; the sentence overstated it.

## e) WHAT WE SHOULD IMPROVE

1. **Verify a provenance claim by listing the target, not by remembering
   writing it.** The intake failure was a memory-vs-disk divergence the QC
   caught because it re-listed the file. Rule: every "lives in X" claim gets
   a `grep` at write time.
2. **Never truncate by hand-counted line numbers after an edit** — use the
   edit/lsp tools, or recompute from a fresh `grep -n` in the same command.
3. **Capture exit codes into files, never through pipes**; keep failing
   output whole (`-v` full log to a file), especially for anything that might
   be a flake — an unexplained red must stay explainable.
4. **Sequence dependent operations** (edit → verify → commit). The parallel
   commit race cost an amend; one `&&` between the steps costs nothing.
5. **Write new test files under the file-size caps from the start** — split
   by leg/domain as they are authored, not after the gate names them.
6. **Run the QC pass BEFORE the dashboard/index sync**, not after: the QC
   corrections touched the report AND the dashboard; doing QC first would
   have avoided the second dashboard edit.
7. **Make the audit-series gate part of the pre-commit loop for report
   edits** (it was, and it worked) — keep that; extend the same discipline to
   the freshness markers of status reports (this one carries skip markers on
   §f so the freshness gate stays honest).
8. **Root-cause, don't symptom-clear**: `.mypy_cache` needs an exclude in
   `.buildflow.yml` (or a mypy cache_dir outside the repo), else the finding
   returns on every python-touching run.
9. **The probe should grow with the surface it certifies** — a 201 assertion
   and a metrics leg belong in `scripts/probe.sh` before the next train.
10. **Fold daemon commits immediately** — worked (five folds), but two of the
    five happened because I batched edits for minutes before committing; the
    "commit within seconds of the last test" rule was honored most of the
    time and the folds were cheap. Keep honoring it; batch less.

## f) Up to 50 things to get done next (HARVEST input — most are ROADMAP fuel)

<!-- fresh:skip: forward-looking suggestions, not claims about the current tree -->

**Immediate (this repo, small):**

1. Run the docs-health ANNOTATE + ARCHIVE ritual on the 17 live reports (row
   41); this report and the 07-54 report are the newest candidates.
2. Harvest §f into TODO_LIST.md / ROADMAP.md (the freshness gate skips these
   markers; the rows must land in living docs).
3. Extend `scripts/probe.sh`: assert POST /api/examples → 201; add a metrics
   leg (401 anonymous, 200 + `appkit_build_info` behind Basic Auth).
4. Add a `.buildflow.yml` exclude (or an out-of-repo mypy cache dir) so the
   structure linter stops flagging `.mypy_cache`.
5. Image-smoke this train's image (`nix build
   .#checks.x86_64-linux.image-smoke-archive` + `scripts/image-smoke.sh`).
6. Restore the journalctl triage command to AGENTS.md when the next
   compression frees a line (or swap it for the probe-port bullet).
7. Re-run the 0CC-style race battery with a saved full log to close the
   unexplained-FAIL question (or accept it as load noise and note that in
   the record).
8. ~~Add a fresh-adopter dogfood script (clone → rename → build → probe) and
   run it once against the new surface.~~ done 2026-12-25 at `9de9ba1`:
   `scripts/adopter-smoke.sh` (added at `d99649e`), both modes CLEAN; the
   evidence is in the report `2026-12-25_18-00_brand-kit-shipped-rename-flow-repaired-adopter-smoke-clean-self-review-status.md`.
9. Consider a `-tags events` probe variant so the tagged binary gets the same
   endpoint matrix proof.
10. Update the dashboard's "Already excellent" card for the registry seam and
    the tagged wiring (it predates the train).

**Upstream (needs verify-before-filing first):**
11. Verify + file: no `Listener`/`LogHandler` passthrough on `preset.Config`.
12. Verify + file: no `Endpoints` passthrough on `preset.Config` (the
unreleased HEAD already has it — file as "ship it in a tag").
13. Verify + file: core `MetricsConfig.validate` accepts a half Basic Auth
pair.
14. Chase the SSE WriteTimeout pairing upstream (#109/go-sse #19 still open).
15. Track preset v0.1.3 for the six submodule minors + `Config.Endpoints` +
`APPKIT_UI`; stamp in one ritual when it tags.
16. pma: worktree scanning (daemon commits inside linked worktrees) — needs
an issue with the 2026-12-15 evidence.
17. pma rows 38-39 (build-gate failure + starvation) remain parked.

**Tests/quality:**
18. Race-battery `-count=5` soak on the realtime leg (the SSE timing path is
the newest and least soaked).
19. A test that pins `svc.Handle`'s panic-free error path end-to-end through
`newService` (today only the seam test covers the registrar side).
20. Snapshot test for the endpoint listing output (summaries rendered), so
the "served AND listed" claim is pinned on the listing side too.
21. Coverage read after the splits (legs 164/260, routes 315/51) — confirm
`internal/api` is still ~100% and `internal/app` did not lose the
stream-test coverage in the move.
22. `chain_test.go` grew to 146 lines with the 201 assertion — keep an eye on
the 350 cap as legs grow.
23. Table-drive the leg env-grammar tests if a fourth leg arrives.
24. Add `TestLoad_RejectsHalfMetricsCredentials` parity at the Load layer (it
exists at newService; the env-grammar row claims both).
25. Wire `golangci-lint`'s `bodyclose`-style check for the probe script's
curl usage (manual audit only today).

**Docs:**
26. ~~README "Verify" block: add the `--edge` probe invocation.~~ done at `c58140b`
27. FEATURES: the metrics row cites only the leg test — add the probe leg
once #3 lands.
28. CONTRIBUTING: the dogfood contract should mention the 201 + metrics
probe legs once they exist.
29. DOMAIN_LANGUAGE: add `Bind surface` (400 `bind.unreadable_body` vs the
typed 413) — the distinction was the session's best discovery and is
only in test comments.
30. CHANGELOG: the 2026-12-15 entry says "the create example answers 201" —
fine; add the bind-surface discovery when #29 lands.
31. AGENTS.md is at exactly 220/220 — the next fact needs a trade; decide
which bullet retires.
32. docs/review/UPSTREAM_INTAKE.md: date-stamp the three new rows' evidence
(they cite this session; add file:line evidence for the filing pass).
33. Mark the 2026-11-23 go-appkit snapshot's errata convention in the
dashboard's method section (it references "the index author"; the
re-audit addendum covers it — check it reads cleanly).

**Fleet/infra:**
34. FlakeHub auth warning: either register or silence the step in CI.
35. `nix run .#app-image-load` remains unproven (podman socket failure
documented) — decide retire-or-fix.
36. The `image-push.yml` `v*` trigger has never fired — decide whether the
repo should cut a `v*` tag to exercise the publish path.
37. Public image pull-back ritual (last 2026-12-03) — schedule one after the
next image change.
38. pma daemon: batch-deletion inside `min_commit_interval` (#357) still
risks silent work loss in OTHER repos; the fold recipe is in AGENTS.
39. The bash tool's PIPESTATUS gap: keep the redirect-to-file pattern in the
session notes (it bit twice today).
40. Consider `buildflow --step-timeout test-race=15m` as a committed default
in `.buildflow.yml` so the first dev run on a quiet machine does not
false-fail at 15s.

**Bigger (ROADMAP fuel):**
41. Adopt preset `Config.Endpoints` on the next train (the registry seam
already feeds it).
42. Evaluate the `APPKIT_UI` appshell leg for a templ page upgrade path.
43. otel: consider a collector-less metrics exporter demo (the leg test
proves traces only).
44. cqrs: the audit trail flips at the first real command — design the first
command deliberately or delete the skeleton.
45. security: a strict-origins-on-a-page-route test (the 403 path is tested
on JSON only).
46. httpx: WriteDeadline/Negotiate flip triggers are documented; wire one
when a route needs it, not before.
47. testkit: propose upstream a `NoDrainDelay` preset helper so every
consumer stops hand-setting it (library-deep-dive candidate).
48. Error-family: the `LogError` re-exported-but-unused finding (intake row)
intersects the events wiring's new log surface — review together.
49. Re-run the fleet library audit series' go-appkit report only when preset
v0.1.3 tags (the report's own re-review trigger).
50. Decide the v0.1.2 → adopter story: cut a template release tag so
adopters can pin a revision instead of a moving master.

## g) The 3 questions I cannot answer myself

1. **Archive scope for the cadence ritual:** all 17 live reports in one pass
   (annotate resolved items, archive, rebuild the manifest), or only the
   pre-2026-12-15 ones, leaving today's two live because you are actively
   reading them? The threshold math changes depending on your answer.
2. **The six submodule minors:** hand-pin them now (breaking the no-hand-edits
   -between-stamps ritual on purpose, with a dated exception note) or hold
   for preset v0.1.3 as the report recommends? A security fix hiding in one
   of those minors would change the answer.
3. **Probe policy:** should `scripts/probe.sh` grow with the surface (201 +
   metrics + tagged variant, items 3/9), or is the probe a frozen regression
   baseline whose growth belongs only in the Go tests? The dogfood contract
   in CONTRIBUTING currently implies the former.

WAITING FOR INSTRUCTIONS.
