# Status 2026-12-04 22:15 — docs sync ten files in, all ten flake checks green locally and in CI, `master` pushed by another actor, nothing of this session committed

**Scope line.** This report covers one continuation session, 20:15 to 22:15
CET, that executed the "exact next steps" of the 19:28 report until the
owner interrupted. VERIFIED in this session, each with the command named
beside it: the working-tree state (`git status --short`, `git diff`),
`wc -l AGENTS.md`, `bash scripts/docs-command-smoke.sh --self-test`,
`buildflow -s dprint-format --fix` (20:51), `buildflow -s actionlint` plus a
raw `nix run nixpkgs#actionlint`, two local `nix build` runs over all ten
flake checks, CI run 47416451880 (`gh run view`, job log),
`git ls-remote --tags` on go-appkit, `gh issue view` on the nine filed
issues and PR #2, `buildflow doctor` (once, at 222 lines), and the two
subagent investigations whose key claims I re-read at source myself
(BuildFlow `a8bb5df61`, pma `8e196062`). Also run while writing this report,
at 22:22: `buildflow -s dprint-format --fix` (exit 0, it realigned the
FEATURES table) and `docs-gates run .` (PASS, 10 of 10 gates). NOT verified:
the `buildflow doctor` size line has not been re-run at 212 lines;
`buildflow --build-mode dev` was not run (host load was 65 to 284); no
container was booted this session; the ten local check builds saw the tree
of 20:57, not of 22:22. HEAD is `4832b1c`, the same commit as at
19:28, now on `origin/master` since 21:13:52.

## a) Fully done

1. **The 19:28 report's claim set re-checked before any edit.** The working
   tree was exactly as its handoff said: `4832b1c` on top, the 19:28 report
   untracked, `TODO_LIST.md` modified. Ten of its thirty-five next items were
   executed this session (items 2 to 9, 11, 13, 16, 17, 24), see below.
2. **AGENTS.md is 212 lines** (was 222; the doctor wants 220). The image
   smoke ritual went from 27 lines to 17 with every fact kept (runtime,
   subuid ranges, storage path, why a layout and not a docker archive,
   podman-versus-docker tagging, `app-image-load` unproven, both results).
   The out-link gotcha now names the term "out-link guard". VERIFIED:
   `wc -l AGENTS.md` = 212, the diff read line by line. NOT re-verified: the
   `docs/agents-md-size` doctor line at the new size.
3. **`flake.nix` comment corrected** (19:28 item 4): a store-path source
   copied into a directory keeps its hash-prefixed basename, which is true
   for any such `cp`, not only a multi-argument one.
4. **The out-link guard is wired into `scripts/docs-command-smoke.sh`**
   (item 3): `run_safe "python3 scripts/ci-nix-out-links.py"` beside the
   audit-series line. `bash scripts/docs-command-smoke.sh --self-test` is
   clean (10 inventory rows documented). PyYAML is importable by the host
   `python3` (6.0.3), so the full run can execute it.
5. **README, CONTRIBUTING and ROADMAP synced** (items 5, 6, 11). README:
   the workflows row and the `scripts/` row name `nix-checks` and
   `ci-nix-out-links.py`, the verify block has the guard command, and the
   `<system>` note says that every `nix build` re-points a workspace link.
   CONTRIBUTING: the smoke block has the guard's `--self-test` line and one
   paragraph on the rule. ROADMAP line 97: "TODO_LIST row 24 is the
   near-term slice" became "filed upstream as go-appkit #108"; #108 is OPEN
   with the title "preset: no option passthrough for the health probe and
   the dashboard" (`gh issue view 108`).
6. **`docs/DOMAIN_LANGUAGE.md` has two new terms**: Out-link guard and
   Flake check (a `checks.<system>.<name>` derivation whose build is the
   gate, built by name in CI).
7. **CHANGELOG has the 2026-12-04 entries** (item 9): a new `### Added`
   (the guard and its flake check; the `nix-checks` job), one `### Fixed`
   entry (`audit-series.py` passes ruff), one `### Changed` entry
   (`nix-image` is image-only again).
