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

## Backlog (harvested from the 2026-12-30 00:33 status report, items 1–50)

Raw ideas in rough impact order; the actionable head also lives in
TODO_LIST.md (T-6…T-13). Refined items graduate to TODO_LIST.

1. Push the repo and set description/topics (T-1).
2. Make the buildflow dev gate reliably green on the loaded host
   (`--max-concurrency 2` default or a quiet-window ritual), then record
   one clean full pass.
3. Prove GitHub Actions green on the pushed repo (the rename-proof of
   `.github/workflows`).
4. Cut the annotated v0.1.0 tag per the release checklist.
5. Raise the coverage floor: add a gate (75%+) and lift `views`/`api`
   (repo total 73.9% at db10740).
6. Put a dashboard screenshot or 10-second GIF into the README.
7. Decide the GHCR image-push secrets and publish the first image.
8. Decide the always-on systemd user unit and its host (T-4).
9. Build the per-stargazer view (T-5).
10. Surface census freshness on the dashboard (humanized FetchedAt stamp).
11. Historical star-trend chart from persisted census history.
12. Multi-owner comparison mode.
13. Page or cap the star feed as events grow past the newest-100 render.
14. Star-events feed as JSON/RSS for subscribers.
15. Webhook ingest (GitHub star webhook) instead of polling sweeps.
16. Persistence for accumulated history (first deliberate dependency
    breach to decide: SQLite vs append-only JSON).
17. "New since last sweep" delta highlighting in the feed.
18. Stargazer profile cards (avatar, repo count) in the feed.
19. Search/filter box over the per-repo rollup.
20. Sort controls for the rollup (newest, count, name).
21. Verify dark mode rendering of the shell end to end.
22. Accessibility pass: landmarks, contrast, focus states.
23. Show archived repositories distinctly in the rollup (Archived is
    serialized today but rendered nowhere — ghost data).
24. Rate-limit budget meter in the UI (remaining GitHub budget).
25. Conditional GET for the dashboard HTML (ETag like /api/stars).
26. Compression middleware (httputil) for HTML/JSON bodies.
27. Probe the security-header/CSP posture of the served pages.
28. Opt-in request logging via the preset's obs leg.
29. Drain-duration metric for graceful-shutdown observability.
30. `/api/repos` endpoint for the per-repo rollup JSON.
31. `/api/stargazers/{login}` endpoint (feeds the per-stargazer view).
32. Document the JSON surface (schema or OpenAPI description).
33. Benchmark `Summaries()` at 10k star events.
34. Fuzz the sweep JSON decode path.
35. Golden-file test for the dashboard HTML.
36. End-to-end test driving the real binary against the fake GitHub.
37. `--all-systems` flake check or a documented linux-only posture.
38. Multi-arch (aarch64) image build.
39. Revisit the stylesheet posture: repo-local css entry to satisfy
    tc-css-check natively instead of the documented skip.
40. Fleet-conventional dependency update ritual (flake update cadence).
41. ADRs for this app's own decisions: census TTL, refresh budget,
    newest-100 cap.
42. Re-run the stack-selection review at the first dependency bump.
43. Write the adopter ritual: how to pull template updates forward
    (merge-by-reference policy).
44. Restore or replace the deleted rename-smoke script with a documented
    manual ritual for future renames.
45. Star-count badge service for the GitHub profile README.
46. Public demo deployment (token-less mode polish first).
47. Token-less UX: retry-aware sweep when the hourly budget resets.
48. Prometheus `/metrics` decision (closed-set breach like persistence).
49. Backup/restore story for accumulated history (with item 16).
50. A census-digest style cross-repo star digest page.
