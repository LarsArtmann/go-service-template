# Status: published image pulled back, hook defect found, three BuildFlow rows refuted

> **Scope.** This report covers the execution of 2026-12-03 07:11 to 11:58 CET
> (one session, single stream, no subagents) and was written at 11:58 from that
> session's own command outputs. **Verified this pass, with the artifact named
> beside each claim in (a) and (d):** `gh run list`, `gh repo view`, an
> anonymous `skopeo` pull of the published tag plus a boot through
> `scripts/image-smoke.sh` (log in `/tmp/gst-published/smoke.log`), `buildflow
> doctor`, a `buildflow --dry-run`, and eight pre-commit hook commits in four
> throwaway clones of master (logs `/tmp/gst-hook-commit1.log` to `8.log`).
> **Not verified:** nothing was built, gated or probed in the repo itself this
> pass (no `buildflow` gate, no `nix build`, no `probe.sh`, no `systemd-smoke`);
> the four dirty agent worktrees were listed by file name and not read; the
> red Dependabot run was not analysed; the three new BuildFlow findings were
> reproduced against binary `67b7f5d` but traced to source only for the hook
> template; only the sha tag of the published image was pulled, not the
> content-hash tag; the foreign rewrite of `.config/metadata.yaml` was read
> and not investigated further. **Describes master at `c77027e`**
> (`git rev-parse --short HEAD` at report time); nothing this session produced
> is committed yet.

## a) FULLY DONE

| Item                                                                                | Evidence                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| ----------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| CI is green on the two docs commits the last report left unchecked                  | `gh run list`: run 47046862567 on `c77027e`, `ci`, success, 5m27s. That closes the open item "CI check of docs commits" from the 06:33 report.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| The published image is pullable, public, and rev-identical (row 21)                 | `getent hosts ghcr.io` now resolves (140.82.121.34). An anonymous `nix shell nixpkgs#skopeo -c skopeo inspect --raw docker://ghcr.io/larsartmann/app:7b7f6f8913be` (skopeo 1.25.2) returned the manifest, so the package is readable without credentials. `skopeo copy` into `oci:/tmp/gst-published/layout` exited 0; `scripts/image-smoke.sh /tmp/gst-published/layout 7b7f6f8913bec22a69e265719a72b2d8894536c5` under podman 6.2.1 exited 0 with 11 `ok` lines (container ready on 18199; `/healthz` `/readyz` `/startupz` `/api/status` `/version` `/health` `/` all 200; `/nope` 404; `/version` stamp equals the full sha of `7b7f6f8`; drain phases present) and `PASS image-smoke`. |
| The repository is public, so the public package is consistent posture               | `gh repo view --json visibility`: `PUBLIC`. The `gh` token still lacks `read:packages` (`gh api /user/packages` answers 403).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| TODO row 9 is resolved upstream; there is nothing to file                           | `go version -m` on `buildflow` and on `golangci-lint`: both `go1.27.4`. `buildflow doctor`: `env/analyzer-go-version ✓` ("analysis binaries (buildflow go1.27.4) satisfy the workspace floor go1.27.4"). BuildFlow's `nix/go-version.nix` pins `1.27.4` and its comment names the 2026-11-21 wave that forced it.                                                                                                                                                                                                                                                                                                                                                                           |
| TODO row 8's premise is wrong; the gate exists and can be made hard                 | BuildFlow ships `tools/providers/no_dockerfile.go` (first commit `bdff0be70`, 2026-11-16): a warning-severity detector with rule `prefer-nix-docker-image`, trigger `**/Dockerfile`, and a doc comment that a repo wanting the policy gating elevates the pair through `.buildflow.yml` `error_rules`. Proven in a throwaway clone: a planted `Dockerfile` gives one warning from `buildflow -s no-dockerfile --format finding`; with `error_rules: no-dockerfile: [prefer-nix-docker-image]` appended to `.buildflow.yml` the same command exits 69, `[Infrastructure:cli.findings_gate] ... (1 below-threshold finding failed via error_rules: no-dockerfile:prefer-nix-docker-image)`.   |
| TODO row 7 does not reproduce                                                       | In a throwaway clone with `.dockerignore` trashed, `buildflow -s gitignore-upserter --fix` ran clean and `git status` showed only the deletion: the file is not regenerated without a Dockerfile (`tools/providers/gitignore_provider.go:78,104,121` gate on `hasDockerfile()`). The committed `.dockerignore` is a leftover of the Dockerfile era.                                                                                                                                                                                                                                                                                                                                         |
| The pre-commit hook is mapped, including a defect with a deterministic reproduction | Eight commits in four throwaway clones (binary `67b7f5d`), matrix in (d) item 1. `buildflow precommit install` writes a 6648-byte bash script to `.git/hooks/pre-commit` and costs 12 to 16 s per commit here. It refuses a commit whose Go code does not compile, auto-fixes dprint-formattable staged files and commits the fixed content, does not check Go formatting at all, and corrupts the index in one common case.                                                                                                                                                                                                                                                                |

