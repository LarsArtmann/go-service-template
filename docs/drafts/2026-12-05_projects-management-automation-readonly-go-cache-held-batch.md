> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## TL;DR

When `go build` in the pre-commit gate cannot write to the Go build cache it fails with `read-only file system`, and the gate logs that as `tree does not build` and raises the repo's failure streak, while `processBatch` has already dropped the batch, so the change waits for the next file event or a daemon restart. **Ask: give an infrastructure failure of the gate its own message without the streak, and retry a held batch on a timer bounded by the existing cooldown.**

## Problem

Verified at `8e196062` (local checkout and local `origin/master` ref). The running daemon is built from `56d56f09`. The two commits differ in `pma-daemon/buildgate.go`: `runStep` was rewritten at `8e196062` (bare `go build ./...` fallback for modules without a main package) and every line above it moved down by two, so the `tree does not build` message sits at `buildgate.go:170` in the running binary and at `buildgate.go:172` here. The classification logic is identical in both. All other quoted files are unchanged between the two commits.

**The gate has one verdict for every failed `go build`.** `runStep` returns one boolean for "the command exited zero", and `gateBlocksCommit` turns each non-zero exit into a broken tree:

```go
// pma-daemon/buildgate.go:162-163, gateBlocksCommit
	if output, ok := s.gate.runStep(ctx, projectPath, "build"); !ok {
		s.gate.markFailure(projectPath)
// pma-daemon/buildgate.go:172
			Msg("build-gate: tree does not build, commit deferred (held, not discarded)")
// pma-daemon/buildgate.go:222-224, runStep
		output, err := cmd.CombinedOutput()

		return string(output), err == nil
```

`markFailure` (`buildgate.go:70-77`) increments the streak, and `failureCooldownFor` (`service.go:358-371`) doubles the cooldown per streak from `5 * time.Minute` (`service.go:36`) up to `4 * time.Hour` (`service.go:43`). The vet step has the same shape (`buildgate.go:180-190`).

