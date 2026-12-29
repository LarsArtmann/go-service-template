# Features

**Created:** 2026-12-29 · basis: code read + live end-to-end run (real
GitHub data: 106 public repositories, 129 star events swept and rendered)

Status vocabulary: DONE (works, verified), PARTIALLY DONE (works with named
gaps), PLANNED (agreed direction, not started), WORTH CONSIDERING (raw idea,
see ROADMAP).

## DONE

| Feature                       | Evidence                                                                                       |
| ----------------------------- | ---------------------------------------------------------------------------------------------- |
| Fleet sweep (repos + stargazers) | `internal/stars/fetch.go`; live run swept 106 repos / 129 events; forks dropped; bounded-concurrent |
| Census behind its TTL         | `internal/stars/service.go`; coalescing refresh pinned by `TestService_SweepsOncePerTTL`        |
| Refresh budget                | `TestService_SweepStopsAtTheBudget`; a capped sweep serves the last good census                  |
| Dashboard page                | `views/dashboard.templ`; live render verified (stat tiles, newest-100 feed, per-repo rollup)     |
| Token hint                    | `TestMount_UnauthenticatedCensusWarns`; unauthenticated sweeps degrade instead of failing         |
| Sweep-failure UX              | `TestMount_FailedSweepRendersTheFix`, `TestMount_SweepErrorBesideASnapshotWarns`                 |
| Census API with ETag          | `GET /api/stars`; 304 revalidation pinned by `TestRegister_StarsRouteAnswersIfNoneMatch`         |
| Sweep command                 | `POST /api/sweeps`; `TestRegister_SweepRouteForcesARefresh`; live `curl -d '{}'` verified         |
| Config (owner, TTL, addr…)    | env-driven via config module; zero-value fallbacks tested; invalid TTL is a typed Rejection      |
| Preset spine                  | `/healthz`, `/readyz`, `/version`, `/api/status`, `/health`, pretty 404s — inherited, probed      |
| Brand kit                     | `nix run .#logo` generated for `stargazer-log`; `logo-drift` flake check green                   |
| Nix packaging + OCI image     | flake builds `packages.stargazer-log` + `-image`; `nix flake check` green on the scaffold         |
| Race suite                    | `go test ./... -race` green across all six packages                                              |

## PARTIALLY DONE

| Feature            | Gap                                                                                          |
| ------------------ | -------------------------------------------------------------------------------------------- |
| Unauthenticated mode | Works, but a first sweep of a fleet this size (~130 requests) can exhaust the 60/h budget; the ETag cache makes every later sweep cheap. The hint names the fix. |

## PLANNED

(see TODO_LIST.md)

## WORTH CONSIDERING

- Star-count charts over time (star-history-style), fed by a persisted
  census history — needs persistence first (deliberately excluded for v1).
- A follow mode (SSE push on new stars) via the preset's realtime leg.
