# Plan — go-appkit utilization to 100/100, honestly (go-service-template)

**Created:** 2026-12-15 03:51 CET · Crush (pareto-planning pass, full execution
mode) · basis: the go-appkit utilization audit
[docs/review/libs/go-appkit.md](../review/libs/go-appkit.md) (snapshot of
2026-11-23, score 53/100 at `d6475c8`), the tree at `92c1c4f` (master, clean),
the pinned appkit tuple (preset v0.1.2, core v0.14.0, httpx v0.3.0, cqrs
v0.11.0, config v0.1.2, tagged on origin), go-appkit HEAD `24cafa72b`
(2026-12-11), [FEATURES.md](../../FEATURES.md), [TODO_LIST.md](../../TODO_LIST.md)
and [the previous Pareto plan](2026-11-24_09-05_fleet-hardening-pareto-plan.md).

> This plan orders work; the audit report is the deliverable. The score is
> `round(100 x Sum / A)` over the report's own capability inventory (fully
> leveraged 1, partially used 0.5, missed 0; a reasoned not-applicable row
> leaves the denominator). A 100 is accepted only when every applicable row is
> fully leveraged **and** a command in the report's verify block proves it.

## 1. How to read this

| Layer | Unit                                       | Horizon         |
| ----- | ------------------------------------------ | --------------- |
| L1    | One focused work session, 30-100 minutes   | The table in §4 |
| L2    | One uninterrupted step, at most 12 minutes | The table in §5 |
| Phase | A dependency gate (P1-P6)                  | The graph in §3 |

Rules that make the estimate honest:

- A task is done when its evidence is written down (command output, file:line,
  or a green gate), not when the code compiles.
- Any task that exceeds its ceiling is split before it is started, and this
  file is updated in the same commit.
- An L1 estimate exceeds the sum of its L2 steps on purpose: the difference is
  verification, the commit, and switching cost.
- The host is saturated by other sessions (load 150-190 on 32 cores at
  2026-12-15 03:13; the baseline gate lost two steps to spawn starvation), so
  every heavy gate runs with `--max-concurrency 2` and wall-clock times say
  nothing about the estimates.

Work items behind the tasks:

| Item | What it is                                                               |
| ---- | ------------------------------------------------------------------------ |
| W1   | Route registry seam (`svc.Handle` instead of `svc.Mux`)                  |
| W2   | `presetOption` seam on `newService` plus `LogFormat` and metrics config  |
| W3   | `httpx.WithStatus`: the POST example answers 201 Created                 |
| W4   | One full-chain test through `testkit.Serve`                              |
| W5   | Leg tests: security, otel, realtime, metrics, log format                 |
| W6   | Production security posture in both systemd units                        |
| W7   | Event-sourcing wiring behind `-tags events`                              |
| W8   | Living docs: README, FEATURES, CHANGELOG, AGENTS, glossary, TODO, intake |
| W9   | The re-audit report (new snapshot, 100/100)                              |
| W10  | Dashboard and markdown index sync                                        |
| W11  | Gates (Go, buildflow, docs-gates, smoke checks, unit-verify)             |
| W12  | Dogfood probe on the built binary                                        |
| W13  | Independent QC of the report                                             |
| W14  | Commits, fast-forward master, push, CI                                   |

## 2. What actually moves the needle

Re-graded at `92c1c4f` on the inventory this plan will ship (19 applicable
rows: the 17 of the 2026-11-23 report plus the route registry, the httpx
success-status override and the log-format passthrough), the template scores
10.5 of 19 today (55/100): bind + validation and `httpx.Conditional` moved
since the snapshot, everything else did not. The gap is 8.5 points of Sum.

### The 1% that delivers 51%

**A-2.1's `presetOption` seam** (eight minutes, about 1% of the effort): one
variadic parameter on `newService`. 4.5 of the 8.5 missing points (53%) cannot
move without it, because the testkit chain test, the three leg tests, the
metrics test and the event wiring all need to hand the preset a test timeout,
a leg or a hook through the same composition root adopters run.

### The 4% that delivers 64%

The seam plus the two cheap canonical moves: **A-1.1** (route registry seam),
**A-3.1** (201 Created through `httpx.WithStatus`) and **A-4.1** (the testkit
chain test). 138 minutes, 15% of the effort: 3.0 points delivered, and with the
seam all 8.5 are delivered or unblocked. This slice also carries the two
adopter-visible corrections (routes that `/endpoints` will list, a create
route that answers like one).