## b) PARTIALLY DONE

1. **TODO row 32 (living docs).** `FEATURES.md` is rewritten in the `docs`
   worktree (`/home/lars/.cache/gst-wt/docs/FEATURES.md`): 40 rows, 34
   `FULLY_FUNCTIONAL`, 3 `PARTIALLY_FUNCTIONAL`, 0 `BROKEN`, 4 `DISABLED`,
   0 `PLANNED`, counted by grep. It is uncommitted, hand-aligned (not yet
   dprint-formatted), has no row for the no-Dockerfile gate, and its test
   rows will move when the `tests` and `api` worktrees merge. README,
   AGENTS.md, CONTRIBUTING.md, ROADMAP.md, `docs/DOMAIN_LANGUAGE.md`,
   CHANGELOG and the docs-command inventory are untouched.
2. **Rows 7 and 8.** Verified, not applied: the `error_rules` block exists
   only in a trashed clone, and `.dockerignore` is still tracked.
3. **Row 14 (hook).** The decision evidence is now complete and differs
   from the row's own text; the paragraph for README and CONTRIBUTING is
   not written.
4. **Row 21.** The pull check is done (a). Open: the state DB (now 1.22 GB;
   cache DB 0.44 GB), `buildflow upgrade` (binary built at `67b7f5d`, the
   BuildFlow checkout is at `8f00551`), one `--profile-io` run (doctor:
   "latest run hashed 15 files vs median 1 over the previous 9 runs"), the
   lychee token, `APP_LOG_LEVEL`, and the FlakeHub annotation verdict.
5. **Row 22.** Dependabot PR 2 (`dependabot/go_modules/minor-and-patch-b5c72263c7`,
   bumping templ, go-appkit and go-appkit/cqrs) is open with CI run
   46172011255 red. Not looked at.

## c) NOT STARTED

- Rows 15, 25 and 25.1, 26.3 and 29 (the `tests`, `api` and `series-content`
  worktrees are as dirty as the last report left them), 27, 28, 30, 33, 34,
  24, 11, 3, and the system-unit boot.
- Upstream issues for the three BuildFlow findings of this pass (d) items 1
  to 3: drafted in no file, duplicates not searched.
- Any commit. Master is still `c77027e`.

## d) TOTALLY FUCKED UP