**On this host `go build` cannot write its cache.** The unit runs with `ProtectSystem=strict` and `ReadWritePaths=/home/lars /run/project-discovery /var/lib/pma` (`nix/module.nix:540-549`), with `HOME=/home/lars` and no `GOCACHE` (`/proc/1047660/environ`; `nix/module.nix:492` sets `HOME`, and the module's `Environment` list has no `GOCACHE`). `/home/lars/.cache/go-build` is a home-manager symlink (created 2026-12-02 07:58:04) to `/nix/store/52vs9bi2gbkh6ik73ahrl65p909nbbkl-home-manager-files/.cache/go-build`, which points to `/nix/store/rlvp3rrlphidrl7s1jpdnvard5r64bhj-hm_gobuild`, which points to `/mnt/buildcache/go-build`. In the daemon's mount table `/mnt/buildcache` is read-only while `/home/lars` is writable:

```
/proc/1047660/mountinfo
3965 3963 8:17 / /mnt/buildcache ro,nosuid,noatime shared:3794 master:6161 - ext4 /dev/sdb1 rw,lazytime,commit=120,data=writeback
```

The first cache write fails, and the log blames the tree. Daemon journal, PID 1047660, `component=service` and the project path dropped from the first line:

```
2026-12-04T22:28:19+01:00 WARN  build-gate: tree does not build, commit deferred (held, not discarded) step="go build ./..." duration=436.225253ms streak=1 cooldown=5m0s
  output_tail=
  │ internal/api/routes.go:9:2: open /home/lars/.cache/go-build/b3/b308573b9299c838666b08b98fa1c3435b3011a4d3ef44d98bdf86be4f38e576-d: read-only file system
  │ internal/app/service.go:14:2: open /home/lars/.cache/go-build/47/47dd57d60a630677d773b5a4348bee1a07d1581908a1736853691d516174ac79-d: read-only file system
```

Counted with `journalctl -u projects-management-automation.service --since "2026-12-04 22:21:44" --no-pager` (the start of the current process) up to 2026-12-05 18:40 CET, with each `output_tail` followed over its continuation lines:

| What                                             | Count                                                         |
| ------------------------------------------------ | ------------------------------------------------------------- |
| `build-gate: tree does not build` lines          | 1,162 in 145 repos                                            |
| of them with `read-only file system` in the tail | 977 in 134 repos                                              |
| `build-gate: go vet failed` lines                | 112, 98 of them with the same tail                            |
| commits in the same window                       | 439: 178 in 17 repos with a `go.mod`, 261 in 28 repos without |

The gate does not fail for every Go repo, which is why it looks like a daemon that stopped committing for some repos and not like an outage. The difference is the cache state (inferred from the error text, not tested): a build passes while every entry it needs is already present and dies on its first write. The same one-verdict shape also hid the gate's own timeout: 94 gate lines of the previous process carry `duration=10m`, 93 of them with an empty tail.

**A held batch is never retried.** `processBatch` removes the batch from the map before the gate runs, so the 1-second stale sweep, which only walks that map, cannot pick it up again:

```go
// pma-daemon/batch.go:283, processBatch
	delete(s.batches, projectPath)
// pma-daemon/batch.go:359-361
	if s.gateBlocksCommit(s.ctx, projectPath, batch.LastUpdate) {
		return
	}
// pma-daemon/batch.go:138-139, processStaleBatches
	for path, batch := range s.batches {
		if batch.IsStale(s.config.DebounceDuration.Duration()) {
```

`go-service-template` since the restart (18 gate attempts up to 18:40 CET, all with the `read-only file system` tail, none followed by a commit):

| Time (CET)                                    | Streak  | Cooldown logged            |
| --------------------------------------------- | ------- | -------------------------- |
| 2026-12-04 22:28:19                           | 1       | 5m0s                       |
| 2026-12-04 22:29:48                           | 2       | 10m0s                      |
| 2026-12-05 13:07:06 to 18:32:30 (16 attempts) | 3 to 18 | 20m0s up to the 4h0m0s cap |

Nothing happened for 14 h 37 min between 22:29:48 and 13:07:06, although the logged cooldown had run out after 10 minutes. Every later attempt came with a new `processing batch events=1 files=1` line, the signature of a fresh file event (`batch.go:85-87`); each one re-armed the build (`buildgate.go:137`) and raised the streak. The repo's last commit is `4832b1c` from 2026-12-04 16:38:39; `git status` at drafting time shows 11 modified tracked files plus untracked drafts.

**The restart.** The exit at 22:21:38 has a visible cause. The last lines of PID 2054 before it (host name, fractional seconds and the stdlib frames dropped):

```
2026-12-04T22:20:46+01:00 pma[2054]: panic: sync: negative WaitGroup counter
2026-12-04T22:20:59+01:00 pma[2054]: goroutine 512445 [running]:
2026-12-04T22:21:38+01:00 pma[2054]: sync.(*WaitGroup).Add(0x61b451eee58, 0xffffffffffffffff)
2026-12-04T22:21:38+01:00 pma[2054]: github.com/larsartmann/go-filewatcher/v2.(*baseDebouncer).done(...)
2026-12-04T22:21:38+01:00 pma[2054]:         github.com/larsartmann/go-filewatcher/v2@v2.4.3/debouncer.go:77
2026-12-04T22:21:38+01:00 pma[2054]: github.com/larsartmann/go-filewatcher/v2.(*Debouncer).Debounce.func1.1()
2026-12-04T22:21:38+01:00 pma[2054]:         github.com/larsartmann/go-filewatcher/v2@v2.4.3/debouncer.go:154 +0x10a
2026-12-04T22:21:38+01:00 pma[2054]: created by time.goFunc
2026-12-04T22:21:38+01:00 systemd[1]: projects-management-automation.service: Main process exited, code=exited, status=2/INVALIDARGUMENT
2026-12-04T22:21:44+01:00 systemd[1]: projects-management-automation.service: Scheduled restart job, restart counter is at 1.
```

That panic is a separate defect in go-filewatcher, filed as [LarsArtmann/go-filewatcher#88](https://github.com/LarsArtmann/go-filewatcher/issues/88); not part of this issue.

**Open: why the earlier process was spared.** PID 2054 and PID 1047660 ran under the same unit (system generation 1039, created 2026-12-02 13:42, booted 14:41:43, still the running system) and the cache symlink existed the whole time, yet:

- PID 2054, started at boot 2026-12-02 14:41:51: zero `read-only file system` lines in two days across 1,486 gate holds, and a `go-service-template` batch processed at 16:37:10 on 2026-12-04 was committed at 16:38:39 without a gate line in between.
- PID 1047660, started by the automatic restart 2026-12-04 22:21:44: the hold from its first gate run on.
- Before both, PID 4058992 (started 2026-12-02 07:58:48, under an earlier system generation): the same hold from 07:58:50 on, 27 repos.

The mount table of the crashed process can no longer be inspected, so what differed is unverified. Unverified lead: `/mnt/buildcache` is an autofs mount, writable on the host and read-only in the current daemon's table. Whatever made the difference, the daemon's reaction to it is the defect here.

## Why existing alternatives do not cover it

- The startup sweep from #348 re-seeds dirty repos but "Runs once, in its own goroutine, right after Start." (`flush.go:31`). The SIGTERM flush only sees paths still in `s.batches` or in the queue (`flush.go:169-203`), and a gate-held batch is in neither. `ForceCommit` (`operations.go:183-191`) would re-enqueue a path, but it has no caller in the non-test code.
- The gate's cooldown (`buildgate.go:137-143`) only decides whether an arriving batch rebuilds. Nothing schedules the arrival, and the 1-second stale sweep walks `s.batches` only (`batch.go:138-148`).
- `require_clean_build = false` removes the hold together with the protection the option documents (`nix/module.nix:84-88`).
- The NixOS module states the requirement, "needs a writable GOCACHE under the service user's HOME" (`nix/module.nix:92-93`), but sets no `GOCACHE` (`nix/module.nix:492`) and grants `$home` as writable (`nix/module.nix:544-549`). A cache that a symlink leads out of `$home` stays read-only under `ProtectSystem = "strict"` (`nix/module.nix:540`).
- Host-side suggestion only, not deployed or tested here: `Environment=GOCACHE=/var/lib/pma/go-build` in the unit. `/var/lib/pma` is already in `ReadWritePaths`, owned by the service user and `rw` in the daemon's mount table. It is expected to end the read-only errors on this host and leaves both gaps untouched: the next infrastructure fault (missing toolchain, full disk, a build that hits the 10-minute `buildGateTimeout` at `buildgate.go:18`) is logged the same way.

## Minimal change

All three are sketches, not compiled or tested.

1. Classify infrastructure failures. Let `runStep` return the error instead of a boolean and split the verdict in `gateBlocksCommit`:

```go
// pma-daemon/buildgate.go:162
	output, err := s.gate.runStep(ctx, projectPath, "build")
	if isInfrastructureFailure(ctx, err, output) {
		s.logger.Error().
			Str("project", projectPath).
			Err(err).
			Str("step", "go build ./...").
			Str("output_tail", tailLines(output, buildGateOutputTailLines)).
			Msg("build-gate: go build could not run (infrastructure), commit deferred (the tree was not judged)")

		return true
	}

	if err != nil {
		// existing path: markFailure + "tree does not build"
	}
```

One way to define the predicate is an explicit list: the 10-minute timeout (`context.DeadlineExceeded`), and `read-only file system` or `permission denied` in the output. Another is the inverse rule: a failure whose output carries no Go diagnostic (`file.go:line:col:`) is an infrastructure failure. Either way `markFailure` is not called for it, so the repo's streak does not grow for something the tree did not cause.

2. Retry a held batch on a timer. Put the batch back so the existing stale sweep finds it once the cooldown has elapsed:

```go
// pma-daemon/batch.go:359
	if s.gateBlocksCommit(s.ctx, projectPath, batch.LastUpdate) {
		s.requeueHeld(projectPath, batch) // back into s.batches, RetryAt = now + the gate's cooldown

		return
	}
// pma-daemon/batch.go:139
		if batch.IsStale(s.config.DebounceDuration.Duration()) && !time.Now().Before(batch.RetryAt) {
```

`RetryAt` is a new `time.Time` on `watcher.Batch`. `requeueHeld` puts the batch back only when no newer batch exists, as `seedBatch` does (`flush.go:112-116`). A broken tree reuses the cooldown it already has (5 m doubling to the 4 h cap), which bounds the retries; an infrastructure failure gets a flat short interval so a fixed host recovers within minutes. A new file event during the hold keeps today's behavior: `handleEvent` adds to the batch that is back in the map and `buildgate.go:137` re-arms the build at once.

3. Optional, NixOS module: default `GOCACHE=/var/lib/pma/go-build` when `requireCleanBuild` is on, next to adding `go` to the service path (`nix/module.nix:478`), so the documented requirement at `nix/module.nix:92-93` holds for users whose `~/.cache` is a symlink.

## Source

Daemon journal of `projects-management-automation.service` on 2026-12-04 and 2026-12-05, read with `journalctl -u projects-management-automation.service --since "2026-12-04 22:21:00" --no-pager`; `systemctl show` and `systemctl cat` for the unit; `/proc/1047660/environ` and `/proc/1047660/mountinfo`. Quoted code: https://github.com/LarsArtmann/projects-management-automation/blob/8e1960621fbd684457d18ae3aeca7bdface91471/pma-daemon/buildgate.go#L125-L224 and https://github.com/LarsArtmann/projects-management-automation/blob/8e1960621fbd684457d18ae3aeca7bdface91471/pma-daemon/batch.go#L275-L361. The min-commit-interval variant of the dropped batch is [#357](https://github.com/LarsArtmann/projects-management-automation/issues/357).

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