### The 20% that delivers 80%

Phases P1 + P2: both seams, both httpx examples, the chain test and every leg
test (335 minutes, 36% of the effort) deliver 7.0 of 8.5 points (82%).

### The other 20% (to reach 100%)

- **P3** the event wiring (+1.5 points; the score is complete) and its CI step.
- **P4** the living docs: without them the legs are proven but nobody can find
  the posture, the pairings or the new env keys.
- **P5** the proof and the record: evidence pass, the new snapshot, dashboard,
  index. The number exists only once it is written, gated and read by a second
  reviewer.
- **P6** gates, probe, commits, push and CI: the external truth.

## 3. Execution graph

Edges mirror the `Depends on` column in §4. Gates: G0 = both test trees green
(A-7.2), G1 = buildflow read (A-11.1), G2 = report and dashboard agree with the
gate (A-10.2), G3 = QC (A-13.1).

```mermaid
flowchart TD
  subgraph P1["P1 - seams"]
    A21["A-2.1 presetOption seam + config"]
    A11["A-1.1 route registry seam"]
    A31["A-3.1 WithStatus 201"]
  end

  subgraph P2["P2 - proofs"]
    A41["A-4.1 testkit chain test"]
    A51["A-5.1 security leg tests"]
    A52["A-5.2 otel leg tests"]
    A53["A-5.3 realtime leg tests"]
    A54["A-5.4 metrics + log format tests"]
  end

  subgraph P3["P3 - wiring"]
    A71["A-7.1 events wiring behind the tag"]
    A72["A-7.2 tagged tests + CI step"]
  end

  subgraph P4["P4 - living docs"]
    A81["A-8.1 units, README, FEATURES"]
    A82["A-8.2 CHANGELOG, AGENTS, glossary, TODO, intake"]
  end

  subgraph P5["P5 - the audit"]
    A91["A-9.1 evidence pass at the committed HEAD"]
    A92["A-9.2 new snapshot go-appkit.md"]
    A101["A-10.1 dashboard index.html"]
    A102["A-10.2 markdown index"]
    A131["A-13.1 QC subagent"]
  end

  subgraph P6["P6 - gates and ship"]
    A111["A-11.1 gates"]
    A112["A-11.2 dogfood probe"]
    A141["A-14.1 commits, ff-merge, push, CI"]
  end

  A01["A-0.1 this plan"] --> A91
  A21 --> A41
  A11 --> A41
  A11 --> A31
  A41 --> A51
  A41 --> A52
  A41 --> A53
  A41 --> A54
  A21 --> A71
  A71 --> A72
  A72 --> G0["G0 both test trees green"]
  A31 --> A81
  A51 --> A81
  A52 --> A81
  A53 --> A81
  A54 --> A81
  A81 --> A82
  A82 --> A91
  A91 --> A92
  A92 --> A101
  A92 --> A102
  A92 --> A131
  A102 --> G2["G2 report = inventory = dashboard"]
  A131 --> G3["G3 QC read"]
  A82 --> A111
  A82 --> A112
  A111 --> G1["G1 buildflow findings read"]
  G0 --> A111
  G1 --> A141
  G2 --> A141
  G3 --> A141
  A112 --> A141
  A141 --> G4["G4 CI green on the pushed master"]
```

| Gate | Condition                                                                                               | Required before |
| ---- | ------------------------------------------------------------------------------------------------------- | --------------- |
| G0   | `go build ./...`, `go vet ./...`, `go test ./... -race -count=1` green, default and `-tags events`      | every commit    |
| G1   | `buildflow --build-mode dev` green apart from the pre-existing docs cadence gate; findings section read | A-9.1           |
| G2   | Report header equals its inventory; `python3 scripts/audit-series.py` clean; dashboard shows the score  | A-14.1          |
| G3   | QC subagent: 10 citations verified at the report's HEAD, score recounted, verify block replayed         | A-14.1          |
| G4   | CI green on the pushed `master`                                                                         | done            |

## 4. L1 plan — 30-100 minute tasks

Sorted by importance, then impact, then effort. `Item` is the work item from
§1.