1. **The pre-commit hook corrupts the index when it fixes a staged file while
   unstaged work exists.** Reproduced twice, deterministic. The hook stashes
   unstaged and untracked changes with `git stash push --keep-index
   --include-untracked` (`internal/cli/precommit_types.go:224`) whenever
   `git diff --quiet` is false, the lane then rewrites a staged file, and the
   restore pops a stash that still carries the pre-fix content. Result: the
   rewritten file is unmerged (`CONFLICT (add/add)` for a new file,
   `CONFLICT (content)` for a modified one, conflict markers in the working
   tree), an unrelated unstaged change is now STAGED, the stash is kept, and
   `git commit` fails with `error: Error building trees`. The work is never
   lost (the hook prints where the stash is), but the last report's claim "a
   badly formatted staged file was refused" described this defect, not the
   lane. The matrix:

   | Test (all with the hook installed)                                          | Commit   | What happened                                                                                                                    |
   | --------------------------------------------------------------------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------- |
   | 1 new Go file, badly formatted, plus an unstaged edit and an untracked file | accepted | Committed unformatted (`func   Bad( ){ }`): the lane has no gofmt, gofumpt or goimports step; the stash popped cleanly           |
   | 2 Go file that does not compile                                             | refused  | `undefined: undefinedSymbol`; tree intact after                                                                                  |
   | 3 new badly formatted markdown, plus an unstaged edit and an untracked file | refused  | dprint `1 fixed, rewrote`; restore `CONFLICT (add/add)`; `Error building trees`; the unstaged ROADMAP.md edit staged; stash kept |
   | 4 modified badly formatted markdown, untracked file only                    | accepted | Fix committed; untracked file restored                                                                                           |
   | 5 new badly formatted markdown, clean otherwise                             | accepted | Fix committed; no stash taken                                                                                                    |
   | 6 new badly formatted markdown, untracked file only                         | accepted | Fix committed; no stash taken (`git diff --quiet` is true for untracked files)                                                   |
   | 7 new badly formatted markdown, plus an unstaged edit                       | refused  | Same as test 3; reproduction of the defect                                                                                       |
   | 8 modified badly formatted markdown, plus an unstaged edit                  | refused  | `CONFLICT (content)`, `UU ROADMAP.md`, `Error building trees`; the unstaged TODO_LIST.md edit staged; stash kept                 |

   Recovery, verified in the clone of test 8: keep the hook's fixed version
   (`git restore --ours --worktree -- <file>`, which this session's guard
   only allows with `ALLOW_GIT_DESTRUCTIVE=1`), `git add <file>`, then
   `git restore --staged` the change that was staged by mistake. `git stash
   pop`, which the hook's own message suggests, would conflict again; the
   entry is redundant once the tree is back and can be dropped.
2. **`buildflow docs --check` in the hook reports 21 warnings on this repo,
   20 of them noise or doc drift.** 17 `[command-coverage]` lines complain
   that BuildFlow's own subcommands (baseline, cache, compliance, diff,
   digest, explain, format, history, language, precommit, setup, skip-audit,
   telemetry, timings, trace, upgrade, verify-config) are "never mentioned in
   README.md" of a consumer repo. Three `[cross-ref]` lines: `README.md:66`
   names `DOMAIN_LANGUAGE.md` without its `docs/` prefix (real doc drift),
   `TODO_LIST.md:40` reports `docs/review/libs/go-appkit.md:88` as missing
   although the file is tracked (a `path:line` token read as a path), and
   `TODO_LIST.md:46` reports `docs/review/libs/README.md`, which is genuinely
   absent (row 29). One `[gotcha-anchor]` line: `AGENTS.md:56` cites the
   upstream path `preset/preset.go:109`.
3. **Three TODO rows described BuildFlow defects that do not exist at the
   current binary.** Row 7 ("reappears"), row 8 ("no such step exists"; the
   step predates the row by eight days) and row 9 ("compiled with go1.27.3")
   were written without a source or binary check. All three cost ten minutes
   each to refute.
4. **Four and a half hours, zero commits.** Step 1 (docs integration) turned
   into verifying rows 7, 8, 9 and the hook before the docs edit was landed.
   The verification results are real, but the step's deliverable is one
   unformatted file in a worktree.
5. **Three blocked destructive commands, the same slip as the last report.**
   `rm -rf` on a scratch path, `git checkout -- <files>`, `git restore --
   <files>`; the guard blocked all three and nothing was lost. Re-cloning
   was the right move from the start.
6. **A wrong count written into FEATURES.md.** "41 rows" was typed from
   memory; a grep count says 40. Caught before commit.
