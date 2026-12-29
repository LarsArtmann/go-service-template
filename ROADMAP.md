# Roadmap — stargazer-log

> Long-term direction and raw ideas, not tasks. When an idea is refined into
> actionable work it moves to TODO_LIST.md; done work is CHANGELOG history.

## Direction

The dashboard answers "who starred what, when" for one moment. The road
leads toward history and reach: a persisted census series (stars over time,
sparklines, star-velocity per repo), a per-stargazer view (everyone who
starred me, and what), and optional push (the preset's realtime leg) for a
follow mode — each behind the same closed dependency set, persistence being
the first deliberate breach to decide.

## Raw ideas

- Persisted census history (SQLite via go-sqlitestore, or a JSON append per
  sweep via go-atomic-write) → unlocks charts and velocity.
- Sparklines per repository rollup (templ-components `Sparkline`).
- Star events feed as SSE (preset realtime leg) instead of pull.
- Multi-owner mode: compare fleets side by side.
- Release feed: correlate stars with tags/releases (stars that follow a
  launch).
- A "thank your stargazers" view: newest stargazers with profile links,
  sorted by recency, one page to work through.