| Rank | ID     | Task (30-100 min)                                                                                 | Item   | Impact | Effort | Min | Depends on                   |
| ---- | ------ | ------------------------------------------------------------------------------------------------- | ------ | ------ | ------ | --- | ---------------------------- |
| 1    | A-2.1  | `presetOption` seam on `newService`; `LogFormat` and metrics config; both-or-neither rejection    | W2     | High   | M      | 60  | —                            |
| 2    | A-1.1  | Route registry seam: `internal/routing`, `api.Register` and `views.Mount` through `svc.Handle`    | W1     | High   | M      | 60  | —                            |
| 3    | A-4.1  | Full-chain test through `testkit.Serve`                                                           | W4     | High   | S      | 40  | A-2.1, A-1.1                 |
| 4    | A-5.1  | Security leg tests: standard via env, strict rejection, strict with origins                       | W5     | High   | S      | 40  | A-2.1, A-1.1                 |
| 5    | A-5.2  | OTel leg tests: env-on boots without a collector, one server span emitted                         | W5     | Medium | S      | 35  | A-2.1, A-1.1                 |
| 6    | A-5.3  | Realtime leg tests: one event under `NoTimeout`, env-mounted stream                               | W5     | Medium | S      | 40  | A-2.1, A-1.1                 |
| 7    | A-5.4  | Metrics and log format tests: 401/200, build info, two rejections                                 | W5     | Medium | S      | 30  | A-2.1, A-1.1                 |
| 8    | A-3.1  | `httpx.WithStatus`: the POST example answers 201 Created                                          | W3     | Medium | S      | 30  | A-1.1                        |
| 9    | A-7.1  | Events wiring behind `-tags events`: `wireEvents`, the `Serve` hook point, `events.New(ctx, dsn)` | W7     | Medium | M      | 45  | A-2.1                        |
| 10   | A-7.2  | Tagged tests and the CI step that runs them                                                       | W7     | Medium | S      | 45  | A-7.1                        |
| 11   | A-8.1  | Security posture in both units; README and FEATURES                                               | W6, W8 | High   | M      | 50  | A-5.1 to A-5.4, A-3.1, A-7.2 |
| 12   | A-8.2  | CHANGELOG, AGENTS, glossary, TODO row 30, upstream intake                                         | W8     | Medium | S      | 40  | A-8.1                        |
| 13   | A-0.1  | This plan, with the execution graph                                                               | —      | —      | S      | 45  | —                            |
| 14   | A-9.1  | Evidence pass for the re-audit at the committed HEAD                                              | W9     | High   | S      | 45  | A-8.2                        |
| 15   | A-9.2  | Write the new snapshot `go-appkit.md` and replay its verify block                                 | W9     | High   | M      | 50  | A-9.1                        |
| 16   | A-10.1 | Dashboard sync in `index.html` plus a headless render check                                       | W10    | Medium | M      | 60  | A-9.2                        |
| 17   | A-10.2 | Markdown index sync in `docs/review/libs/README.md`; audit-series gate clean                      | W10    | Medium | S      | 30  | A-9.2                        |
| 18   | A-13.1 | QC subagent over the report; corrections land as errata                                           | W13    | High   | S      | 30  | A-9.2                        |
| 19   | A-11.1 | Gates: Go (both tags), buildflow, docs-gates, smoke checks, unit-verify                           | W11    | High   | M      | 60  | A-8.2                        |
| 20   | A-11.2 | Dogfood probe on the built binary, with `--edge`                                                  | W12    | High   | S      | 30  | A-8.2                        |
| 21   | A-14.1 | Commits, rebase, fast-forward master, push, watch CI, remove the worktree                         | W14    | High   | M      | 60  | G0, G1, G2, G3               |

**Coverage check:** every work item W1-W14 has at least one task (W1: A-1.1;
W2: A-2.1; W3: A-3.1; W4: A-4.1; W5: A-5.1 to A-5.4; W6 and W8: A-8.1, A-8.2;
W7: A-7.1, A-7.2; W9: A-9.1, A-9.2; W10: A-10.1, A-10.2; W11: A-11.1; W12:
A-11.2; W13: A-13.1; W14: A-14.1). The nine inventory rows that are not fully
leveraged today map to: hook passthrough and cqrs skeleton (A-7.x), httpx
batteries (A-3.1), otel (A-5.2), security (A-5.1, A-8.1), realtime (A-5.3),
metrics (A-2.1, A-5.4), testkit (A-4.1), core seams (A-2.1 for log format; the
rest is a reasoned not-applicable in the report), route registry (A-1.1).

## 5. L2 plan — at most 12 minutes per step

Every step is independently verifiable. `Parent` is the L1 task it belongs to.
Steps are sorted by importance inside each phase.

