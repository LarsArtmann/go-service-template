# Fleet library audits: index

Snapshot series of 2026-11-23: 21 utilization audits of LarsArtmann libraries, one
report per library, each read against one consumer, go-service-template at `d6475c8`
(its HEAD before the audit). The rendered dashboard is [index.html](index.html);
this page is the plain-markdown index for GitHub and grep. Reports are snapshots:
nothing here rewrites a finding, and every report header carries a `Consumer HEAD`
row and an `Auditor` row (provenance addendum of 2026-11-26).

Re-audit of 2026-12-15: go-appkit.md was REPLACED in place (score 53 → 100) after
the utilization plan landed; its 2026-11-23 snapshot stays retrievable via
`git show 92c1c4f:docs/review/libs/go-appkit.md`. Every other report is an
unchanged 2026-11-23 snapshot.

## The 21 reports

Method: `A` counts the capability-inventory rows whose Status is not Not applicable;
`Sum` gives Fully leveraged 1 and Partially used 0.5 (Missed opportunity and Misused
count 0); `Score` = round(100 x Sum / A); the tally spells out the status tokens the
report uses (fully, partial, missed, misused, n/a); routing tags are the bracketed
`[LIB-UPSTREAM]`, `[PRESET-UPSTREAM]`, `[TEMPLATE]` and `[NOT-NOW]` occurrences in
the report's Gaps section, which total 20, 32, 32 and 33 across the series as
written on 2026-11-23 (2026-12-15: the re-audited go-appkit report carries no
bracketed tags anymore — its items moved to `docs/review/UPSTREAM_INTAKE.md` —
so the totals read 18, 31, 26, 33 today). Rows are
sorted by `A` (the evidence behind the score), then by `Sum`: the dashboard ranks by
score alone, which puts go-retry (75 on two rows) next to go-sse (77 on thirteen).

| #  | Library              | Score             | A  | Sum | Status tally                                   | Routing tags (Gaps section)                                      | Template pin      | Report                                             |
| -- | -------------------- | ----------------- | -- | --- | ---------------------------------------------- | ---------------------------------------------------------------- | ----------------- | -------------------------------------------------- |
| 1  | go-appkit            | 100 (very high)   | 29 | 19  | 19 fully, 10 n/a                               | none open — items moved to UPSTREAM_INTAKE (re-audit 2026-12-15) | direct + indirect | [go-appkit.md](go-appkit.md)                       |
| 2  | httputil             | 50 (moderate)     | 18 | 9   | 7 fully, 4 partial, 7 missed, 1 n/a            | PRESET-UPSTREAM x4, NOT-NOW x3                                   | indirect          | [httputil.md](httputil.md)                         |
| 3  | go-health            | 36 (low)          | 14 | 5   | 4 fully, 2 partial, 7 missed, 1 misused, 6 n/a | PRESET-UPSTREAM x5, TEMPLATE x1, NOT-NOW x1                      | indirect          | [go-health.md](go-health.md)                       |
| 4  | go-sse               | 77 (high)         | 13 | 10  | 8 fully, 4 partial, 1 missed, 3 n/a            | LIB-UPSTREAM x2, PRESET-UPSTREAM x3, TEMPLATE x1, NOT-NOW x1     | indirect          | [go-sse.md](go-sse.md)                             |
| 5  | cmdguard             | 50 (moderate)     | 13 | 6.5 | 5 fully, 3 partial, 5 missed, 3 n/a            | LIB-UPSTREAM x2, PRESET-UPSTREAM x1, TEMPLATE x3, NOT-NOW x4     | direct            | [cmdguard.md](cmdguard.md)                         |
| 6  | go-error-family      | 59 (moderate)     | 11 | 6.5 | 5 fully, 3 partial, 3 missed, 4 n/a            | LIB-UPSTREAM x1, PRESET-UPSTREAM x2, TEMPLATE x1                 | indirect          | [go-error-family.md](go-error-family.md)           |
| 7  | templ-components     | 59 (moderate)     | 11 | 6.5 | 3 fully, 7 partial, 1 missed, 5 n/a            | LIB-UPSTREAM x1, PRESET-UPSTREAM x3, TEMPLATE x1, NOT-NOW x2     | indirect          | [templ-components.md](templ-components.md)         |
| 8  | go-health-dashboard  | 50 (moderate)     | 11 | 5.5 | 5 fully, 1 partial, 5 missed, 5 n/a            | LIB-UPSTREAM x2, PRESET-UPSTREAM x5, NOT-NOW x1                  | indirect          | [go-health-dashboard.md](go-health-dashboard.md)   |
| 9  | go-cqrs-lite         | 30 (low)          | 10 | 3   | 2 fully, 2 partial, 5 missed, 1 misused, 4 n/a | LIB-UPSTREAM x1, TEMPLATE x5, NOT-NOW x1                         | indirect          | [go-cqrs-lite.md](go-cqrs-lite.md)                 |
| 10 | go-output            | 14 (low)          | 7  | 1   | 2 partial, 5 missed, 9 n/a                     | LIB-UPSTREAM x1, TEMPLATE x1, NOT-NOW x3                         | indirect          | [go-output.md](go-output.md)                       |
| 11 | go-datastar          | 67 (moderate)     | 6  | 4   | 3 fully, 2 partial, 1 missed, 9 n/a            | PRESET-UPSTREAM x2, NOT-NOW x2                                   | indirect          | [go-datastar.md](go-datastar.md)                   |
| 12 | go-etag              | 0 (low)           | 5  | 0   | 5 missed, 6 n/a                                | PRESET-UPSTREAM x2, TEMPLATE x1, NOT-NOW x1                      | indirect          | [go-etag.md](go-etag.md)                           |
| 13 | go-codec             | 25 (low)          | 4  | 1   | 2 partial, 2 missed, 12 n/a                    | PRESET-UPSTREAM x1, TEMPLATE x1, NOT-NOW x2                      | indirect          | [go-codec.md](go-codec.md)                         |
| 14 | go-atomic-write      | 50 (moderate)     | 3  | 1.5 | 3 partial, 9 n/a                               | PRESET-UPSTREAM x1, TEMPLATE x1, NOT-NOW x2                      | indirect          | [go-atomic-write.md](go-atomic-write.md)           |
| 15 | cqrs-htmx            | 33 (low)          | 3  | 1   | 1 fully, 2 missed, 10 n/a                      | LIB-UPSTREAM x1, TEMPLATE x3, NOT-NOW x1                         | absent            | [cqrs-htmx.md](cqrs-htmx.md)                       |
| 16 | go-idempotency       | 0 (low)           | 3  | 0   | 3 missed, 13 n/a                               | PRESET-UPSTREAM x1, TEMPLATE x2, NOT-NOW x1                      | indirect          | [go-idempotency.md](go-idempotency.md)             |
| 17 | go-retry             | 75 (high)         | 2  | 1.5 | 1 fully, 1 partial, 14 n/a                     | LIB-UPSTREAM x1, TEMPLATE x1, NOT-NOW x1                         | indirect          | [go-retry.md](go-retry.md)                         |
| 18 | go-business-rules    | 0 (low)           | 1  | 0   | 1 missed, 13 n/a                               | LIB-UPSTREAM x2, TEMPLATE x1, NOT-NOW x2                         | absent            | [go-business-rules.md](go-business-rules.md)       |
| 19 | go-credentials-store | 0 (low)           | 1  | 0   | 1 missed, 16 n/a                               | LIB-UPSTREAM x1, TEMPLATE x1, NOT-NOW x2                         | absent            | [go-credentials-store.md](go-credentials-store.md) |
| 20 | go-filewatcher       | 0 (low)           | 1  | 0   | 1 missed, 13 n/a                               | LIB-UPSTREAM x1, TEMPLATE x1, NOT-NOW x2                         | absent            | [go-filewatcher.md](go-filewatcher.md)             |
| 21 | go-daemon            | 0 (formal: A = 0) | 0  | 0   | 17 n/a                                         | LIB-UPSTREAM x2, PRESET-UPSTREAM x1, TEMPLATE x1, NOT-NOW x1     | absent            | [go-daemon.md](go-daemon.md)                       |

