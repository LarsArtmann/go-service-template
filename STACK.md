# STACK — stargazer-log

> The deliberate foundation of this project: every significant dependency was
> chosen, not accumulated. Generated 2026-12-28 by the stack-selection skill
> (profile: server-rendered web app on the go-appkit preset spine).
> This is a LIVING document — update the row when the reason changes, delete
> the row when the dependency goes.
> Enforced by `stack-selection/scripts/stack-drift-check.sh <project-dir>`:
> every direct github.com/larsartmann/* require must have a Chosen foundation
> row. Exit 0 = consistent; exit 1 = undeclared or contradicted dep; exit 2 =
> this file is missing.

## Profile

| Axis         | Answer                                                                                          |
| ------------ | ----------------------------------------------------------------------------------------------- |
| Shape        | Server-rendered web app (small HTTP service, one dashboard page + one JSON route)               |
| Domain       | GitHub star history across one owner's public repos: who starred what, when                     |
| Persistence  | none — fetch-through from the GitHub API, in-memory snapshot, kit ETag caching                  |
| Interfaces   | HTTP+HTMX (appshell page), JSON API (`/api/stars`)                                              |
| Scale target | single user (local dashboard)                                                                   |
| Constraints  | nix build, GitHub token via env (`GITHUB_TOKEN`/`GH_TOKEN`), offline-friendly ETag revalidation |

## Chosen foundation

| Category          | Choice (first-party = ★)                     | Why this, not that                                                                                                              | Owning skill / docs        | Revisit when                                 |
| ----------------- | -------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- | -------------------------- | -------------------------------------------- |
| Service base      | ★ go-appkit preset                           | fleet default for NEW services (owner ruling 2026-11-21); scaffold: go-service-template                                         | appkit README "Start here" | a written fit/doctrine reason to decline     |
| CLI framework     | ★ cmdguard                                   | typed flags + DI + exit-code contract; raw cobra leaks (ships with the template)                                                | `cmdguard` skill           | command set stabilizes differently           |
| Browser UI        | ★ appshell (+ ★ templ-components components) | the one shell over the preset's Service; hand-rolled templ frames leak CSP/CSRF/nonce wiring                                    | `appshell` skill           | a second page family needs different guards  |
| HTTP middleware   | ★ httputil                                   | the shell's CSRF hook and the preset's chain; hand-rolled middleware re-invents tested recipes                                  | `httputil` skill           | a piece the preset stops carrying            |
| Classified errors | ★ go-error-family                            | boot Rejections + the no-leak handler contract; bare fmt errors leak internals and exit codes                                   | README                     | a family shape stops fitting                 |
| Realtime leg      | ★ go-appkit/realtime (★ go-sse transport)    | the template's env-switched leg set ships it; the app serves no stream yet, the leg stays env-driven                            | appkit realtime README     | a follow mode (SSE) becomes a feature        |
| GitHub access     | ★ go-github-kit v0.3.3                       | rate limits, retry, ETag conditional caching, concurrent pagination under the native SDK; hand-rolled HTTP re-invents its "Why" | README + pkg.go.dev        | the kit's API no longer covers a needed call |
| GitHub SDK        | google/go-github/v69 v69.2.0                 | the kit's sanctioned native SDK (its design: keep using SDK types); `Stargazer.StarredAt` verified at source                    | go-github-kit README       | the kit bumps majors                         |
| Validation        | — (no user input beyond a query flag)        | govalid would guard nothing: the only input is `?refresh=1`                                                                     | how-to-golang              | real request validation appears              |

Rules for this table:

- One row per concern actually needed by the profile — not per category in
  the capability map. Absent concern = absent row.
- "Why this, not that" must name the rejected alternative. A choice without
  a rejected alternative was not a decision.
- First-party libs are marked ★ and MUST have been verified to exist
  (README + go.mod + tagged version) before this table was written.
  go-github-kit verified 2026-12-28: README + go.mod + tag v0.3.3.

## Deliberately excluded

| Candidate                            | Reason                                                                                     |
| ------------------------------------ | ------------------------------------------------------------------------------------------ |
| go-cqrs-lite                         | No commands, no events, no invariants over history — a fetch-through census; YAGNI         |
| cqrs-htmx                            | No user management, no CQRS panels; appshell alone is the whole UI                         |
| go-localsync                         | A local-first mirror of paginated REST APIs (SQLite) — heavier than one snapshot in memory |
| go-health-dashboard                  | The preset spine already ships the health + dashboard surface                              |
| persistence (sqlc/SQLite)            | Stars are tiny and re-derivable; a DB adds schema+migrations for zero value at v1          |
| raw net/http GitHub client           | The kit exists precisely because hand-rolled token/rate-limit/ETag stacks fail (its "Why") |
| charting (star-history-style graphs) | v1 answers who/what/when as tables and counts; graphs are a revisit, not a need            |
| golang.org/x/oauth2 etc.             | No OAuth flows here — a static PAT via env is the whole auth story                         |

## Wiring order

1. **root** — scaffold from go-service-template: clone, module path, names, pname/command, `nix run .#logo` — done 2026-12-28. This wires go-appkit (the preset spine), cmdguard, appshell, templ-components, httputil, go-error-family, and go-appkit/realtime over go-sse, each with its row above.
2. **root** — `go get` go-github-kit v0.3.3 (+ google/go-github/v69 v69.2.0 transitively, golang.org/x/sync for the bounded sweep); keep this file's rows in step.
3. **root** — `internal/stars`: domain types (Star, Snapshot, RepoSummary), the go-github-kit-backed fetcher, the TTL snapshot service behind the exported Provider seam.
4. **root** — views: the dashboard page inside the appshell shell (templ; display components from templ-components), loaded via the `appshell` skill's path.
5. **root** — api: `GET /api/stars` and `POST /api/sweeps` via httpx conditional/bind handlers.
6. **root** — buildflow `--build-mode dev` gate + `nix flake check` + probe.
7. **root** — register the project with `meta` (tags matching the profile).

## Decision log

- 2026-12-28 — Initial selection (stack-selection skill; fleet default exercised, profile above). Name: `stargazer-log` (the stargazer log of the owner's public repos; single-token Name because cmdguard derives the CLI root command from its first word).