### P0 — the plan

| ID    | Step (<=12 min)                                                         | Min | Parent |
| ----- | ----------------------------------------------------------------------- | --- | ------ |
| 0.1.1 | Capture the basis facts (HEADs, pins, tags, baseline gate results)      | 8   | A-0.1  |
| 0.1.2 | Write §1 to §3 including the mermaid graph                              | 12  | A-0.1  |
| 0.1.3 | Write the L1 table with its coverage check                              | 10  | A-0.1  |
| 0.1.4 | Write the L2 tables                                                     | 12  | A-0.1  |
| 0.1.5 | Write guardrails, definition of done and exclusions; format with dprint | 8   | A-0.1  |

### P1 — seams

| ID    | Step (<=12 min)                                                                 | Min | Parent |
| ----- | ------------------------------------------------------------------------------- | --- | ------ |
| 2.1.1 | Add `presetOption` and the variadic parameter to `newService`; skip nil options | 8   | A-2.1  |
| 2.1.2 | Add `LogFormat`, `MetricsUser`, `MetricsPass` to `Config`; map `LogFormat`      | 8   | A-2.1  |
| 2.1.3 | Write `metricsConfig` with the both-or-neither Rejection                        | 10  | A-2.1  |
| 2.1.4 | Update the `Load` doc comment for the three new keys                            | 5   | A-2.1  |
| 2.1.5 | Update `load_test.go`: defaults, env overrides, exact env key list              | 12  | A-2.1  |
| 2.1.6 | Add the half-credentials and invalid-log-format rejection tests                 | 10  | A-2.1  |
| 2.1.7 | Build, vet and race-test `./internal/app/`                                      | 5   | A-2.1  |
| 1.1.1 | Read `api`, `views` and their tests; list every registration call site          | 8   | A-1.1  |
| 1.1.2 | Create `internal/routing` with the `Registrar` interface                        | 6   | A-1.1  |
| 1.1.3 | `api.Register(r routing.Registrar, deps Deps) error` with one-line summaries    | 10  | A-1.1  |
| 1.1.4 | Add the mux-backed test registrar; adapt the six route tests                    | 12  | A-1.1  |
| 1.1.5 | Switch `views.Mount` to the registrar; adapt `views_test.go`                    | 10  | A-1.1  |
| 1.1.6 | `newService`: register through `svc`, close on a registration error             | 8   | A-1.1  |
| 1.1.7 | Build, vet and race-test `./internal/api/ ./internal/views/ ./internal/app/`    | 6   | A-1.1  |
| 3.1.1 | Return `httpx.WithStatus(http.StatusCreated, ...)` from the POST handler        | 8   | A-3.1  |
| 3.1.2 | Update the route tests: a bound request answers 201                             | 8   | A-3.1  |
| 3.1.3 | Update the FEATURES row and the README curl comment                             | 6   | A-3.1  |
| 3.1.4 | Race-test `./internal/api/`                                                     | 5   | A-3.1  |

### P2 — proofs

| ID    | Step (<=12 min)                                                                     | Min | Parent |
| ----- | ----------------------------------------------------------------------------------- | --- | ------ |
| 4.1.1 | Write the chain helpers: `serveChain` (no drain delay) and `chainDo` (drain, close) | 12  | A-4.1  |
| 4.1.2 | `TestChain_ServesEveryRouteThroughTheMiddlewareStack`                               | 12  | A-4.1  |
| 4.1.3 | Run it with `-race -count=3` and read the leak check                                | 10  | A-4.1  |
| 5.1.1 | Read `security/origin_check.go` and `bodylimit.go`: what is rejected, which status  | 6   | A-5.1  |
| 5.1.2 | `TestLeg_SecurityStandardViaEnv`: headers present, oversized body is 413            | 10  | A-5.1  |
| 5.1.3 | `TestLeg_SecurityStrictViaEnvNeedsOriginsInCode`                                    | 6   | A-5.1  |
| 5.1.4 | `TestLeg_SecurityStrictWithOriginsRejectsAForeignOrigin`                            | 10  | A-5.1  |
| 5.1.5 | Race-test the package                                                               | 6   | A-5.1  |
| 5.2.1 | Read `preset.OTELConfig.setupOptions` and the stdout exporter's line shape          | 8   | A-5.2  |
| 5.2.2 | `TestLeg_OTelOnViaEnvBootsWithoutACollector`                                        | 8   | A-5.2  |
| 5.2.3 | `TestLeg_OTelEmitsAServerSpanPerRequest` (stdout exporter, read after shutdown)     | 12  | A-5.2  |
| 5.2.4 | Race-test the package                                                               | 6   | A-5.2  |
| 5.3.1 | Write the standard-library SSE reader (event and data lines until the blank line)   | 10  | A-5.3  |
| 5.3.2 | `TestLeg_RealtimeStreamsAnEventUnderNoWriteTimeout`                                 | 12  | A-5.3  |
| 5.3.3 | `TestLeg_RealtimeOnViaEnvMountsTheStream` (cancel, then close)                      | 10  | A-5.3  |
| 5.3.4 | Race-test the package with `-count=5`                                               | 8   | A-5.3  |
| 5.4.1 | `TestLeg_MetricsStayUnmountedWithoutCredentials` (404)                              | 6   | A-5.4  |
| 5.4.2 | `TestLeg_MetricsAnswerBehindBasicAuth` (401, then 200 with `appkit_build_info`)     | 12  | A-5.4  |
| 5.4.3 | Race-test the package                                                               | 6   | A-5.4  |