Notes:

- go-daemon's 0 is formal: all 17 of its inventory rows are Not applicable, so A is
  0 and the score has nothing to divide by.
- A low score on an absent or graph-only library usually means correct posture, not
  neglect; each report's Verdict section says which.
- cqrs-htmx.md writes four status cells in a non-canonical form (bold-wrapped Fully
  leveraged and Missed opportunity, one Not applicable cell with a trailing
  parenthetical); they are read as their canonical tokens here. Annotated in the
  report on 2026-12-03.
- go-retry.md's Scoring reconciliation paragraph says 15 rows and 13 Not applicable;
  its table has 16 and 14. A is 2 either way, so the 75 stands. Annotated in the
  report on 2026-12-03.
- A QC pass on 2026-12-03 (three read-only reviewers, 42 citations re-checked at
  `d6475c8` and at HEAD, every score recounted) found no fabricated citation and no
  score error. Five citations were wrong when written and several findings were
  overtaken by commits `955a833` and `280805d`; each affected report ends with an
  "Errata (QC pass 2026-12-03)" section.

- Every score above was re-derived from its inventory table on 2026-11-26 and equals
  the score in the report header and in index.html.
- The 2026-12-15 re-audit re-derived go-appkit's 100 from its own table (19 of 19
  applicable rows fully leveraged) and `scripts/audit-series.py` gates the arithmetic;
  the other 20 scores keep their 2026-11-26 derivation.

## What the series is, and how to re-run it

- One report per library with the same nine sections: Verdict, What the template
  uses today (TEMPLATE-DIRECT, PRESET-MEDIATED, GRAPH-ONLY or ABSENT per use),
  Capability inventory, Gaps and opportunities, Should the archetype adopt or wire
  more?, Version currency, Risks, How to verify, Submodule matrix.
- Each gap names where the fix belongs: the library (`[LIB-UPSTREAM]`), the
  go-appkit preset (`[PRESET-UPSTREAM]`), this template (`[TEMPLATE]`), or
  deliberately not now (`[NOT-NOW]`); the open work is routed into `TODO_LIST.md`.
- To re-run the audit, follow the "Fleet library audits" section of
  [AGENTS.md](../../../AGENTS.md#fleet-library-audits-2026-11-23): the
  library-deep-dive skill's Fleet Runs runbook, read to its end (concurrency capped
  at 3, a QC subagent per report, a citation sweep, every stamped number re-derived
  by the orchestrator). The 2026-11-23 run skipped that runbook; the cost is in its
  [status report](../../status/2026-11-23_20-13_fleet-library-utilization-audit-status.md).
