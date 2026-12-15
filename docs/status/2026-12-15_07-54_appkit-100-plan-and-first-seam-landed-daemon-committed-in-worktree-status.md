# Status 2026-12-15 07:54 — go-appkit to 100/100: plan committed (`007293d`), first seam landed (`fadc8a8`), the auto-commit daemon committed inside the worktree

**Scope line.** This report covers one Crush session, 2026-12-15 ~01:50 to
07:54, on the worktree `/home/lars/projects/go-service-template-appkit-100`
(branch `wt/appkit-utilization-100`, created from master `92c1c4f`); the part
before 03:46 (research pass, baselines, plan design) is compacted out of the
session and is reported from the checkpoint notes. VERIFIED in this session,
each with its command: `date`; `git rev-parse --short HEAD` (`fadc8a8` in the
worktree at 07:51; `92c1c4f` = `origin/master` in the main checkout, re-fetched
06:11 and 06:26); `git log master..HEAD` (two commits, messages read back);
`git status --short` (clean at 07:54 except this report); `go build ./...`,
`go vet ./...`, `go test ./internal/app/ ./internal/api/ ./cmd/... -race
-count=1` (04:33: green except `TestLoad_DeclaresExactlyTheseEnvKeys`, fixed
the same hour); `go test ./internal/app/ -count=1 -p 2` (07:33 and 07:54,
green); `gofmt -l internal/app/` (clean); `golangci-lint run --timeout 30m
./internal/app/...` (07:54: `0 issues`); `python3 scripts/audit-series.py`
(baseline: `audit-series: clean over 21 report(s)`); `docs-gates run .`
(baseline: 9 PASS, cadence FAIL, pre-existing, TODO row 41); `buildflow
--build-mode dev` (baseline: exit 75, `Transient:pipeline.environment_starvation`,
`~/.cache/appkit-100/baseline-buildflow.log`); `uptime` (load 112 → 410 → 136
through the session); `journalctl -u projects-management-automation.service`
(the daemon's four commits into this worktree at 04:51:20). NOT verified: the
19 remaining plan tasks (the 100/100 score does not exist yet — the audit file
still reads 53/100); `-race` on the amended commit (the host sat at load
250-410 while a race link starved for 31 minutes at ~1% CPU; race is deferred
to the G1 buildflow gate, a documented deviation); the first golangci-lint run
(hit the default 5m timeout mid-run; the second, with `--timeout 30m`, is the
one that reported 0 issues); the library-facts research pass (summarized from
the compacted transcript, not re-executed); CI (nothing pushed). HEAD here is
`fadc8a8`, two commits ahead of `origin/master` `92c1c4f`; the working tree
holds only this report.

**The three review questions, up front.** Forgotten: the user's "report back
with a table view" for the plan was skipped — I went from writing the plan
straight into A-2.1; the tables are delivered with this report's chat answer.
Also forgotten twice: run `gofmt`/lint before calling a task done (caught
twice by golines), and check `config.Keys`' documented order instead of
assuming declaration order. Better: the research pass (01:50-03:46) consumed
~2 hours serially in the main context before the first line of code; the
Pareto answer was "the seam is 8 minutes" — executing it first and researching
the rest lazily per task would have landed the 1% slice an hour earlier.
Worse luck than process: the host. Still to improve: everything in plan
phases P1-P6 (19 tasks); the evidence for the research pass lives in a
compacted transcript, not in a durable notes file — A-9.1 must re-derive it;
and this report pushes the docs cadence over its threshold (item d3).

## a) Fully done

1. **The plan is written and committed** (`007293d`,
   `docs/planning/2026-12-15_03-51_SUPERB-appkit-utilization-100.md`, 418
   lines, dprint-formatted): basis and facts with provenance, §1 how to read,
   §2 Pareto slices with real shares (seam = 4.5 of 8.5 missing points; first
   four tasks = 3 points delivered and the rest unblocked; P1+P2 = 7 of 8.5),
   §3 mermaid execution graph (33 edges; every node id checked against its
   edges with awk), §4 the L1 table (21 tasks, 30-100 min each, 925 minutes),
   §5 the L2 table (95 steps, ≤12 min each), gates G0-G4, §6 guardrails
   (anti-Verschlimmbesserung contract), §7 definition of done per phase, §8
   exclusions, §9 execution record.
2. **A-2.1 is landed** (`fadc8a8`): `newService(cfg, ...presetOption)` (nil
   options skipped; `Serve` passes none, so the legs stay env-driven);
   `Config` gains `APP_LOG_FORMAT` (text/json/auto, default auto, mapped to
   the preset) and `APP_METRICS_USER`/`APP_METRICS_PASS` (mapped onto
   `appkit.MetricsConfig`); a half-configured pair is rejected before
   anything binds (`app.metrics_credentials_incomplete`) because core's
   `validate()` only refuses a fully unauthenticated surface. Tests: load
   defaults, every env override, the exact env key list, the two new
   rejections, and the seam contract test (an option reaches the preset
   config, proven through `/metrics`). Verified: build, vet, race test
   (04:33, all four packages), non-race re-run (07:54), gofmt clean,
   golangci-lint `0 issues` (07:54).
3. **Baselines recorded before any change**: `audit-series.py` clean over 21
   reports; `docs-gates run .` 9 PASS + cadence FAIL (pre-existing, TODO row
   41); `buildflow --build-mode dev` exit 75 (`environment_starvation`,
   steps `templ-fmt` and `workspace-build-verify` killed by spawn timeouts,
   log kept).
4. **The research pass on the pinned library surface** (preset v0.1.2 config
   fields and env grammar, `Service.Handle` and the endpoint listing,
   `MetricsConfig.validate`, hooks, `testkit.Serve`/`NoDrainDelay`, the
   security/otel/realtime leg shapes and pairings, cqrs lifecycle, and
   `httpx.WithStatus` at v0.3.0) — read from the module cache at the pinned
   tags; its facts are encoded in the plan's basis and this report's parent
   checkpoint.
5. **The worktree and branch** from master `92c1c4f`; the main checkout is
   clean and equal to `origin/master` (verified 06:11 after the interruption).
6. **The re-grade** of the template at `92c1c4f`: 10.5 of 19 applicable rows
   on the target inventory (~55/100) against the 2026-11-23 snapshot's 53/100
   (9 of 17) — bind+validation and `httpx.Conditional` moved since; the gap
   is 8.5 points of Sum.

## b) Partially done

1. **The goal itself** (`docs/review/libs/go-appkit.md` at 100/100): 2 of 21
   tasks done (A-0.1, A-2.1); the report file is untouched and still reads
   53/100.
2. **A-2.1's living docs**: FEATURES row 60 and the README still describe the
   two-key `Config`; the CHANGELOG entry is owed. Scheduled in A-8.1/A-8.2.
3. **The report-back of both plan tables** to the user: the file has them;
   the chat answer delivers them now (this report's companion message).
4. **`-race` on the final amended commit**: deferred to the G1 gate under
   host starvation (documented deviation from guardrail G0).
5. **The evidence durability**: research facts are summarized in the plan and
   the checkpoint, but A-9.1's citation pass must re-collect every
   `file:line` at the committed HEAD; a notes file under
   `~/.cache/appkit-100/` is planned for that step.

## c) Not started

The 19 remaining plan tasks, in phase order: A-1.1 (route registry seam),
A-3.1 (POST answers 201), A-4.1 (testkit chain test), A-5.1-A-5.4 (security,
otel, realtime, metrics+log-format leg tests), A-7.1/A-7.2 (events wiring
behind `-tags events`, tagged tests, CI step), A-8.1/A-8.2 (units, README,
FEATURES, CHANGELOG, AGENTS, glossary, TODO row 30, upstream intake),
A-9.1/A-9.2 (evidence pass, new `go-appkit.md` snapshot at 100/100),
A-10.1/A-10.2 (dashboard `index.html`, markdown index, audit-series gate),
A-13.1 (QC subagent), A-11.1/A-11.2 (gates, dogfood probe), A-14.1 (ship:
rebase, ff-merge to master, push, watch CI, remove the worktree).

## d) TOTALLY FUCKED UP

1. **The auto-commit daemon committed inside the worktree.** At 04:51:20
   `projects-management-automation.service` made four per-file commits on
   `wt/appkit-utilization-100` — `ba8abf6` (the plan), `e506fc1`
   (`service.go`), `3a707a2` (`service_test.go`), `a9c6d79`
   (`load_test.go`) — with the heuristic message `chore: auto-commit 1
   changed file(s) (heuristic) on wt/appkit-utilization-100`. The project
   AGENTS.md says the daemon commits the main checkout; a worktree under
   `~/projects` is evidently scanned as its own project (journal:
   `project=/home/lars/projects/go-service-template-appkit-100`), so a
   worktree is NOT a shelter from heuristic commits. The branch is private
   and unpushed, so it was rewritten with `git reset --soft master` into two
   detailed commits (`007293d`, `fadc8a8`); the heuristic commits stay
   reachable via the reflog. For the rest of the session: commit immediately
   after each verified unit.
2. **No green baseline gate exists.** `buildflow --build-mode dev` failed
   with exit 75 (`Transient:pipeline.environment_starvation`) on the
   untouched tree at `92c1c4f`, before any of my changes, at load 139-188.
   Every gate result in this session is therefore read as
   findings-only, never as a clean/un-clean diff against green.
3. **The docs cadence gate was red at baseline and this report makes it
   worse**: 15 unarchived reports at the threshold of 15, the oldest 23 days
   against a bar of 21 (TODO row 41); with this file the count is 16. The
   plan's guardrail was "no new status report" — the user's explicit report
   request overrides it, and the cost is one more unarchived report until
   the archive ritual runs.
4. **Host starvation shaped the whole session.** Load 112 → 410 on 32 cores
   (other sessions' builds and race tests); one `go test -race` link starved
   for 31 minutes at ~1% CPU and was killed; a race cycle cost 40+ minutes.
   Consequences: verification dropped to non-race per commit (race deferred
   to the gate), heavy gates must run at `--max-concurrency 2`, and the
   status report itself arrived three hours after it was requested.
5. **Session-level damage.** 115 messages (~202K tokens) were compacted — the
   todo list had to be rebuilt twice and the first answer of the session
   (pre-compaction) claimed "one refresh train behind, TODO row 22 blocked"
   from stale tool reads; that claim was false and was corrected the same
   session. The stale-read phenomenon (early bash outputs showing tip
   `20f2456` and pins v0.12.0) is not root-caused; the mitigation since is a
   GUARD stamp (HEAD + time) on every command whose output is trusted.
6. **My slips, each caught and fixed the same hour**: the env-key list test
   assumed declaration order (`config.Keys` returns sorted keys); the seam
   contract test asserted that `NoDashboard` makes `/health` 404 (it swaps
   the dashboard for core's plain health family — both answer 200;
   `preset.go:87-91`), replaced with the metrics passthrough as the
   observable; one edit was refused because the worktree file had not been
   Viewed first; one test invocation used the nonexistent path
   `./internal/views` (the package lives at `views/`).

## e) WHAT WE SHOULD IMPROVE

1. Routes are registered on `svc.Mux`, so the service's endpoint listing can
   never show them (A-1.1 fixes the seam).
2. A create route answers 200; it should answer 201 Created (A-3.1).
3. The composition root exposed neither log format nor metrics credentials,
   and a lone metrics key would have passed core validation (A-2.1 landed
   the template-side guard; upstream symmetry is an intake item).
4. Both systemd units ship `APPKIT_SECURITY` unset — a production unit boots
   with no security headers (A-8.1 adds `APPKIT_SECURITY=standard`).
5. No test boots the composition root; the three env-switched legs are
   "never exercised" (FEATURES rows 52-54) (A-4.1, A-5.1-A-5.4).
6. The events skeleton is dead code behind a tag whose tests never run in CI
   (A-7.1/A-7.2).
7. FEATURES row 106's test count is stale ("2 tests") (fix on sight in
   A-8.1).
8. The README lacks the two pairings an adopter will trip on: SSE needs
   `Timeouts.WriteTimeout` off or a big value (go-appkit #109), and
   `APPKIT_SECURITY=strict` needs `Config.Security.Origins` set in code
   (A-8.1).
9. AGENTS.md needs the worktree/daemon gotcha (item d1) — planned as a
   net-zero-line edit in the next commit.
10. Process: run every buildflow gate at `--max-concurrency 2` on this host,
    verify per commit without `-race` while the host is starved, and restore
    race-before-commit when it is idle.

## f) Next (50 things, most valuable first)

1. Record the daemon-in-worktree gotcha in AGENTS.md (net-zero lines) and
   the same note in CONTRIBUTING's "Worktree workflow".
   <!-- fresh:skip: in-flight under docs/planning/2026-12-15_03-51_SUPERB-appkit-utilization-100.md task A-8.2, brought forward -->
2. A-1.1: the route registry seam — `internal/routing.Registrar`,
   `routingtest` double, `api.Register`/`views.Mount` through `svc.Handle`,
   summaries recorded. <!-- fresh:skip: in-flight, plan task A-1.1 -->
3. A-3.1: `httpx.WithStatus(http.StatusCreated, ...)` on the POST example.
   <!-- fresh:skip: in-flight, plan task A-3.1 -->
4. A-4.1: the full-chain test through `testkit.Serve` (first consumer of the
   seam, `NoDrainDelay`, Server-Timing, JSON, 201, 404, `/metrics` 404).
   <!-- fresh:skip: in-flight, plan task A-4.1 -->
5. A-5.1: security leg tests (standard via env, strict rejection, strict with
   origins). <!-- fresh:skip: in-flight, plan task A-5.1 -->
6. A-5.2: otel leg tests (env on, one server span via the stdout exporter).
   <!-- fresh:skip: in-flight, plan task A-5.2 -->
7. A-5.3: realtime leg tests (one event under `NoTimeout`, env-mounted
   stream). <!-- fresh:skip: in-flight, plan task A-5.3 -->
8. A-5.4: metrics 401/200 + `appkit_build_info`, log-format rejections.
   <!-- fresh:skip: in-flight, plan task A-5.4 -->
9. A-7.1: events wiring behind `-tags events` (`events.New(ctx, dsn)`,
   `wireEvents`, hooks + ready check). <!-- fresh:skip: in-flight, plan task A-7.1 -->
10. A-7.2: tagged tests, CI "Test (events tag)" step, README command,
    smoke-inventory row. <!-- fresh:skip: in-flight, plan task A-7.2 -->
11. A-8.1: `APPKIT_SECURITY=standard` in both units with its comment; README
    framework surface, repo map, verify block; FEATURES rows 46, 52-54, 60,
    88, 106-108 and the row-count line. <!-- fresh:skip: in-flight, plan task A-8.1 -->
12. A-8.2: CHANGELOG under Unreleased; AGENTS gotchas (worktree/daemon,
    testkit `NoDrainDelay`, `config.Keys` order) net-zero; glossary
    (`Registrar`, `Leg test`); TODO row 30 remainder; upstream intake rows.
    <!-- fresh:skip: in-flight, plan task A-8.2 -->
13. A-9.1: the evidence pass at the committed HEAD (citations, version
    facts, not-applicable proofs, score derivation) with notes under
    `~/.cache/appkit-100/`. <!-- fresh:skip: in-flight, plan task A-9.1 -->
14. A-9.2: the new `docs/review/libs/go-appkit.md` snapshot (100/100,
    supersession note, replayed verify block).
    <!-- fresh:skip: in-flight, plan task A-9.2 -->
15. A-10.1: dashboard `index.html` sync (rank, findings notes, refresh-train
    cells, method addendum) + headless Firefox render.
    <!-- fresh:skip: in-flight, plan task A-10.1 -->
16. A-10.2: `docs/review/libs/README.md` row + `python3 scripts/audit-series.py`
    clean. <!-- fresh:skip: in-flight, plan task A-10.2 -->
17. A-13.1: the read-only QC subagent (zai/glm-5.3-flash; on one provider
    failure stop and ask) and its corrections as errata.
    <!-- fresh:skip: in-flight, plan task A-13.1 -->
18. A-11.1: gates — build, vet, race (default + `-tags events`), `buildflow
    --build-mode dev --max-concurrency 2`, `docs-gates run .`, smoke checks,
    `nix build .#checks.x86_64-linux.systemd-unit-verify`.
    <!-- fresh:skip: in-flight, plan task A-11.1 -->
19. A-11.2: `scripts/probe.sh` (+ `--edge`) on the built binary; record the
    outputs in the plan's execution record.
    <!-- fresh:skip: in-flight, plan task A-11.2 -->
20. A-14.1: rebase the branch, `git merge --ff-only` into master, push, watch
    CI with `gh`, remove the worktree.
    <!-- fresh:skip: in-flight, plan task A-14.1 -->
21. Deliver the final chat report: both plan tables, the new score, the
    cadence caveat. <!-- fresh:skip: in-flight, plan task A-14.1 -->
22. Record the preset's `NoDashboard` swap fact (dashboard vs core's health
    family at `/health`) where the next reader will look — AGENTS.md gotcha
    or the audit report. <!-- fresh:skip: in-flight, plan task A-8.2 -->
23. Upstream intake: preset `Config` has no `Listener`, `LogHandler` or
    `Endpoints` passthrough at v0.1.2 (four N/A rows in the re-audit).
    <!-- fresh:skip: routed to TODO_LIST, the "Upstream intake" row 30 -->
24. Upstream intake: core's `MetricsConfig.validate` accepts a half
    user/pass pair (the template guards it).
    <!-- fresh:skip: routed to TODO_LIST, the "Upstream intake" row 30 -->
25. Upstream intake: the daemon scans linked worktrees as projects
    (projects-management-automation; file or record per the owner's answer).
    <!-- fresh:skip: routed to TODO_LIST, the "Upstream intake" row 30 -->
26. Keep the SSE-vs-WriteTimeout pairing (go-appkit #109) visible in the
    README's realtime section. <!-- fresh:skip: in-flight, plan task A-8.1 -->
27. Annotate this status report once its items resolve (docs-health
    ANNOTATE, not a rewrite). <!-- fresh:skip: routed to TODO_LIST, the "Docs cadence" row 41 -->
28. Run the cadence ritual: annotate + archive the resolved reports so the
    unarchived count drops back under the threshold (TODO row 41; scope is
    one of this report's questions). <!-- fresh:skip: routed to TODO_LIST row 41 -->
29. Next appkit stamp: adopt the preset `[Unreleased]` passthroughs
    (`Config.Endpoints`, the `APPKIT_UI` appshell leg) and re-stamp.
    <!-- fresh:skip: routed to TODO_LIST, the "Upstream intake" row 30 -->
30. Once preset ships the endpoint-listing passthrough, assert the route
    registry's summaries against a real `/endpoints` response.
    <!-- fresh:skip: routed to TODO_LIST, the "Upstream intake" row 30 -->
31. Watch CI's `nix-image` job after the push (the local image smoke is
    skipped under host starvation; the plan's exclusion §8 names it).
    <!-- fresh:skip: in-flight, plan task A-14.1 -->
32. After the merge, annotate the two plan tables in
    `docs/planning/2026-11-24_09-05_fleet-hardening-pareto-plan.md`'s
    successor format only if the fleet plan format changes — otherwise no
    action (guard against double bookkeeping).
    <!-- fresh:skip: no action owed, guard note -->
33. Verify `go.mod` moves only packages of modules already in the graph to
    direct (otel, realtime, go-sse, error-family is already direct); run
    `buildflow -s gomod-check --fix` and confirm `vendorHash.nix` stays.
    <!-- fresh:skip: in-flight, plan tasks A-5.1-A-5.4 -->
34. Confirm `scripts/probe.sh` stays truthful after A-3.1 (it asserts POST
    `/healthz` = 200 and has no `/api/examples` assertion; verified 05:29).
    <!-- fresh:skip: in-flight, plan task A-11.2 -->
35. Keep AGENTS.md at 225 lines or fewer while adding item 21 (net-zero
    edits). <!-- fresh:skip: in-flight, plan task A-8.2 -->
36. Record `NoDrainDelay` for preset-built services in the testing gotchas
    (A-8.2). <!-- fresh:skip: in-flight, plan task A-8.2 -->
37. Update `docs/DOMAIN_LANGUAGE.md` with `Registrar` and `Leg test` (A-8.2).
    <!-- fresh:skip: in-flight, plan task A-8.2 -->
38. After landing, re-run `python3 scripts/audit-series.py` and
    `docs-gates run .` in the main checkout (the branch's gates prove the
    branch, the landing proves master). <!-- fresh:skip: in-flight, plan task A-11.1 -->
39. Push discipline: `git fetch` + `git status -sb` immediately before the
    history-touching steps of A-14.1 (another actor pushed from this
    checkout once before). <!-- fresh:skip: in-flight, plan task A-14.1 -->
40. If the host is still loaded at gate time, run the buildflow gate with
    `--max-concurrency 2` and read the findings section, not just the exit
    code. <!-- fresh:skip: in-flight, plan task A-11.1 -->
41. Keep the evidence directory `~/.cache/appkit-100/` (baseline log,
    graph.mmd, commit scripts) out of the repo; nothing there is a
    deliverable. <!-- fresh:skip: no action owed, hygiene note -->
42. Restore race-before-commit once the host is idle (deviation logged in
    item b4). <!-- fresh:skip: routed to TODO_LIST, the "Docs cadence" row 41's gate run -->
43. When A-7.2 lands, add the tagged test command to
    `scripts/docs-command-smoke.sh`'s RUN_SAFE inventory.
    <!-- fresh:skip: in-flight, plan task A-7.2 -->
44. When A-8.1 lands, run `bash scripts/docs-command-smoke.sh --self-test`
    (the FEATURES row-count line is gated).
    <!-- fresh:skip: in-flight, plan task A-8.1 -->
45. When A-10.1 lands, render `docs/review/libs/index.html` headless in
    Firefox and look at it (no chromium on this host).
    <!-- fresh:skip: in-flight, plan task A-10.1 -->
46. Before A-9.2, pin the exact score arithmetic (Sum/A per the gate's
    parser) against the drafted 19-row inventory.
    <!-- fresh:skip: in-flight, plan task A-9.1 -->
47. Before A-13.1, confirm the z.ai subagent budget is not at its five-hour
    limit (the 2026-12-01 fallback chain is on record; one failure = stop
    and ask). <!-- fresh:skip: in-flight, plan task A-13.1 -->
48. Keep the worktree's untracked report files committed within minutes
    (the daemon's sweep interval is unpredictable: 15 minutes of
    `batch queue full` retries, then a burst).
    <!-- fresh:skip: routed to TODO_LIST, the "Upstream intake" row 30 (pma) -->
49. If CI goes red on the pushed master, triage before removing the
    worktree (the worktree is the fix location).
    <!-- fresh:skip: in-flight, plan task A-14.1 -->
50. After A-14.1, archive-or-annotate this report in the same session it
    resolves (the cadence gate counts it otherwise).
    <!-- fresh:skip: routed to TODO_LIST row 41 -->

## g) Questions I cannot answer myself

1. **The cadence ritual.** The docs cadence gate was already red before this
   session (15 unarchived reports at the threshold, the oldest 23 days; TODO
   row 41) and this report makes it 16. Should I run the annotate + archive
   ritual inside this task (adds roughly 60-90 minutes before the audit
   work), or leave it as its own task and ship this session with the gate
   red?
2. **Snapshot policy for the re-audit.** The plan replaces
   `docs/review/libs/go-appkit.md` in place with the 2026-12-15 snapshot
   (the 2026-11-23 one stays retrievable at
   `git show 92c1c4f:docs/review/libs/go-appkit.md`; the audit-series gate
   requires exactly 21 reports). Do you want the superseded report kept in
   the tree as well (for example `docs/review/libs/archived/`), which means
   touching the gate's count and the index's semantics?
3. **Upstream filings.** Should this session file the new findings as
   issues — go-appkit (no `preset.Config` passthrough for `Listener`,
   `LogHandler`, `Endpoints` at v0.1.2; a half-configured metrics pair
   passes core's `validate()`) and projects-management-automation (the
   daemon commits inside linked worktrees under `~/projects`) — or only
   record them in `docs/review/UPSTREAM_INTAKE.md` for a later filing
   session, as the plan's guardrail assumed?
