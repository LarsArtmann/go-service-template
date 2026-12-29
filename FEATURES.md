# Features

**Created:** 2026-12-29 · basis: code read + live end-to-end run (real
GitHub data: 106 public repositories, 129 star events swept and rendered)

**Row count:** 15 rows — 12 FULLY_FUNCTIONAL, 2 PARTIALLY_FUNCTIONAL, 0 BROKEN, 0 DISABLED, 1 PLANNED.

## Status legend

| Status                | Meaning                                                              |
| --------------------- | -------------------------------------------------------------------- |
| FULLY_FUNCTIONAL      | works, with the evidence named in the row                             |
| PARTIALLY_FUNCTIONAL  | works with a named gap; the gap is the row's story                    |
| BROKEN                | does not work right now; a fix or a removal is queued                 |
| DISABLED              | exists but is switched off; the switch names where                    |
| PLANNED               | agreed direction, not started (open TODO_LIST rows also live there)   |

## The census

| Feature                          | Status               | Evidence                                                                                          |
| -------------------------------- | -------------------- | ------------------------------------------------------------------------------------------------- |
| Fleet sweep (repos + stargazers) | FULLY_FUNCTIONAL     | `internal/stars/fetch.go`; live run swept 106 repos / 129 events; forks dropped; bounded-concurrent |
| Census behind its TTL            | FULLY_FUNCTIONAL     | `internal/stars/service.go`; coalescing refresh pinned by `TestService_SweepsOncePerTTL`           |
| Refresh budget                   | FULLY_FUNCTIONAL     | `TestService_SweepStopsAtTheBudget`; a capped sweep serves the last good census                     |
| Unauthenticated mode             | PARTIALLY_FUNCTIONAL | works, but a first sweep (~130 requests) can exhaust the 60/h budget; the hint names the fix        |

## The dashboard

| Feature                  | Status               | Evidence                                                                                    |
| ------------------------ | -------------------- | ------------------------------------------------------------------------------------------- |
| Dashboard page           | FULLY_FUNCTIONAL     | `views/dashboard.templ`; live render verified (tiles, newest-100 feed, per-repo rollup)      |
| Token hint               | FULLY_FUNCTIONAL     | `TestMount_UnauthenticatedCensusWarns`; the warning names what `GITHUB_TOKEN` fixes          |
| Sweep-failure UX         | FULLY_FUNCTIONAL     | `TestMount_FailedSweepRendersTheFix`; last good census rendered beside the warning           |
| Refresh affordance       | FULLY_FUNCTIONAL     | `?refresh=1`; `TestMount_RefreshParamSweepsAgain`; live run re-swept on demand               |

## The API

| Feature                        | Status               | Evidence                                                                                  |
| ------------------------------ | -------------------- | ----------------------------------------------------------------------------------------- |
| Census API with ETag           | FULLY_FUNCTIONAL     | `GET /api/stars`; 304 revalidation pinned by `TestRegister_StarsRouteAnswersIfNoneMatch`   |
| Sweep command                  | FULLY_FUNCTIONAL     | `POST /api/sweeps`; `TestRegister_SweepRouteForcesARefresh`; live `curl -d '{}'` verified   |
| No-leak error contract         | FULLY_FUNCTIONAL     | `TestRegister_FailedSweepLeavesTheCauseOut` + the httpx rendering pins                      |
| Status route                   | FULLY_FUNCTIONAL     | `GET /api/status` carries the build stamp; `TestRegister_StatusRouteServesJSON`             |

## Inherited from the scaffold

| Feature                        | Status               | Evidence                                                                                    |
| ------------------------------ | -------------------- | ------------------------------------------------------------------------------------------- |
| Preset spine                   | FULLY_FUNCTIONAL     | `/healthz`, `/readyz`, `/version`, pretty 404s, graceful drain — probed on the template       |
| Brand kit + nix packaging      | PARTIALLY_FUNCTIONAL | brand + `nix flake check` green; the OCI image build was fixed late (vendorHash) and needs one probe re-run |

## PLANNED

| Feature            | Status   | Evidence                                 |
| ------------------ | -------- | ---------------------------------------- |
| Per-stargazer view | PLANNED  | TODO_LIST T-5; one query over the census  |
