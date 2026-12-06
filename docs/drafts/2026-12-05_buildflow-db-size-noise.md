## TL;DR

The pipeline preflight runs the `db-size` doctor check on every run, and its fixed 1 GiB threshold is below what 90 days of retained history take at this machine's volume, so the same WARN prints on every run and no action clears it. **Ask: take `db-size` out of the per-run preflight and leave it in `buildflow doctor`, and derive the size threshold from the retention instead of `1 << 30`.**

## Problem

Verified at BuildFlow `0d7c68d46`; reproduced with the installed `buildflow 478945b` (identical cited files). `buildflow --dry-run` in LarsArtmann/go-service-template on 2026-12-05:

```
20:55:02 INFO  preflight: doctor 41 ok / 2 warn / 0 fail in 13.2s (check-work 14.7s)
20:55:02 WARN  preflight warn [system/db-size] state DB is 1.25 GB (/home/lars/.local/state/buildflow/buildflow.db). Fix: wait for the post-purge GC, or stop every BuildFlow process and run: sqlite3 /home/lars/.local/state/buildflow/buildflow.db VACUUM; cache DB is 0.45 GB (/home/lars/.cache/buildflow/cache.db) [expendable: safe to delete] (0ms)
```

- **Every run.** `runPipeline` calls `setupPipelineEnvironment` before it filters providers (`execution/pipeline.go:56`, `:68`), so `-s <step>` and `--dry-run` include it. `runPreflightDoctor` (`execution/pipeline_phases.go:86`) runs the whole registry, `d.Run(ctx, rootDir, nil)` (`execution/pipeline_preflight.go:91`), and logs each WARN (`:193`). The state DB holds 94 `preflight-doctor` rows for today, all `success`, 00:26 to 19:45 UTC (101 recorded runs).
- **Nothing to reclaim.** State DB header: 328,197 pages of 4096 bytes, `freelist_count` 0. VACUUM and `buildflow timings --vacuum` return no page.
- **Nothing to purge yet.** `timingsRetentionDays = 90` is hardcoded (`execution/timings_setup.go:20`); the per-run GC deletes older rows (`execution/timings_setup.go:146-164`, `modules/dbstore/timings_1.go:67`, `modules/dbstore/step_outputs_1.go:126`). Oldest rows: `step_outputs` 2026-09-08, `step_timings` 2026-10-06. With the cutoff at 2026-09-06 the GC deletes nothing before 2026-12-07, so "wait for the post-purge GC" means wait.
- **It cannot clear at this volume (inferred).** The size branch warns from a fixed `dbSizeWarnBytes = 1 << 30` (`discovery/doctor/checks/db_size.go:20`, `:167`) while retention keeps 90 days. 1 GiB over 90 days is 11.4 MiB per day; the file grew from 318,629 pages (#137, 2026-12-02) to 328,197 today, about 12.4 MiB per day. `auto_vacuum` is 2 (INCREMENTAL) and the GC runs `PRAGMA incremental_vacuum` on every run (`modules/dbstore/optimize.go:37`), so from 2026-12-07 on each run deletes one day and keeps 90: about 1.1 GiB (rate of the last three days) to 1.27 GiB (average since 2026-09-08). The state DB is shared, so every repo prints the same line, next to warnings that need an answer such as `env/binary-freshness`.

## Why existing alternatives do not cover it

- **The only switch is all or nothing.** `skip_preflight_doctor: true` in the repo's `.buildflow.yml` (`config/koanf.go:48`, `execution/pipeline_preflight.go:76`) or `BUILDFLOW_SKIP_PREFLIGHT_DOCTOR=1` (`config/koanf.go:90`) skips the whole phase, `env/binary-freshness` included. The file is looked up only in the current directory (`config/file_config.go:35-51`): one edit per repo, or one exported variable for the whole machine. No per-check ignore list, severity override or profile exists: `Doctor.Run` takes a `skip []string` of check names (`discovery/doctor/doctor.go:94`), the only caller that fills it is `doctor --only` (`internal/cli/doctor_only.go:74-81`), and neither the known file keys (`config/unknown_keys.go:23-59`) nor the `BUILDFLOW_*` variables (`config/koanf.go:100-119`) name a check. So this is a change to the default.
- **The manual lever.** `buildflow timings --clear` empties `step_timings` and vacuums (`modules/dbstore/timings_1.go:72-85`): the history is gone and the table refills.
- **#137 and #139** cover the wording of the hint (VACUUM at 0 free pages) and the disk-space severity. They leave the check on every run; with better wording it is still one line per run that asks for nothing.

## Minimal change

1. **Take `db-size` out of the per-run preflight and keep it in `buildflow doctor`.** The gate profile already draws this line: "system (disk, caches, db size, nix daemon/binfmt, storage layout) ... describe the machine, not the repo" (`discovery/doctor/gate.go:22-24`). `buildflow doctor` (`internal/cli/doctor_preflight.go:18-21`) and `buildflow doctor --only db-size` (`internal/cli/doctor_only.go:81`) keep reporting the size.

```go
// execution/pipeline_preflight.go
// preflightSkip: checks that describe the machine, not the repo
// (`db-size` is checks.DBSizeCheck.Name(), db_size.go:53).
var preflightSkip = []string{"db-size"}

// runPreflightDoctor, line 91: the skip list is nil today
results := d.Run(ctx, rootDir, preflightSkip)
```

2. **If it has to stay in the preflight:** print it once per database file per 24 hours, and only when an action exists: free pages to reclaim, or rows past retention that the GC could not delete (a failed purge already warns, `execution/timings_setup.go:150-151`). A size with 0 free pages has no action.
3. **Derive the size threshold from what the retention produces.** `dbSizeWarnBytes` and `timingsRetentionDays` never meet: two constants, two packages. The GC runs on every pipeline and could keep a per-day file size; the check then warns when the file is a factor above `timingsRetentionDays` times the daily growth, so it follows the machine's volume.

## Source

BuildFlow at `0d7c68d46` (cited files unchanged since `a8bb5df61` and at `478945b`, the installed binary's commit). State DB, 2026-12-05: header bytes read with `od`, plus three read-only `sqlite3` statements (`mode=ro`): today's run counts, `min(recorded_at)` of both tables with `pragma_auto_vacuum`, and today's `preflight-doctor` rows. The 318,629 pages of 2026-12-02 are from #137.

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