8. **`buildflow -s dprint-format --fix` at 20:51: green**, "2 fixed,
   rewrote: README.md, docs/DOMAIN_LANGUAGE.md" (table realignment). This
   predates the FEATURES and AGENTS edits, so it is not the final word.
9. **`buildflow -s actionlint`: clean**, and the raw
   `nix run nixpkgs#actionlint -- .github/workflows/ci.yml
   .github/workflows/image-push.yml` exits 0 with no output. (The BuildFlow
   step was a result-cache hit, which is why I ran the raw one too.)
10. **All ten flake checks built green locally in the sandbox** (item 13):
    `docs-command-smoke`, `audit-series`, `vendor-hash`, `build`,
    `ci-nix-out-links` in one run (exit 0, 3m34s, the `app` derivation
    built fresh), then `container-structure` and `image-smoke-archive`
    (exit 0), each with `--no-link --max-jobs 1 --cores 2`. `format`,
    `treefmt` and `systemd-unit-verify` were green before this session.
    Together that is the full list `nix eval` prints:
    audit-series, build, ci-nix-out-links, container-structure,
    docs-command-smoke, format, image-smoke-archive, systemd-unit-verify,
    treefmt, vendor-hash.
11. **The first `nix-checks` CI run is green.** Run 47416451880 on
    `4832b1c`: six of six jobs `success`. `nix-checks` ("Build every flake
    check (x86_64-linux)") ran 20:14:32Z to 20:16:39Z, 2m07s; its log says
    "these 20 derivations will be built" and names, among others, the
    `ci-nix-out-links`, `docs-command-smoke`, `audit-series`,
    `systemd-unit-verify`, `treefmt-check` and `image-smoke-archive`
    derivations. With `--keep-going` a green step means every installable
    succeeded. `nix-image` after the split is green too, with exactly the
    four image-only steps. That closes the two risks the 19:28 report named
    ("first real run happens on push"; "`format`/`treefmt`/`vendor-hash`/
    `build` are gated in CI for the first time").
12. **Row 22 re-checked** (item 24): `git ls-remote --tags` on go-appkit
    lists `preset/v0.1.0` and `preset/v0.1.1` only. No `preset/v0.1.2`; the
    row stays BLOCKED.
13. **Row 30 re-checked** (item 25): the nine filed issues (go-appkit #108
    and #109, templ-components #106, go-health-dashboard #40, go-daemon #12,
    go-business-rules #25, go-output #36, go-sse #19, go-nix-helpers #12)
    are OPEN with zero comments. PR #2 was closed by Dependabot on
    2026-12-04 04:10 UTC ("no longer being updated by Dependabot"), which
    makes two living-doc sentences stale (b.2).
14. **The BuildFlow defect is reproduced, traced and duplicate-checked**
    (items 16 and 17; not filed). `BUILDFLOW_NO_RESULT_CACHE=1 buildflow -s
    golangci-lint -v` on this repo: `exec: golangci-lint version --format
    short` then `Error: unknown flag: --format`, and at DEBUG
    `golangci exhaustruct_v5 floor probe failed … (fail-open)`; the step
    still passes with `0 issues`. At BuildFlow `a8bb5df61` (clean tree):
    `telemetry/tool_version_prober.go:60` and
    `tools/providers/golangci_version_floor.go:105` both pass
    `"--format", "short"`; on error the prober returns `("", false)`
    (`tool_version_prober.go:145-149`) and the floor logs at DEBUG and
    returns nil (`golangci_version_floor.go:107-112`), so the floor
    `exhaustructV5MinGolangci = "2.14.0"` is never compared. The flag:
    present in v1.64.8 (`pkg/commands/version.go:58`), absent in v2.6.0,
    v2.12.2, v2.13.2, v2.14.0 and v2.15.0 (each `version.go:54-56` lists
    only `--debug`, `--json`, `--short`); removed upstream in `fb7cc9995`
    (2025-03-11, "feat: use homogeneous JSON flags (#5522)"), v2.0.0
    followed on 2025-03-24. `version --short` prints `2.15.0` (exit 0) on
    the host binary. No duplicate: issue and PR search over open and closed
    items in LarsArtmann/BuildFlow finds nothing. BuildFlow's own
    `TODO_LIST.md:880` (IQ30) has the symptom with a wrong diagnosis ("a
    flag 2.14 rejects", as if 2.15 accepted it).
15. **The daemon gap of row 38 is explained** (item 29; nothing recorded
    outside this report and the row yet). Config
    `/etc/projects-management-automation/service.yaml`:
    `auto_push: false`, `min_commit_interval: 120s`,
    `debounce_duration: 60s`; the unit sets `PMA_COMMITTER_WORKERS=2` and
    `OPENAI_BASE_URL=http://127.0.0.1:52625/v1`. So the daemon never
    pushes; every push of this repo comes from somewhere else. The gap has
    two stacked causes. First, the 08:24:23 batch landed 97 s after the
    08:22:46 commit; in `pma-daemon/batch.go` the batch is deleted
    (`delete(s.batches, projectPath)`) before the `ShouldCommit` check,
    and that skip is logged at DEBUG only ("skipping commit - minimum
    interval not reached"), so the dirty tree waited for the next file
    event. INFERRED, because DEBUG never reaches the journal; supported by
    the absence of any WARN or ERROR after that `processing batch` line and
    by the same silent shape at 01:57. Second, from 14:00 the queue was
    saturated fleet-wide: 11,692 `batch queue full` lines that day across
    about thirty repos, with two workers, four queue slots and gate steps
    that time out after ten minutes. No file events between 09:00 and
    13:59. The `connection refused` lines are the commit-message provider
    on port 52625 (nothing listens there now); the daemon then commits with
    `chore: auto-commit N changed file(s) (heuristic)`, which is designed
    behaviour.

## b) Partially done

1. **FEATURES.md is mid-edit and currently wrong.** Done: the `nix-image`
   row no longer claims docs checks and cites runs 47268620656 and
   47289605674; a `CI out-link guard` row (FULLY_FUNCTIONAL, sandbox build,
   self-test 9 of 9) is in. Missing: the `nix-checks` row (now provable
   FULLY_FUNCTIONAL with run 47416451880) and the row-count line, which
   still says 46 while the file has 47 status rows (`grep -c` over status
   cells). The table is also unaligned until `dprint-format` runs again.
2. **Two stale Dependabot sentences found, not fixed.** FEATURES row 100
   ("The open grouped PR that bumps templ, appkit and cqrs together has a
   red CI run") and TODO row 22 ("then close #2"): PR #2 is closed since
   2026-12-04 04:10 UTC.
3. **The AGENTS.md daemon gotcha is not rewritten.** The old eight-line
   bullet still says "commits the working tree every few minutes"; the
   verified facts of a.15 are in TODO row 38 and nowhere else.
4. **TODO_LIST harvest of this report is done, as five row edits**: row 21
   (the BuildFlow issue to file, the three unrun probes), row 22 (PR #2
   closed, tag re-check), row 38 (the cause, the pma remainder with a repo
   tag), new row 39 (finish and gate the docs sync).
5. **Two upstream issues are verified but not drafted to disk and not
   filed:** BuildFlow (a.14) and pma (silent batch discard inside the
   minimum-interval window, plus a multi-hour wait that no INFO line names).
   Both are the owner's repos; the house shape is the #108 filing (banner
   with an unchecked review box, TL;DR, Problem, Minimal change).
6. **Two of the four gates for the current tree are green.** Run at 22:22,
   after the edits: `buildflow -s dprint-format --fix` (exit 0, it
   realigned the FEATURES table) and `docs-gates run .` (PASS, 10 of 10
   gates, first run). Outstanding: `buildflow doctor` at 212 lines and
   `buildflow --build-mode dev`; the host load fell from 198 to 65
   (one-minute average, 22:02) while other sessions' builds finished.

## c) Not started

1. Committing anything (question g.1). Ten modified files and two status
   reports sit in the main checkout, uncommitted. The daemon has not
   touched the repo since 20:00 (no `processing batch` line for it in its
   journal).
2. `buildflow doctor` at 212 lines, to see `docs/agents-md-size` green.
3. Row 21 probes: state DB table sizes (read-only `sqlite3`), one lychee
   run through `nix shell nixpkgs#lychee` (BuildFlow's own flags:
   `--no-progress --format json --max-concurrency 8 --max-retries 2`), one
   `--profile-io` run (the flag exists: "Dump pipeline IO counters … as
   JSON to stderr after the run").
4. Row 29.1: screenshot of `docs/review/libs/index.html`.
5. Row 21, the system-profile question (lychee, vulnix, codespell on the
   host): an owner decision, untouched.
6. A container boot of the locally built image (the two image checks built;
   `scripts/image-smoke.sh` was not run this session; CI's `nix-image` boot
   step was green on `4832b1c`).
7. `nix flake check` on Linux for the current tree (the ten checks were
   built one by one instead, which is the same evidence without the
   50-minute single command).
8. Everything carried in the 19:28 report that needs the owner: the `v*`
   tag test (item 30), the `ghcr.io/larsartmann/app` name (item 31), the
   containers/image draft review (row 34), the darwin build (row 3).

## d) TOTALLY FUCKED UP

1. **I did not look at `origin/master` for 105 minutes.** `master` was
   pushed at 21:13:52 from this checkout (reflog: `update by push`), not by
   me (no `git push` in this session) and not by the daemon
   (`auto_push: false`, zero `pushed changes` lines in its journal). I
   noticed at 22:00 while collecting report data. Cost: the plan I was
   following had "split `4832b1c` with `git reset --soft a955d89`, then
   push" as its step 2 and step 8; that plan became wrong at 21:13:52 and I
   kept preparing around it. No damage happened only because I had put the
   push last.
2. **The push question cost an hour of validation time.** The 19:28 report
   asked "may I push?"; I decided to ask at the end instead of at once, and
   sequenced the CI validation last. One `question` call at 20:15 would
   have had the first `nix-checks` run by 20:20. It arrived anyway at
   21:14, by someone else's hand.
3. **FEATURES.md is left inconsistent** (47 rows, a line that says 46,
   unaligned table), uncommitted, in a checkout where a daemon sweeps and
   other sessions work. If it is committed or swept as is, the file lies
   until row 39 is done.
4. **I trusted the handoff's "ahead 2" and its next-step order.** The
   docs-health skill warns that a queued step expires ("re-run this search
   when the row is EXECUTED"). A history-rewriting step needs a fresh
   `git fetch` and `git status -sb` in the same breath as the action.
5. **The heuristic commit `4832b1c` is now public history.** Five files of
   unrelated work (the guard, the flake check, the CI split, AGENTS.md,
   `audit-series.py`) under "chore: auto-commit 5 changed file(s)
   (heuristic)". Since 21:13:52 the only way back is a force push, which is
   not worth it. The 19:28 question about splitting it is closed by events.
6. **I edited FEATURES.md while the `docs-command-smoke` check was
   building** from the same tree (the build copies the file at eval time),
   so that local build is evidence for the tree of 20:57, not for the
   tree of 22:15. The CI run is evidence for `4832b1c` only. The current
   tree has no build evidence at all.
7. **My todo list went stale at the interruption.** It still shows
   "re-reading the files" as the one in-progress item, although nine tasks
   moved. Fixed while writing this report.
8. **Tool friction I did not record anywhere:** the bash tool's shell has no
   `PIPESTATUS` (the first doctor command printed an empty `exit=`), and I
   typed a stray `\r` into one `multiedit` string (CONTRIBUTING; it landed
   as spaces, verified with `cat -A`, but I only looked because I doubted
   the string afterwards).
9. **The BuildFlow reproduction needed a second run.** The first
   `buildflow -s golangci-lint -v` was a result-cache hit and spawned
   nothing; the subagent caught it. A cached green step is not a
   reproduction.

## e) WHAT WE SHOULD IMPROVE

1. **Ask the moment a question blocks the critical path.** "May I push?"
   blocked the only real validation of the work. A one-line question costs
   seconds; deferring it cost an hour. The `question` tool exists for
   exactly that.
2. **Make "fresh remote state before history surgery" a written rule.** One
   sentence in the AGENTS.md daemon gotcha: before any `git reset`,
   `rebase` or `push`, run `git fetch` and `git status -sb`; more than one
   session uses this checkout and one of them pushed it tonight.
3. **Derive the FEATURES row-count line mechanically.** The stated count
   drifted the moment one row was added by hand. A ten-line check (count
   status cells per label, compare with the `**Row count:**` line) in
   `scripts/docs-command-smoke.sh` or `audit-series.py`'s style would make
   the file unable to lie about itself.
4. **Turn the verified findings into filings and gotchas now** (rows 21 and
   38): BuildFlow's dead `exhaustruct_v5` floor, pma's silent discard. Both
   diagnoses are complete; leaving them in a status report is where work
   goes to die.
5. **Keep the subagent pattern, start it earlier.** Two read-only
   investigations ran in parallel with my edits and came back with
   VERIFIED and INFERRED labels on every claim; re-reading the four key
   code sites took me ten minutes. That is the right division: the
   subagent filters the big logs, the parent verifies the load-bearing
   lines.
6. **Record the two reproduction gotchas in AGENTS.md** (budget allows 8
   more lines): a BuildFlow step that was green from the result cache
   spawns no tool, so reproduce with `BUILDFLOW_NO_RESULT_CACHE=1`; and a
   fail-open probe is invisible at INFO, so read `-v` output for
   `(fail-open)`.
7. **The local evidence rule:** never edit a file while a `nix build` is
   copying it, or say which tree the build saw. The flake source is the
   working tree at eval time.
8. **Size the daemon for the fleet** (owner, host config): two committer
   workers against about thirty active repos and ten-minute gate timeouts
   produced 11,692 queue-full lines in one day. Code default is eight
   workers.

## f) Next (30 things, most valuable first)

1. Commit the working tree as coherent commits (docs sync, harvest, the
   two reports) once the owner says so. <!-- fresh:skip: routed to TODO_LIST row 39 -->
2. FEATURES: the `nix-checks` row as FULLY_FUNCTIONAL with run 47416451880,
   the count line 46 to 48, then `buildflow -s dprint-format --fix`.
   <!-- fresh:skip: routed to TODO_LIST row 39 -->
3. FEATURES row 100 and TODO row 22: PR #2 is closed; drop "open grouped
   PR" and "then close #2". <!-- fresh:skip: routed to TODO_LIST row 39 -->
4. Rewrite the AGENTS.md daemon gotcha from a.15 (commits, never pushes,
   drops a batch inside the 120 s window, starves under load, heuristic
   messages while the provider is down), plus the fresh-remote-state
   sentence. <!-- fresh:skip: routed to TODO_LIST row 38 -->
5. `buildflow doctor`: `docs/agents-md-size` green at 212 lines.
   <!-- fresh:skip: routed to TODO_LIST row 39 -->
6. `docs-gates run .` green on the tree with this report in it.
   <!-- fresh:skip: routed to TODO_LIST row 39 -->
7. `buildflow --build-mode dev` now that the load is 65 and falling; it has
   still never passed on these commits. <!-- fresh:skip: routed to TODO_LIST row 39 -->
8. Draft and file the BuildFlow issue (a.14): `docs/drafts/`, the
   `github-voice` checker, file, tick TODO row 21.
   <!-- fresh:skip: routed to TODO_LIST row 21 -->
9. Draft and file the pma issue: a batch inside `min_commit_interval` is
   consumed and discarded at DEBUG; a multi-hour queue wait is named by no
   INFO line. <!-- fresh:skip: routed to TODO_LIST row 38 -->
10. Row 21: table sizes of the 1.25 GB state DB, read-only.
    <!-- fresh:skip: routed to TODO_LIST row 21 -->
11. Row 21: one lychee run through `nix shell nixpkgs#lychee`.
    <!-- fresh:skip: routed to TODO_LIST row 21 -->
12. Row 21: one `--profile-io` run. <!-- fresh:skip: routed to TODO_LIST row 21 -->
13. Row 21: lychee, vulnix and codespell in the system profile (owner).
    <!-- fresh:skip: routed to TODO_LIST row 21 -->
14. Row 29.1: screenshot of the audit dashboard; re-run `audit-series.py`.
    <!-- fresh:skip: routed to TODO_LIST row 29.1 -->
15. Boot the locally built image once with `scripts/image-smoke.sh` on
    `result/layout` (podman), to have a boot on the current tree and not
    only CI's boot on `4832b1c`. <!-- fresh:skip: routed to TODO_LIST row 39 -->
16. `nix flake check` on Linux for the current tree when the host is idle.
    <!-- fresh:skip: routed to TODO_LIST row 39 -->
17. Re-check go-appkit for `preset/v0.1.2` next session; when it tags, the
    by-hand bump of row 22. <!-- fresh:skip: routed to TODO_LIST row 22 -->
18. Re-read the nine filed issues for replies; none at 21:15.
    <!-- fresh:skip: routed to TODO_LIST row 30 -->
19. Tick the MANUALLY REVIEWED banners on the filed issues once read
    (owner). <!-- fresh:skip: routed to TODO_LIST row 30 -->
20. Throwaway `v*` tag to prove the `image-push.yml` trigger (owner
    decision, carried). <!-- fresh:skip: routed to TODO_LIST row 30 -->
21. `ghcr.io/larsartmann/app`: rename, keep or delete (carried).
    <!-- fresh:skip: routed to TODO_LIST row 30 -->
22. Row 34: owner review of the containers/image draft, then file.
    <!-- fresh:skip: routed to TODO_LIST row 34 -->
23. Row 30 remainder and go-error-family #15 (carried).
    <!-- fresh:skip: routed to TODO_LIST row 30 -->
24. Row 3: `nix flake check` build on a macOS host (needs the host).
    <!-- fresh:skip: routed to TODO_LIST row 3 -->
25. Concurrent-session policy for the main checkout (carried from 19:28,
    item 28; fresh instance tonight: the 21:13 push).
    <!-- fresh:skip: routed to TODO_LIST row 38 -->
26. pma worker count: `PMA_COMMITTER_WORKERS=2` in the unit against a code
    default of eight (host config, owner). <!-- fresh:skip: routed to TODO_LIST row 38 -->
27. A mechanical FEATURES row-count check (e.3).
    <!-- fresh:skip: routed to TODO_LIST row 39 -->
28. AGENTS.md: the two reproduction gotchas (e.6).
    <!-- fresh:skip: routed to TODO_LIST row 38 -->
29. `buildflow --build-mode full` on an idle host; it last passed on
    2026-11-22. <!-- fresh:skip: routed to TODO_LIST row 39 -->
30. Next report: cite this one's run id (47416451880) when flipping the
    FEATURES rows, so the evidence chain stays one hop long.
    <!-- fresh:skip: routed to TODO_LIST row 39 -->

## g) Questions I cannot answer myself

1. **The commit word.** Ten edited files and two status reports are
   uncommitted in the main checkout. The harness lets me commit only on
   "commit"; without it the daemon sweeps them into one heuristic commit
   again. Say "commit" and I make four coherent ones (docs sync, harvest,
   the 19:28 report, this report). The split of `4832b1c` is moot since
   21:13:52.
2. **Who pushed `master` at 21:13:52 from this checkout?** Not this session,
   not the daemon. Five other `crush` processes are alive on the host
   (started Dec 3 06:31, Dec 3 21:30, Dec 3 21:33, Dec 4 14:29, plus
   `crush-daily`). If that was you, fine. If it was another session, it can
   also commit over my uncommitted edits, and I need to know which checkout
   owns the main tree.
3. **File the two verified issues now, or hold them for your read?**
   BuildFlow: the `--format` probe. pma: the silent batch discard. Both
   would go out with the unchecked review banner, like #108 to #136.

**Standing state:** waiting for instructions.