### P3 — wiring

| ID    | Step (<=12 min)                                                                 | Min | Parent |
| ----- | ------------------------------------------------------------------------------- | --- | ------ |
| 7.1.1 | `events.New(ctx, dsn string)`; rewrite the package doc around the tagged root   | 10  | A-7.1  |
| 7.1.2 | Update `events_test.go` for the new signature                                   | 6   | A-7.1  |
| 7.1.3 | Write `internal/app/events.go` (tag `events`): `eventConfig` and `wireEvents`   | 12  | A-7.1  |
| 7.1.4 | Write `internal/app/events_off.go` (tag `!events`): the no-op half              | 5   | A-7.1  |
| 7.1.5 | `Serve`: wire, build with the configure option, release in a defer              | 10  | A-7.1  |
| 7.2.1 | `TestWireEvents_FillsTheLifecycleSeams` (hooks and ready check on a raw config) | 10  | A-7.2  |
| 7.2.2 | `TestServe_WiresTheEventServiceEndToEnd` (boot, probes, cancel, clean return)   | 12  | A-7.2  |
| 7.2.3 | Vet and race-test the tagged tree                                               | 10  | A-7.2  |
| 7.2.4 | CI step "Test (events tag)"; document the command; add the smoke-inventory row  | 8   | A-7.2  |

### P4 — living docs

| ID    | Step (<=12 min)                                                                 | Min | Parent |
| ----- | ------------------------------------------------------------------------------- | --- | ------ |
| 8.1.1 | `Environment=APPKIT_SECURITY=standard` with its comment in both units           | 6   | A-8.1  |
| 8.1.2 | README framework surface: posture, the three pairings, metrics, the route seam  | 12  | A-8.1  |
| 8.1.3 | README repo map and routing table: `internal/routing`, the events delete note   | 8   | A-8.1  |
| 8.1.4 | FEATURES: touched rows, the metrics row, the row-count line; self-test clean    | 12  | A-8.1  |
| 8.1.5 | Read README and FEATURES end to end for contradictions                          | 8   | A-8.1  |
| 8.2.1 | CHANGELOG entries under Unreleased                                              | 12  | A-8.2  |
| 8.2.2 | AGENTS.md: the re-audit line and the route-seam note, net zero lines            | 8   | A-8.2  |
| 8.2.3 | Domain language: `Registrar`, `Leg test`                                        | 6   | A-8.2  |
| 8.2.4 | Upstream intake rows (Listener, LogHandler, Endpoints passthrough); TODO row 30 | 8   | A-8.2  |

### P5 — the audit

