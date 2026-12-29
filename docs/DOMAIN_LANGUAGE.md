# Domain Language — stargazer-log

> The ubiquitous language of this app. Terms here are verified against the
> code that uses them — a term with no usage is a documented lie. The
> scaffold's inherited vocabulary (preset, spine, composition root,
> registrar) keeps its template meaning; the terms below are this app's own.

## Core terms

| Term           | Definition                                                                                                                                                      | Where used (code or doc)                                 |
| -------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Fleet          | The owner's public GitHub repositories, forks excluded: a fork's stars praise the upstream, not this owner                                                      | `internal/stars/fetch.go` (`repositories`)               |
| Census         | One fleet-wide star snapshot: the owner's public repositories plus every timestamped star event on them (`stars.Snapshot`)                                      | `internal/stars/stars.go`                                |
| Sweep          | One fetch of a fresh census from the GitHub API: repositories first, then each starred repository's stargazers, bounded-concurrent                              | `internal/stars/fetch.go` (`Fetcher.Fetch`)              |
| Star (event)   | One stargazer event: who starred which repository, and when; a star GitHub recorded without a timestamp never becomes one                                       | `internal/stars/stars.go` (`stars.Star`)                 |
| Stargazer      | A GitHub account with at least one star in the census                                                                                                           | `internal/stars/stars.go` (`Snapshot.Stargazers`)        |
| Rollup         | One repository's census-side summary: GitHub's own star count beside the event rollup (events, stargazers, latest)                                              | `internal/stars/stars.go` (`RepoSummary`, `Summaries`)   |
| TTL            | How long a served census stays fresh; the next page render past it re-sweeps, concurrent readers coalesce into one sweep                                        | `internal/stars/service.go` (`Service`, `fresh`)         |
| Refresh budget | The wall-clock cap on one sweep, so a dashboard request cannot hang on the rate-limit window reset; a capped sweep serves the last good census beside the error | `internal/stars/service.go` (`refreshBudget`)            |
| Sweep again    | The forced refresh: `?refresh=1` on the page, `POST /api/sweeps` on the API; sweeps regardless of the TTL                                                       | `views/dashboard.go` (`renderDashboard`), `internal/api` |
| Token hint     | The dashboard's warning that the sweep runs unauthenticated (60 requests/hour) and what setting `GITHUB_TOKEN` fixes                                            | `views/dashboard.templ` (`dashboard`)                    |

## Invariants

1. A census event always carries a real timestamp; stars GitHub withheld one
   are excluded from the event list while GitHub's own count stays visible on
   the repository, so the two are reported side by side and never mixed.
2. An event on a repository no longer in the public list still shows in its
   rollup: history does not disappear with its repository.
3. A failed sweep never destroys the last good census: the page renders the
   old numbers beside a warning, the API answers the family default without
   the raw cause.
4. A sweep is bounded: budget on time, workers on concurrency, pages on
   pagination; the census never blocks a dashboard request on the rate-limit
   window.