7. **Inherited doc drift found and not yet fixed.** `AGENTS.md:54` says the
   env-strict degradation is "NOT yet runtime-reproduced or filed" while
   `AGENTS.md:60` says it was reproduced and filed as go-appkit #84.
   `docs/DOMAIN_LANGUAGE.md` cites `flake.nix:45-51`, `:38-40`, `:58-62` and
   `README.md:71-80`, all moved. `ROADMAP.md` lists open questions 1 and 2
   (publish path, Go floor) as blocked on the owner although rows 5 and 6
   are closed, and cites rows 1, 5 and 10 as pending.
8. **A foreign rewrite of `.config/metadata.yaml` at 09:43:39 today** dropped
   the `name` and `description` fields, reindented `tags` and bumped
   `updated_at`. Not this session's change, left untouched, uncommitted in
   the main checkout; the daemon will sweep it into its next commit.
9. **Wall clock.** The session idled from 07:43 to 10:57.

## e) WHAT WE SHOULD IMPROVE

1. **Land the step, then verify its neighbours.** Finish the docs edit,
   commit, and only then chase rows 7 to 9.
2. **Verify-before-writing for TODO evidence.** A row that says "tool X lacks
   Y" gets a binary or source check before it is written. Three of twenty
   were wrong.
3. **Count before writing a number.** The grep that corrected 41 to 40 takes
   a second.
4. **Scratch clones are disposable by re-cloning.** Never reach for `rm -rf`,
   `git checkout --` or `git restore --`; `git restore --staged` is the only
   restore this repo needs.
5. **Close a row the hour it is refuted.** Rows 7 to 9 should leave
   TODO_LIST in the same commit that applies or records their outcome.
6. **A recommendation that ships with a defect names the defect.** The hook
   paragraph carries the reproduction condition and the recovery recipe,
   and the issue goes upstream with the eight-test matrix.
7. **`ALLOW_GIT_DESTRUCTIVE=1` only inside a throwaway clone**, and say so
   in the command's description.
8. **Stay single stream until the fan-out question is answered.** It worked
   this pass: no agent died, nothing was left half-edited by someone else.

## f) NEXT (ordered)