| ID     | Step (<=12 min)                                                               | Min | Parent |
| ------ | ----------------------------------------------------------------------------- | --- | ------ |
| 9.1.1  | Commit the code and doc work so the report can cite a real HEAD               | 5   | A-9.1  |
| 9.1.2  | Collect a `file:line` citation for every claimed usage with `grep -n`         | 12  | A-9.1  |
| 9.1.3  | Collect the version facts: describe, tags, `go list -m`                       | 8   | A-9.1  |
| 9.1.4  | Prove every not-applicable reason with one command                            | 10  | A-9.1  |
| 9.1.5  | Derive the score from the draft inventory                                     | 5   | A-9.1  |
| 9.2.1  | Header, Verdict, "What the template uses today"                               | 12  | A-9.2  |
| 9.2.2  | Capability inventory table                                                    | 12  | A-9.2  |
| 9.2.3  | Gaps with routing tags; "Should the archetype adopt or wire more?"            | 10  | A-9.2  |
| 9.2.4  | Version currency, Risks, Submodule matrix                                     | 10  | A-9.2  |
| 9.2.5  | Verify block and the supersession note; replay the block literally            | 12  | A-9.2  |
| 10.1.1 | Reports table: go-appkit to rank 1 at 100; renumber the six rows above it     | 12  | A-10.1 |
| 10.1.2 | Dated notes on findings 1, 2, 4 and 9 (closed, stamped, shipped) and 3 (open) | 12  | A-10.1 |
| 10.1.3 | Refresh-train cells for core, cqrs, security and httputil                     | 10  | A-10.1 |
| 10.1.4 | Summary and method addendum for the re-audit                                  | 8   | A-10.1 |
| 10.1.5 | Headless render with Firefox; look at the picture                             | 12  | A-10.1 |
| 10.2.1 | Markdown index row: score, A, Sum, tally, routing tags, pin                   | 10  | A-10.2 |
| 10.2.2 | Intro sentence and notes: re-audit, supersession, retrieval command           | 10  | A-10.2 |
| 10.2.3 | `python3 scripts/audit-series.py` clean                                       | 5   | A-10.2 |
| 13.1.1 | Dispatch the read-only QC subagent                                            | 5   | A-13.1 |
| 13.1.2 | Apply its corrections as dated errata                                         | 12  | A-13.1 |
| 13.1.3 | Re-run the audit-series gate                                                  | 5   | A-13.1 |

### P6 — gates and ship

| ID     | Step (<=12 min)                                                                       | Min | Parent |
| ------ | ------------------------------------------------------------------------------------- | --- | ------ |
| 11.1.1 | Build, vet and race-test both trees                                                   | 12  | A-11.1 |
| 11.1.2 | `buildflow --build-mode dev --max-concurrency 2`; read the findings section           | 12  | A-11.1 |
| 11.1.3 | `docs-gates run .`: only the pre-existing cadence gate may be red                     | 6   | A-11.1 |
| 11.1.4 | `scripts/docs-command-smoke.sh --self-test` and the out-link guard                    | 6   | A-11.1 |
| 11.1.5 | `nix build` of the unit-verify check with one job                                     | 12  | A-11.1 |
| 11.1.6 | `buildflow -s dprint-format` over the touched Markdown                                | 6   | A-11.1 |
| 11.2.1 | Build the binary and run `scripts/probe.sh` on it                                     | 12  | A-11.2 |
| 11.2.2 | Run `scripts/probe.sh --edge`; record both outputs in the execution record            | 10  | A-11.2 |
| 14.1.1 | Review `git status` and `git diff` per logical commit                                 | 12  | A-14.1 |
| 14.1.2 | Commit each logical unit with a detailed message                                      | 12  | A-14.1 |
| 14.1.3 | `git rebase master` in the worktree; `git fetch` and `git status -sb` in the main one | 6   | A-14.1 |
| 14.1.4 | `git merge --ff-only` in the main checkout; `git push origin master`                  | 5   | A-14.1 |
| 14.1.5 | Watch CI; triage fallout                                                              | 12  | A-14.1 |
| 14.1.6 | Remove the worktree and its branch; record the CI run in the execution record         | 5   | A-14.1 |

## 6. Guardrails (the anti-Verschlimmbesserung contract)

1. **No re-architecture.** The preset, the flake module shape and the CLI stay
   as they are. The composition root gains one variadic parameter, the default
   build stays behaviorally identical apart from three documented changes: a
   create route that answers 201, two optional env pairs, and routes registered
   through the service instead of its mux.
2. **No score without proof.** An inventory row becomes "Fully leveraged" only
   when a test in this repo boots the composition root and observes the
   capability, or the code path is cited at `file:line` and exercised by an
   existing test. A "Not applicable" row carries a reason one command verifies
   and a flip trigger.
3. **The snapshot is not rewritten in place.** The 2026-11-23 report stays
   readable at `git show 92c1c4f:docs/review/libs/go-appkit.md`; the new report
   names it as superseded and carries its still-open upstream findings forward.
