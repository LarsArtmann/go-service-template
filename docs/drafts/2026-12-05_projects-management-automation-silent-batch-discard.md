> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## TL;DR

`processBatch` deletes a repo's batch from the map before it checks `ShouldCommit`, so a batch processed inside `min_commit_interval` is dropped with a DEBUG line only; its files stay uncommitted until the next file event in that repo or a daemon restart. **Ask: leave the batch in the map while the interval has not elapsed, so the stale sweep retries it, and at minimum log the discard at WARN.**

## Problem

Verified at `8e196062` (local checkout and `origin/master`). The deployed daemon is built from `56d56f09`, which differs from `8e196062` only in `flake.nix`, `buildgate.go` and two test files, so every line quoted here is the same in the running binary. The journal below is from the previous daemon process (PID 2054); its build commit is unverified, but the system generation active since 2026-12-02 13:42, before that process started, pins the same `56d56f09` build.

- `pma-daemon/batch.go:283`: a worker removes the batch as soon as it holds it, before any commit decision.
- `pma-daemon/batch.go:332-338`: the interval check comes later and returns on a DEBUG line.
- `pma-daemon/committer/committer.go:201-211`: `ShouldCommit` is false until `MinInterval` has passed since the repo's last successful commit. `history` is stamped only after a successful commit (`committer.go:390-393`).
- `pma-daemon/batch.go:138-141`: the 1-second stale sweep walks `s.batches` only. The map is written by `handleEvent` (`batch.go:73`) and by the startup sweep (`flush.go:115`), nothing else.

```go
// pma-daemon/batch.go:283
	delete(s.batches, projectPath)
// pma-daemon/batch.go:332-338
	if !s.committer.ShouldCommit(projectPath) {
		s.logger.Debug().
			Str("project", projectPath).
			Msg("skipping commit - minimum interval not reached")

		return
	}
// pma-daemon/committer/committer.go:210
	return time.Since(lastCommit) >= c.config.MinInterval
```

What happens to a batch inside the window (deployed config: `commit_strategy: on-change`, `debounce_duration: 60s`, `min_commit_interval: 120s`):

1. The daemon commits repo R; `history[R]` is stamped.
2. Less than 120 s later a file event in R creates a batch (`batch.go:69-76`) and `on-change` enqueues it at once (`batch.go:85-87`).
3. A worker takes it: `processBatch` has already removed the batch (line 283) when it logs `processing batch` (`batch.go:297-301`).
4. `ShouldCommit` is false: DEBUG line, `return`. No batch is left for R.
5. The sweep finds nothing to re-enqueue. The change sits in the working tree until the next file event in R or the next daemon start (`startupSweep`, `flush.go:32-96`).

While a session keeps editing, every new event builds a fresh batch and the drop goes unnoticed. It surfaces when the dropped batch was the last event of the session.

Observed (inferred) in `LarsArtmann/go-service-template` on 2026-12-04. Lines from the daemon journal for this repo, with `component=service`, the project path and the rest of each hash dropped:

| Time (CET) | Journal line                                             |
| ---------- | -------------------------------------------------------- |
| 08:22:46   | `WARN committed via heuristic fallback hash=a955d897...` |
| 08:24:23   | `processing batch events=1 files=1`                      |

- 08:24:23 is 97 s after the 08:22:46 commit, 23 s short of the end of the window, so `ShouldCommit` returned false and this batch left through the DEBUG branch. The two conflict exits before that check, which log at ERROR (`conflict resolution failed`) or WARN (`conflicts remain after resolution attempt`), did not fire: no such line exists for this repo.
- The file a session committed at 14:07:58 (`311c117`, "The change sat uncommitted for five hours") has mtime 08:23:12 (each path is debounced by `debounce_duration` before the daemon sees it, `watcher/watcher.go:110-112`), and the 08:24:23 batch is the last one the daemon picked up for this repo before that commit. The change then sat uncommitted for 5 h 44 m, while the daemon made 225 commits across 31 other repos.
- All of this is inferred: the branch itself logs at DEBUG, and the journal carries no DEBUG lines that day.
- Not this defect: the later `batch queue full` lines belong to a batch that was kept and committed.

## Why existing alternatives do not cover it

- The pause-marker and failure-cooldown exits of the same function return before line 283, so their batches stay in the map for the next stale sweep (`batch.go:240-259`). The interval check is evaluated only after the batch has been removed.
- Lowering `min_commit_interval` shrinks the window but cannot remove it: `Validate` rejects values below `debounce_duration` (`config/load.go:84-86`), and the defaults (30 s and 5 s, `config/config.go:130,133`) take the same path. The config is not the cause.
- The startup sweep from #348 re-seeds dirty repos, but only once per daemon start (`service.go:276-277`), and the SIGTERM flush only sees paths still in `s.batches` or the queue (`flush.go:169-203`). A restart clears the stall, which makes it a workaround.
- The `/backlog` health route reads `git status` (`backlog.go:58`), so it can show the stalled repo, but it commits nothing, and its comment names 24 h as the alert line (`internal/application/commands/service_runners.go:212-215`). The `debug` flag (`config/config.go:68`) makes the skip visible without changing it.

## Minimal change

Move the check in front of `s.mu.Lock()` (after the failure-cooldown block) and drop the old block at `batch.go:332-338`:

```go
// pma-daemon/batch.go, processBatch
	if !s.committer.ShouldCommit(projectPath) {
		s.logger.Debug().
			Str("project", projectPath).
			Msg("deferring batch - minimum interval not reached")

		return
	}
```

The batch stays in `s.batches`, the stale sweep re-enqueues it once it has been quiet for `debounce_duration`, and the commit lands on the first pass where the interval has elapsed too. That is the retry shape the pause-marker and cooldown exits already use; `committer.commit` keeps its own `ShouldCommit` check (`committer.go:258-265`), so nothing else changes.

If the batch is still dropped, the discard needs a WARN, throttled like the queue-full warning (`batch.go:171-175`):

```go
// pma-daemon/batch.go:332-338
	if !s.committer.ShouldCommit(projectPath) {
		if s.warnRecurring("min-interval:" + projectPath) {
			s.logger.Warn().
				Str("project", projectPath).
				Msg("dropping batch - minimum interval not reached, changes wait for the next file event")
		}

		return
	}
```

Both are sketches, not compiled or tested. No test in `pma-daemon` drives `processBatch` through a false `ShouldCommit` today (their committer config leaves `MinInterval` at 0).

## Source

Daemon journal of `projects-management-automation.service` on 2026-12-04 (PID 2054, started 2026-12-02 14:41:52) and `git log` of `LarsArtmann/go-service-template`. First recorded in that repo's session report `docs/status/2026-12-04_22-15_docs-sync-ten-checks-green-first-nix-checks-run-green-pushed-by-another-actor-uncommitted-status.md` (item a.15; untracked at drafting time). Commit with the five-hour note: https://github.com/LarsArtmann/go-service-template/commit/311c117387b640739846f51b492bb1174bf0f78e. Quoted code: https://github.com/LarsArtmann/projects-management-automation/blob/8e1960621fbd684457d18ae3aeca7bdface91471/pma-daemon/batch.go#L275-L338

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