1. Finish row 32: dprint-format the rebuilt FEATURES.md, add the no-Dockerfile gate row, write README, AGENTS.md and CONTRIBUTING.md (systemd smoke, image-push workflow, hook, the `buildflow --fix` hazards), update ROADMAP and `docs/DOMAIN_LANGUAGE.md`, add a CHANGELOG entry, commit. <!-- fresh:skip: routed to TODO_LIST row 32 -->
2. Apply row 8: add `error_rules: no-dockerfile: [prefer-nix-docker-image]` to `.buildflow.yml`, re-prove with a planted Dockerfile, purge the row with a CHANGELOG line. <!-- fresh:skip: routed to TODO_LIST row 8 -->
3. Apply row 7: trash `.dockerignore`, run the dev gate, rewrite the AGENTS gotcha, purge the row with a CHANGELOG line. <!-- fresh:skip: routed to TODO_LIST row 7 -->
4. Purge row 9 with today's evidence and a CHANGELOG line. <!-- fresh:skip: routed to TODO_LIST row 9 -->
5. File the BuildFlow hook issue: source quote at `internal/cli/precommit_types.go:224`, the eight-test matrix, the recovery recipe; search open and closed duplicates first (the stash class is issue #105). <!-- fresh:skip: routed to TODO_LIST row 14 -->
6. Verify at source, then file: `buildflow docs --check` applies BuildFlow's own command-coverage gate to consumer repos. <!-- fresh:skip: routed to TODO_LIST row 30 -->
7. Verify at source, then file: the cross-ref check reads a `path:line` token as a path. <!-- fresh:skip: routed to TODO_LIST row 30 -->
8. Row 14: write the hook paragraph for README and CONTRIBUTING.md with the verified behaviour, the defect and the recovery; correct the row's "refused" claim. <!-- fresh:skip: routed to TODO_LIST row 14 -->
9. Fix the AGENTS.md contradiction about go-appkit #84 and the moved line references in `docs/DOMAIN_LANGUAGE.md` and README in the final docs sweep. <!-- fresh:skip: routed to TODO_LIST row 32 -->
10. README "What's inside": write `docs/DOMAIN_LANGUAGE.md` with its prefix and add the `scripts/` and `image-push` rows. <!-- fresh:skip: routed to TODO_LIST row 32 -->
11. Row 15: read, finish and merge the `tests` worktree. <!-- fresh:skip: routed to TODO_LIST row 15 -->
12. Rows 25 and 25.1: read, finish and merge the `api` worktree; the README routing box. <!-- fresh:skip: routed to TODO_LIST row 25 -->
13. Rows 26.3 and 29: read, finish and merge the `series-content` worktree (its `docs/review/libs/README.md` also clears one cross-ref warning). <!-- fresh:skip: routed to TODO_LIST row 26 -->
14. Row 27: the audit-series gate scripts and the flake check. <!-- fresh:skip: routed to TODO_LIST row 27 -->
15. Row 28: the independent QC of the 21 reports and the contradiction pass, at most three agents. <!-- fresh:skip: routed to TODO_LIST row 28 -->
16. Row 30: group the upstream findings by owning repo and file the batches. <!-- fresh:skip: routed to TODO_LIST row 30 -->
17. Rows 33 and 34: the go-nix-helpers treefmt-versus-templ-freshness issue and the containers/image draft. <!-- fresh:skip: routed to TODO_LIST row 33 -->
18. Row 22: analyse the red run 46172011255 of Dependabot PR 2 and decide the bump. <!-- fresh:skip: routed to TODO_LIST row 22 -->
19. Row 24: the preset option passthroughs in go-appkit. <!-- fresh:skip: routed to TODO_LIST row 24 -->
20. Row 11: the Nix-OCI ADR. <!-- fresh:skip: routed to TODO_LIST row 11 -->
21. Row 21: find what holds the 1.22 GB state DB (table sizes, not another VACUUM), run `buildflow upgrade`, one `--profile-io` run, the lychee token, `APP_LOG_LEVEL`, the FlakeHub verdict. <!-- fresh:skip: routed to TODO_LIST row 21 -->
22. Prove the `v*` tag trigger of `image-push.yml` once the owner answers question 1. <!-- fresh:skip: owner question g1 -->
23. Boot `systemd/app.service` as a system unit once root is available. <!-- fresh:skip: residual of closed row 19, ROADMAP candidate -->
24. Row 3: a darwin build, when a macOS host exists. <!-- fresh:skip: routed to TODO_LIST row 3 -->
25. Remove the merged worktrees and branches under `/home/lars/.cache/gst-wt`, and the evidence files `/tmp/gst-published` and `/tmp/gst-*.log`, when the arc closes. <!-- fresh:skip: housekeeping of this arc, no row -->
26. Final pass: full gate on the last commit, green CI, closing status report. <!-- fresh:skip: closing step of this arc, no row -->

## g) QUESTIONS FOR THE OWNER

1. **The tag trigger.** `image-push.yml` also fires on a `v*` tag, but the
   repository carries no tag, so only the manual dispatch is proven. May I
   push a throwaway tag (for example `v0.0.0-smoke`, deleted right after the
   run) to prove that path, or should it stay unproven until a real template
   version tag exists?
2. **Where the hook belongs.** Given the defect in (d) item 1: install
   `buildflow precommit install` in the main checkout, where the auto-commit
   daemon would pay the 12 to 16 s lane and risk the stash race on every
   tick, or document it for fresh clones and clean worktrees only? I
   recommend the second.
3. **The published package.** `ghcr.io/larsartmann/app` is public, like the
   repository, and generically named. Keep it, rename it through `pname`
   (for example `go-service-template`), or delete it? This is the last
   report's question 1, now with the visibility fact. Its question 3 (was
   the 2026-11-28 `go 1.27` flip a deliberate re-test of row 6) is still
   open too.