4. **No new dependency version.** Tests import packages of modules already in
   the graph (go-appkit/otel, go-appkit/realtime, go-sse, go-error-family), so
   `go.mod` gains direct requires at the pinned versions and nothing else. The
   stamp table does not move.
5. **Upstream work lands upstream.** This repo records findings in
   `docs/review/UPSTREAM_INTAKE.md`; no issue is filed on another repository by
   this plan.
6. **No new status report.** The docs cadence gate counts 15 unarchived
   reports against a threshold of 15 (TODO row 41); a sixteenth would redden a
   gate this plan does not own. The execution record lives at the end of this
   file.
7. **One logical commit per task.** The auto-commit daemon is not the
   committer; history attribution is part of the deliverable.
8. **Stop rule.** A task over 100 minutes, or a step over 12, is split and this
   plan is updated in the same commit.

## 7. Definition of done per phase

| Phase | Done when                                                                                                    |
| ----- | ------------------------------------------------------------------------------------------------------------ |
| P1    | Both seams compile; the route, view and config tests pass; the POST example answers 201                      |
| P2    | Every leg has a boot test through the composition root; the chain test passes `-race -count=3`               |
| P3    | `go test -tags events ./... -race` is green and runs in CI; the default tree is unchanged by the tag         |
| P4    | README, FEATURES, CHANGELOG, AGENTS and the glossary say what shipped; the FEATURES row-count gate is clean  |
| P5    | The report reads 100/100 with every row proven; the audit-series gate is clean; QC read it; dashboard agrees |
| P6    | G0 to G4 hold; the probe is clean; `master` is pushed and CI is green                                        |

## 8. Deliberately out of this plan

- The docs cadence archive ritual (TODO row 41): fifteen status reports to
  annotate and archive; a separate task with its own owner.
- The preset's unreleased passthroughs (`Config.Endpoints`, the `APPKIT_UI`
  appshell leg, and the Listener / LogHandler / Endpoints seams this re-audit
  records as unreachable): they ride the next appkit stamp.
- The realtime-versus-WriteTimeout fix (go-appkit #109): upstream; this plan
  documents and tests the pairing.
- A local image smoke run: the host is starved; CI's `nix-image` job boots the
  image on every push (G4).
- Filing the new upstream findings on GitHub: recorded in the intake file for
  the owner's intake answer (TODO row 30).

## 9. Execution record

Appended as tasks finish; nothing above is rewritten.

- 2026-12-15 06:26-20:22, one session (worktree `wt/appkit-utilization-100`,
  folded into master as `2313139` and pushed): every L1 task landed in
  commit order 007293d (plan) → fadc8a8 (A-2.1) → 427156f (status report) →
  bf31a33 (daemon gotcha) → 812e745 (A-1.1) → 51ae424 (A-3.1) → 79eb470
  (A-4.1) → db7f508 (A-5.1-5.4) → bf3d207 (A-7.1) → aca48a0 (A-7.2) →
  a17e290 (A-8.x) → c92802f (A-9/A-10) → 1440476 (gomod truth) → a12c094
  (A-13.1 QC corrections + the gate's file-size/AGENTS caps) → 2313139
  (dprint rewrap). The pma daemon interleaved five heuristic commits inside
  the worktree; each was folded away with `git reset --soft <last-good>` and
  one detailed commit (the documented mitigation).
- Deviations from the plan, all documented: race-per-commit downgraded to
  race-at-gates during the host-load window (A-4.1/A-5.x were still
  race-tested at the gates); legs_test.go and routes_test.go had to be SPLIT
  (the plan's single-file tests grew past the 350-line file-size gate);
  AGENTS.md needed a 15-line compression to stay under its 220-line cap; the
  `--edge` probe ran as part of the default probe run and then standalone;
  the docs cadence gate stayed red (accepted, TODO row 41).
- Gates at ship time: go vet + both test trees (default and `-tags events`,
  incl. race) green; buildflow dev mode's only error-level finding is the
  accepted docs-gates cadence; audit-series clean over 21 reports;
  docs-command-smoke self-test clean; systemd-unit-verify and
  ci-nix-out-links flake checks build; systemd-smoke PASS (READY, watchdog,
  STOPPING, five drain phases); dogfood probe clean on the nix-built binary
  whose /version stamp equals the pushed commit hash.
- CI: run 49625678573 on `2313139` = success (3m18s), including the new
  "Test (events tag)" step; the Dependency Graph run 1793050650 succeeded.
  The worktree and branch were removed after the merge.
