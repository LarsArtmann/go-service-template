# Status 2026-12-06 07:58 — six upstream issues filed, dev gate green (76/0), owner landed the tree as `9ad0f83`, the daemon still holds every Go repo

**Scope line.** This report covers one manager session, 2026-12-05 14:27 to
2026-12-06 07:58, on top of the 2026-12-05 13:08 report (line-level evidence
for everything before 13:15 yesterday is there and is not repeated). VERIFIED
in this session, each with its command: `date`; `git status --short`, `git
log`, `git ls-remote origin master`, `git show --stat 9ad0f83`; `gh run list`
(run 47619668307 on `9ad0f83`, conclusion `success`); `gh issue view` on the
six filed issues (all OPEN, zero comments); `buildflow --build-mode dev` three
times (13:08 yesterday via the earlier report: exit 69, 75/1; 07:08 today:
exit 0, 76/0 with a shfmt warning; 07:16 today after the shfmt fix: exit 0,
76/0 in 59.5 s; logs `/tmp/gst-devgate-final2-plain.txt`);
`buildflow -s vulnix -v` five times; `buildflow -s dprint-format --fix` (5
files formatted) and `-s shfmt --fix` (2 comment spacings); `docs-gates run
.` (10/10 PASS at 05:46 and 07:02, before this report existed);
`bash scripts/docs-command-smoke.sh --self-test` (clean, 50 rows);
`nix build .# -o result` (exit 0 in 1m10s on the lock now in the tree);
`nix build .#checks.x86_64-linux.docs-command-smoke` and
`.audit-series` (both exit 0, by subagents); read-only `sqlite3` on the
BuildFlow state DB (`dbstat`, page and freelist pragmas, row dates); the
daemon journal (`journalctl -u projects-management-automation.service`).
NOT verified: the job-level detail of CI run 47619668307 (only its overall
conclusion was read); whether BuildFlow's other JSON-parsing tools share the
`vulnix` parse defect (#142 names the mechanism, only vulnix was run); why the
boot-started daemon process was spared the read-only cache (open in pma #358);
whether CVE-2026-6238 on glibc 2.44 is a CPE false positive (its text ends at
2.43; not checked against NVD data); the content and intent of another
actor's uncommitted edits in the pma checkout. HEAD is `9ad0f83`, equal to
`origin/master`; the working tree was clean at 07:47:20 and holds only this
report.

**The three review questions, up front.** Forgotten: the `journalctl`
check and the heuristic-message sentence fell out of AGENTS.md in one pass
and had to be put back; three tool facts (no `PIPESTATUS` in this shell,
`test -w` instead of `touch` in a store path, the Z.ai five-hour usage limit)
are still recorded nowhere durable. Better: I encoded two inherited claims
into AGENTS.md before verifying them ("every Go build gate fails", "symlink
into the nix store"); both were wrong and cost one extra round on that file.
I also used GLM-5.4 for nearly every dispatch, and the five-hour limit then
killed three runs at about 22:18, which cost about seven hours of dead time
until the resume at 05:03. Still to improve: the six issue bodies are long
(pma #358 is 13.2 KB against a 2.8 KB house example) and none has been
reviewed; the docs cadence is at its limit with this report (16 reports, see
b.6); the daemon outage is fully diagnosed and still not fixed.

## a) Fully done

1. **Six upstream issues are filed and verified** (`gh issue view`, each
   body byte-equal to its draft under `docs/drafts/`, review banner
   unchecked, Crush footer present):

   | Issue                                                                                | Bytes  | What it says                                                                                                                                                                                                                                                                            |
   | ------------------------------------------------------------------------------------ | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
   | BuildFlow [#143](https://github.com/LarsArtmann/BuildFlow/issues/143)                | 5,974  | Owner-ordered: the db-size preflight WARN fires on every run (94 preflight rows on 2026-12-05, 101 recorded runs) and cannot clear, because the threshold is a fixed 1 GiB while retention keeps 90 days. Ask: take it out of the per-run preflight. No banner, the owner asked for it. |
   | BuildFlow [#142](https://github.com/LarsArtmann/BuildFlow/issues/142)                | 5,983  | The vulnix step turns red when a line follows the JSON array: stderr is appended after stdout since BuildFlow `822bd5231` (2026-11-28), and the extractor tolerates text only before the array. Scratch replay: 21 findings without the line, none with it.                             |
   | BuildFlow [#141](https://github.com/LarsArtmann/BuildFlow/issues/141)                | 7,864  | golangci-lint v2 rejects `version --format short`, so the exhaustruct_v5 floor always fails open. Ask: bare `version` for the floor (both majors accept it), WARN on a failed probe, a fixture.                                                                                         |
   | go-filewatcher [#88](https://github.com/LarsArtmann/go-filewatcher/issues/88)        | 6,495  | `Debouncer` calls `done()` after `timer.Stop()` returned false: `panic: sync: negative WaitGroup counter`. This is what killed the daemon on 2026-12-04 at 22:20:46. Reproduced 10 of 10 runs; the fix ran 18 to 23 million calls without a panic on a scratch copy.                    |
   | pma [#358](https://github.com/LarsArtmann/projects-management-automation/issues/358) | 13,248 | A cache write failure in the build gate is logged as `tree does not build` with an exponential cooldown, and the held batch gets no timed retry. Host suggestion inside: `Environment=GOCACHE=/var/lib/pma/go-build`.                                                                   |
   | pma [#357](https://github.com/LarsArtmann/projects-management-automation/issues/357) | 7,542  | A batch inside `min_commit_interval` (120 s) is discarded at DEBUG instead of retried.                                                                                                                                                                                                  |

2. **The dev gate is green.** Its only red step, `vulnix`, is fixed on this
   side: `.buildflow.yml` sets `BUILDFLOW_VULNIX_RUNTIME_CLOSURE: "1"` (one
   finding, glibc-2.44-57, instead of 21 nixpkgs toolchain packages that
   never ship), and `./result` was rebuilt (`app-4832b1c…-dirty`, 1m10s).
   Final runs: `buildflow --build-mode dev` exit 0, 76 success, 0 failed.
   The 26 remaining findings are advisory (art-dupl 4, erraudit 2,
   md-go-validator 11 on old drafts, pytest 0 items, nix-checker's known
   false positive, vulnix's glibc warning).
3. **The FEATURES row-count gate exists and is proven.**
   `scripts/docs-command-smoke.sh --self-test` re-derives the `**Row
   count:**` line of FEATURES.md from the tables' status cells. Clean on the
   host, FAIL naming the drift on a copy that said `49 rows`, green inside
   the Nix sandbox (also reached by `nix-flake-check` in the dev gate).
4. **The daemon crash has a cause.** The 13:08 report listed the exit with
   status 2 as unexplained. It is the go-filewatcher panic (#88), one line in
   the journal before `Main process exited`.
5. **The daemon gate mechanism is corrected** (journal, 2026-12-04 22:21:44
   to 2026-12-05 18:40): 1,162 `tree does not build` lines in 145 repos, 977
   of them `read-only file system` in 134 repos, while 439 commits landed,
   178 in 17 repos with a `go.mod`. The gate fails only when `go` must write
   a cache entry. `~/.cache/go-build` is a symlink chain that ends at
   `/mnt/buildcache/go-build`, read-only inside the unit because `/mnt` is
   outside `ReadWritePaths`.
6. **AGENTS.md states the daemon's real contract** in 18 lines (file at 215
   of 220 lines, doctor line green): commits, never pushes; heuristic
   messages while `127.0.0.1:52625` is down; interval discard (pma #357);
   Go gate failure since the 22:21 restart (pma #358); queue starvation; the
   `journalctl` check; commit coherent work yourself; shared checkout, stage
   own paths, `git fetch` before a history rewrite.
7. **Small fixes:** `docs/review/libs/README.md:77` linked `AGENTS.md` one
   level short (the link checker's only finding; lychee now 0 errors);
   `scripts/audit-series.py:184` unused `offset` is `_` (vulture clean);
   two comment spacings in the smoke script (shfmt clean).
8. **Living docs are synced:** FEATURES.md has the rows `FEATURES row-count
   gate` and `vulnix runtime-closure scan` (50 rows: 40 FULLY_FUNCTIONAL, 6
   PARTIALLY_FUNCTIONAL, 0 BROKEN, 4 DISABLED, 0 PLANNED, machine-checked);
   TODO rows 21, 38, 39 rewritten and row 40 added; CHANGELOG has five dated
   entries; the README policy cell names all four policies.
9. **Row 21's three probes ran.** State DB: 1.25 GiB, 328,197 pages, 0 free
   pages; `step_outputs` 368.6 MB plus 325.9 MB of indexes, `step_timings`
   218.2 MB plus 359.1 MB; retention is 90 days hardcoded
   (`execution/timings_setup.go:20`), the oldest row is from 2026-09-08, so
   the per-run GC deletes nothing before about 2026-12-07 and VACUUM
   reclaims nothing. One lychee run (one finding, fixed). One
   `--profile-io` run (0 files hashed, 8 db writes, `1 lost to write
   failures`).
10. **The owner landed the whole tree** as `9ad0f83` at 07:47:20 ("chore:
    land the Dec 4-6 doc sync, new gates and vulnix scan scope") and pushed
    it; CI run 47619668307 on it concluded `success`.

## b) Partially done

1. **vulnix is green, not clean.** One warning stays (glibc-2.44-57:
   CVE-2026-5435, CVSS 7.3; CVE-2026-6238, 6.5); no newer glibc exists in
   the locked or the registry nixpkgs. The step turns red again whenever
   nix prints a line after the array, until BuildFlow #142 lands (row 40).
2. **Six issues filed, none reviewed.** All carry the unchecked review
   banner except #143; zero comments; the fixes are upstream.
3. **The daemon outage is diagnosed, not fixed.** Since 2026-12-05 19:00 it
   logged 16,524 more `read-only file system` lines (07:58 today) while 294
   heuristic commits landed in non-Go repos; same process, MainPID 1047660.
   The fix is one line of host config plus a restart, the owner's call.
   Another actor holds uncommitted edits in the pma checkout
   (`pma-daemon/batch.go`, `buildgate.go`, `committer/committer.go`, four
   docs); not read.
4. **Row 21 is half closed.** Remaining: `buildflow upgrade` (binary
   `478945b`, BuildFlow HEAD `6287ca2a4`, three commits behind);
   `ghcr.io/larsartmann/app` pullability needs a `read:packages` token; the
   ten tools `buildflow doctor` reports missing run through the
   `nix run nixpkgs#...` fallback (devShell or host profile, owner decision).
5. **TODO row 39 is stale as of 07:47:20.** It still says the tree waits for
   the commit word and names five commit groups; the owner landed one
   commit. The row has no remainder and should leave for the CHANGELOG
   (harvest of this report).
6. **Docs cadence has no headroom.** 15 unarchived reports against a
   threshold of 15 before this report; this is the 16th, so
   `docs-gates run .` reports ARCHIVE-OVERDUE until a resolved report is
   archived (harvest of this report).
7. **The subagent pipeline broke once.** Three runs died at about 22:18 on
   the Z.ai five-hour usage limit (0 tool calls, no partial edits) and were
   re-sent at 05:03 after a connectivity check.

## c) Not started

1. Row 29.1: the in-repo screenshot of `docs/review/libs/index.html`.
2. A local image boot with `scripts/image-smoke.sh` after the `flake.lock`
   change; CI's `nix-image` on `9ad0f83` is green, so it was not repeated.
3. `buildflow upgrade`.
4. Replies or triage on the nine issues filed 2026-12-03 (still open, zero
   comments) and on the six above.
5. Row 22: go-appkit still has only `preset/v0.1.0` and `preset/v0.1.1`
   (checked 2026-12-05 15:15).
6. Row 3: the darwin `nix flake check` (needs a darwin host).
7. A durable record of three tool facts: this shell has no `PIPESTATUS`;
   probe a store path with `test -w`, never `touch`; the Z.ai five-hour
   limit kills queued subagents with no partial writes.
8. CONTRIBUTING's smoke-script line does not mention the row-count gate
   (FEATURES carries it; judged not worth a separate edit).

## d) TOTALLY FUCKED UP

1. **The daemon holds every Go repo in the fleet, third day.** Cause known
   to the line (pma #358, go-filewatcher #88), fix known
   (`Environment=GOCACHE=/var/lib/pma/go-build` in the unit, then restart),
   not applied: host config is the owner's.
2. **Three days of work sat uncommitted until the owner did it himself.**
   The harness forbids committing without the word, the daemon could not
   take the tree, and I asked for the word once at the end instead of at
   each milestone. Row 39 planned five coherent commits; the owner landed
   one.
3. **I encoded two inherited claims before verifying them.** The AGENTS.md
   brief said "every Go build gate fails" and "symlink into the nix store";
   the journal shows "fails when `go` must write a cache entry" and "symlink
   chain ending at `/mnt/buildcache`". One wasted round on a file that sits
   five lines under its cap.
4. **I burned the provider budget.** Four GLM-5.4 agents at once, then
   more; the five-hour limit hit at about 22:18 and cost roughly seven hours.
5. **My first reading of the red vulnix step was half wrong.** I reported
   "exit 2 is findings, not a crash" before the diagnosis showed the step
   was red because of the parse bug, not the findings. Corrected in the next
   message, but the first statement was premature.
6. **Unit slip:** I wrote "1.28 GB" for the state DB; it is 1.25 GiB.
7. **A chained command aborted before `gh issue create`** on a bad grep
   pattern; caught and re-run, no damage.
8. **Issue length:** pma #358 is 4.7 times the house example. I judged the
   evidence worth it and trimmed only the table.
9. **Evidence in `/tmp` is not safe here.** Two captured logs vanished
   mid-run (tmpfs, another actor's cleanup); the vulnix capture survived
   only in a trash directory.
10. **A fleet-wide `nix flake update` by another actor** (2026-12-05 18:31
    to 19:15, host load up to 527) rewrote `flake.lock` in dozens of repos
    with no commit; here it was swept into `9ad0f83` ("included as found").
    CI is green on it, so no damage, but the provenance of that lock is one
    sentence in a commit body.

## e) WHAT WE SHOULD IMPROVE

1. **pma:** default `GOCACHE` in the NixOS module; classify infrastructure
   failures separately from a broken tree; timed retry of a held batch
   (#358); keep a batch that lands inside the interval (#357).
2. **go-filewatcher:** call `done()` only when `Stop()` returned true, and
   make the callback remove only its own entry (#88).
3. **BuildFlow:** decode the first JSON value and stop (#142); probe
   golangci-lint with bare `version`, WARN on a failed floor probe, add a
   fixture that fires the flag (#141); take `db-size` out of the per-run
   preflight and derive the threshold from retention (#143); close #139 as a
   duplicate of #137. Since `822bd5231` flipped the stderr order for every
   tool, every JSON parser in `tools/providers` deserves one "payload then
   stderr line" test, not only vulnix.
4. **This repo:** the row-count gate pattern can guard the TODO status
   counts the same way; the report pipeline needs a cadence check before a
   report is written, not after.
5. **Manager process:** GLM-5.3-Flash for edits, GLM-5.4 only for drafts
   and investigations; keep one of the four slots free for retries; ask for
   the commit word at every milestone, not once at the end; verify an
   inherited claim with one command before it enters AGENTS.md.
6. **Evidence handling:** keep captured logs under an ignored path in the
   repo, never `/tmp` on this host.
7. **Draft prompts:** state a byte cap (6 KB) up front; the three drafts
   written with one stayed under it, the two without went to 7.5 and
   13.2 KB.
8. **The daemon's commit messages:** heuristic while `127.0.0.1:52625` is
   down; bring the endpoint up or stop generating messages.

## f) Next (32 things, most valuable first)

1. Host: set `Environment=GOCACHE=/var/lib/pma/go-build` in the pma unit
   and restart it; every Go repo is held until then (owner).
   <!-- fresh:skip: routed to TODO_LIST row 38 -->
2. Land go-filewatcher #88 (`done()` only when `Stop()` returned true),
   then bump pma past v2.4.3. <!-- fresh:skip: routed to TODO_LIST row 38 -->
3. Land pma #358: infrastructure failures get their own message and no
   streak; a held batch is retried on a timer.
   <!-- fresh:skip: routed to TODO_LIST row 38 -->
4. Land pma #357: keep a batch that lands inside `min_commit_interval`.
   <!-- fresh:skip: routed to TODO_LIST row 38 -->
5. Land BuildFlow #142 (decode the first JSON value; regression test
   "array, then a nix stderr line"); until then the vulnix step is red
   under nix lock contention. <!-- fresh:skip: routed to TODO_LIST row 40 -->
6. Add the "payload then stderr line" test to every JSON-parsing tool in
   BuildFlow's `tools/providers`, since `822bd5231` flipped the order for
   all of them. <!-- fresh:skip: routed to TODO_LIST row 40 -->
7. Land BuildFlow #141 (bare `version` for the floor, WARN on a failed
   probe, a fixture). <!-- fresh:skip: routed to TODO_LIST row 21 -->
8. Land BuildFlow #143 (db-size out of the per-run preflight,
   retention-derived threshold); close #139 as a duplicate of #137.
   <!-- fresh:skip: routed to TODO_LIST row 21 -->
9. Review and tick the banners on #141, #142, #357, #358 and #88.
   <!-- fresh:skip: routed to TODO_LIST row 38 -->
10. Close TODO row 39: the tree landed as `9ad0f83`, CI green.
    <!-- fresh:skip: routed to TODO_LIST row 39 -->
11. Docs cadence: annotate and archive the resolved reports among the 16
    unarchived ones; the battery is over its threshold with this report.
    <!-- fresh:skip: routed to TODO_LIST row 41 -->
12. `buildflow upgrade` (binary `478945b`, three commits behind).
    <!-- fresh:skip: routed to TODO_LIST row 21 -->
13. Triage the 26 advisory gate findings one by one (erraudit at
    `internal/app/service.go:95` and `:103`, art-dupl in three test files,
    the python `.gitignore` patterns, the gohumanize recommendation, the 11
    md-go-validator hits on old drafts): fix or record as accepted.
    <!-- fresh:skip: routed to TODO_LIST row 21 -->
14. Record the three tool facts durably (no `PIPESTATUS`, `test -w`, the
    Z.ai five-hour limit). <!-- fresh:skip: routed to TODO_LIST row 21 -->
15. Decide devShell or host profile for the ten tools `buildflow doctor`
    reports missing. <!-- fresh:skip: routed to TODO_LIST row 21 -->
16. Confirm `ghcr.io/larsartmann/app` is pullable (needs a `read:packages`
    token). <!-- fresh:skip: routed to TODO_LIST row 21 -->
17. Re-check glibc-2.44-57 (CVE-2026-5435) on the next `flake.lock` bump.
    <!-- fresh:skip: routed to TODO_LIST row 40 -->
18. Decide whether CVE-2026-6238 is a CPE false positive on 2.44 (its range
    ends at 2.43) and whitelist it if so.
    <!-- fresh:skip: routed to TODO_LIST row 40 -->
19. Refresh `./result` whenever it predates `flake.lock`, so the vulnix
    scan target is current. <!-- fresh:skip: routed to TODO_LIST row 40 -->
20. Row 22: take the preset bump by hand when `preset/v0.1.2` tags.
    <!-- fresh:skip: routed to TODO_LIST row 22 -->
21. Reply to or triage the nine issues filed 2026-12-03 (all open, zero
    comments). <!-- fresh:skip: routed to TODO_LIST row 30 -->
22. Row 29.1: the screenshot of `docs/review/libs/index.html`.
    <!-- fresh:skip: routed to TODO_LIST row 29.1 -->
23. Row 3: the darwin `nix flake check`. <!-- fresh:skip: routed to TODO_LIST row 3 -->
24. pma: `PMA_COMMITTER_WORKERS=2` against a default of eight starves the
    queue under load (11,692 `batch queue full` lines on 2026-12-04); owner
    host decision. <!-- fresh:skip: routed to TODO_LIST row 38 -->
25. pma `go.mod:118` marks the direct dependency go-filewatcher as
    `// indirect` (side finding of the #88 investigation).
    <!-- fresh:skip: routed to TODO_LIST row 38 -->
26. Bring up `127.0.0.1:52625` or stop the daemon writing heuristic commit
    messages. <!-- fresh:skip: routed to TODO_LIST row 38 -->
27. The BuildFlow `timing: 1 lost to write failures` line seen in the
    `--profile-io` run and `begin tx failed ... context deadline exceeded`
    in the lychee run: ask whether the timings writer drops records under
    contention. <!-- fresh:skip: routed to TODO_LIST row 21 -->
28. CONTRIBUTING: mention the row-count gate next to the smoke-script
    command. <!-- fresh:skip: routed to TODO_LIST row 21 -->
29. One local image boot with `scripts/image-smoke.sh` on the new
    `flake.lock`, to match the green CI run locally.
    <!-- fresh:skip: routed to TODO_LIST row 40 -->
30. A second mechanical count gate for the TODO status cells, the same
    pattern as the FEATURES row-count gate.
    <!-- fresh:skip: routed to TODO_LIST row 21 -->
31. Verify the six drafts under `docs/drafts/` against the live issue
    bodies (dprint reformatted two of them after filing; content only
    differs in whitespace). <!-- fresh:skip: routed to TODO_LIST row 39 -->
32. The handoff lesson from the 13:08 report stands: label each handoff
    step "needs answer" and stamp its expiry.
    <!-- fresh:skip: routed to TODO_LIST row 21 -->

## g) Questions I cannot answer myself

1. **The pma unit.** May I apply `Environment=GOCACHE=/var/lib/pma/go-build`
   to `projects-management-automation.service` and restart it, or is the
   session that holds uncommitted edits in `pma-daemon/batch.go`,
   `buildgate.go` and `committer/committer.go` doing that? Host config is
   yours, and I cannot tell whose edits those are or how far they are meant
   to go.
2. **Where do the ten missing tools belong** (bandit, codespell, interrogate,
   lychee, mypy, prettier, pytest, pyupgrade, vulnix, vulture): this repo's
   devShell, or your host profile? Today they run through
   `nix run nixpkgs#...`, which works but waits on the nix lock whenever
   another process fetches. Row 21 has carried this since 2026-12-03.
3. **The open issues I filed: close BuildFlow #139 as a duplicate of #137,
   and do you want pma #358 cut to the essentials?** It is 13.2 KB; closing
   an issue and rewriting a filed body are judgment calls on your tracker.
