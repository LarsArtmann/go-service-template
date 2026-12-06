# Status 2026-12-05 13:08 — the auto-commit daemon fails every Go build gate since its 22:21 restart (read-only Go cache), FEATURES finished, ten files still uncommitted, dev gate green except `vulnix`

**Scope line.** This report covers the same working tree as the 2026-12-04
22:15 report (line-level evidence for everything before 22:30 yesterday is
there and is not repeated), plus what changed overnight and this morning's
first fourteen minutes. VERIFIED today, each with its command: `date`;
`git status --short`, `git log`, `git ls-remote origin master`; `gh run
list`; `/proc/loadavg`; the daemon's journal (restart lines, the
`read-only file system` lines and their counts); `/proc/1047660/environ`;
the unit's sandbox lines; the `~/.cache/go-build` symlink and its target;
`go build ./...` and `go vet ./...` by hand (both exit 0); an `awk` count of
the FEATURES status cells; `buildflow -s dprint-format --fix` (13:08,
green). Also run after the first draft, 13:08 to 13:11: `buildflow doctor`
(the `docs/agents-md-size` line is green at 212 lines), `buildflow
--build-mode dev` (exit 69: 75 steps green, 1 failed, `vulnix`; log in
`/tmp/gst-devgate-2026-12-05.txt`), `docs-gates run .` with this report in
the tree (PASS, first run). NOT verified: why the daemon built Go repos
fine before its restart; who pushed `master` at 21:13:52 yesterday; the
cause of the `vulnix` fallback's exit 2 (its output in the log is `[` and
`]`). HEAD is `4832b1c`, equal to `origin/master`.

## a) Fully done

1. **FEATURES.md is finished and consistent.** Added today: the
   `nix-checks` row as FULLY_FUNCTIONAL (first run 47416451880 on
   `4832b1c`, green in 2m07s, "these 20 derivations will be built"; all
   ten checks also green locally in the sandbox on 2026-12-04); the
   Dependabot note now says PR #2 was closed by Dependabot on 2026-12-04.
   The row-count line reads 48 rows. VERIFIED: `awk` over the status cells
   gives 39 `FULLY_FUNCTIONAL`, 5 `PARTIALLY_FUNCTIONAL`, 0 `BROKEN`,
   4 `DISABLED`, 0 `PLANNED`, 48 total, which is what the line says.
2. **A wrong count that predates this session is corrected with it.** The
   old line said 38 `FULLY_FUNCTIONAL` and 4 `PARTIALLY_FUNCTIONAL` over
   46 rows; the real split was 37 and 5 (the pre-commit hook row is
   PARTIALLY_FUNCTIONAL). The total was right, the split never was.
3. **TODO row 39 is rewritten** to what remains (doctor line, docs
   battery, dev gate, commits) and names the daemon as the reason the
   tree is still uncommitted; its done parts are a dated note.
4. **`buildflow -s dprint-format --fix` at 13:08: green** after the
   FEATURES and TODO edits (the FEATURES table realigned).
5. **The tree builds and vets by hand:** `go build ./...` exit 0,
   `go vet ./...` exit 0 (12:58, go1.27.4, `GOCACHE` is
   `/mnt/buildcache/go-build` in my shell).
6. **Nothing moved overnight:** HEAD `4832b1c` = `origin/master`; CI's
   latest run is still 47416451880 (green); the daemon has not committed
   in this repo since 2026-12-04 16:38:39.
7. **The reason the daemon stopped committing is found, with evidence
   (below, a.9 to a.11).** It is not this tree.
8. **The 22:15 report's harvest is in place** (rows 21, 22, 38 amended,
   row 39 added) and its thirty next items are routed.
9. **The daemon restarted itself yesterday at 22:21 and has failed every
   Go build gate since.** VERIFIED in the journal:
   `22:21:38 projects-management-automation.service: Main process exited,
   code=exited, status=2`, `Failed with result 'exit-code'`, then
   `22:21:44 Scheduled restart job, restart counter is at 1`
   (`NRestarts=1`, new `MainPID=1047660`). The first `read-only file
   system` line is at 22:21:44, one second after the restart; the last I
   saw is 12:59:53 today. By 13:00 there are 1,172 such lines in 60
   distinct repos (`open /home/lars/.cache/go-build/<xx>/<hash>-d:
   read-only file system`, reported as `build-gate: tree does not build,
   commit deferred (held, not discarded)`). The daemon made 283 commits
   since the restart, so repos that need no Go build still go through.
10. **The mechanism.** The daemon's process has `HOME=/home/lars` and no
    `GOCACHE` (`/proc/1047660/environ`), so `go` uses
    `~/.cache/go-build`, which is a home-manager symlink into the nix
    store (`/nix/store/52vs9bi2gbkh6ik73ahrl65p909nbbkl-home-manager-files/.cache/go-build`,
    link dated 2026-12-02 07:58, a seeded cache: directories `00`, `01`,
    `02`, …). The unit runs under `ProtectSystem=strict` with
    `ReadWritePaths=/home/lars /run/project-discovery /var/lib/pma`, so
    that store path is read-only for the daemon and a cache miss cannot be
    written. My shell is not affected because its `GOCACHE` is
    `/mnt/buildcache/go-build` (ext4, writable, 90 GB free).
11. **This repo's part.** The daemon tried twice, 22:28:19 (`events=3
    files=3`, gate 436 ms, `streak=1 cooldown=5m0s`) and 22:29:48
    (`events=1 files=1`, `streak=2 cooldown=10m0s`), both times on the
    `read-only file system` output naming `internal/api/routes.go:9:2`,
    `internal/app/service.go:14:2` and `:15:2`. Since 22:29:48 the journal
    has no line for this repo at all: fourteen and a half hours with the
    batch "held" and never retried.
12. **The AGENTS.md size line is green:** `buildflow doctor` at 13:08
    prints `✓ docs/agents-md-size`, "AGENTS.md has 212 lines (max: 220)".
    The same run: 68 passed, 2 warnings (binary one commit behind, state
    DB size), 10 failed, all ten tools that are not installed.
13. **`nix flake check` passes on Linux for this tree:** the dev gate's
    `nix-flake-check` step ran 36.1 s and is green, as are `nix-build`
    (41 s) and `test-race` (16.5 s). This closes the carried item from
    yesterday's reports.

## b) Partially done

1. **The dev gate ran and failed on one environment step.**
   `buildflow --build-mode dev` at 13:08, 56.9 s, exit 69: "75 success,
   1 failed". Build, race tests, coverage, golangci-lint, the nix steps
   and the docs gates are green; `vulnix` failed with
   `[infrastructure:cmd.stream] wait for vulnix: exit status 2`. vulnix is
   neither on PATH nor in the devShell, and BuildFlow's fallback (`nix
   run nixpkgs#vulnix`) printed `[` and `]` and exited 2. So the gate has
   still not passed on these commits, now for one named reason that is
   not in this tree. Two notes from the same log: `pytest-test` collected
   0 items (a green no-op), and `vulture` reports
   `scripts/audit-series.py:184: unused variable 'offset' (60% confidence)`
   as an INFO.
2. **`docs-gates run .` at 13:11: PASS** with this report in the tree (first
   run), after `buildflow -s dprint-format --fix` (green).
3. **AGENTS.md still carries the old daemon bullet** ("commits the
   working tree every few minutes"). The verified facts, now including
   the Go-cache one, are in TODO row 38 and in this report only. The file
   is 212 lines; the budget has 8 more.
4. **Three own-repo issues are verified and unfiled:** BuildFlow's
   `--format` probe (22:15 report, a.14); pma's silent batch discard
   inside `min_commit_interval` (22:15 report, a.15); and today's: pma
   treats a read-only Go cache as "tree does not build" and puts every Go
   repo into cooldown for a host fault, and a held batch is never
   retried. No draft file exists for any of them.
5. **Ten files and three status reports are uncommitted**, in the main
   checkout, since 20:51 yesterday. The daemon cannot take them (a.9 to
   a.11); only a session can commit them.

## c) Not started

1. Any commit (question g.2).
2. The AGENTS.md daemon gotcha, the fresh-remote-state sentence, and the
   two BuildFlow reproduction gotchas.
3. The issue drafts under `docs/drafts/` and the filings.
4. Row 21 probes: state DB table sizes, one lychee run, one
   `--profile-io` run.
5. Row 29.1: the audit dashboard screenshot.
6. A container boot of the locally built image on this tree.
7. `nix flake check` on Linux for the current tree; the full-mode gate on
   an idle host.
8. Carried owner items: the `v*` tag test, the `ghcr.io/larsartmann/app`
   name, the containers/image draft review (row 34), the darwin build
   (row 3), the system-profile question (row 21), the worker count.

## d) TOTALLY FUCKED UP

1. **I wrote into the nix store.** To test whether the cache path was
   writable I ran `touch` on a new file inside
   `/nix/store/52vs9bi2…-home-manager-files/.cache/go-build/`. It
   succeeded (the store is writable for my user), which is exactly why I
   must never do it: a store path is supposed to be immutable. I trashed
   the zero-byte file at once and verified it is gone. Use `test -w` next
   time.
2. **"RIGHT NOW" took thirty minutes yesterday.** The owner asked at
   about 22:00; the 22:15 report file existed at 22:15 and my answer went
   out at 22:30, after harvest edits and two gate runs. Today it is
   fourteen minutes of fact-finding before this file. The daemon finding
   is worth those minutes; yesterday's harvest-before-answer was not the
   owner's priority. Write the report first, gate it after.
3. **I parked two-line fixes that the owner told me to make on sight.**
   The stale Dependabot sentences (PR #2 closed) were known at 21:15
   yesterday and fixed at 13:05 today. The standing permission for
   trivial staleness during report-then-wait commands exists since
   2026-09-06.
4. **I did not run the acceptance check of my own change when I made
   it.** The task was "AGENTS.md to 220 lines or fewer per `buildflow
   doctor`"; I trimmed to 212 and stopped at `wc -l`. The doctor line went
   unread for fifteen hours (green, as it turned out: a.12). The check
   belongs in the same step as the trim.
5. **The handoff's history-rewriting step went stale under me** (the
   `4832b1c` split, moot since 21:13:52) — found yesterday, kept here
   because the lesson is the same as the daemon's: a queued step is only
   as good as the state it was written against.
6. **`PIPESTATUS` twice more.** The bash tool's shell has none; it told
   me so yesterday and again today, and I still wrote `${PIPESTATUS[0]}`.
7. **The FEATURES count line had been wrong for days and nothing caught
   it**, including the session that wrote "46 rows — 38 / 4". A count
   that is typed by hand is a count that is eventually wrong.
8. **Three verified defects are in reports, not in trackers.** The
   BuildFlow probe, the pma discard, today's pma cooldown: each cost real
   investigation; none is filed; no draft file exists. If this session
   ends, the composed text is gone.
9. **I cannot explain the "before" half of the daemon finding.** Same
   unit file (system generation 1039, 2026-12-02 13:42), same empty
   `EnvironmentFile` (0 bytes, dated 2026-12-02 14:41:46), same symlink
   (2026-12-02 07:58), yet the old process built this repo at 16:37
   yesterday in 89 s. I did not run the experiment that would explain it
   (`systemd-run` with the same sandbox properties, `GOCACHE` unset).
   Until then the report proves the "since", not the "why not before".
10. **I still do not know who pushed `master` at 21:13:52 yesterday or
    who else works in this checkout.** Not re-checked today.

## e) WHAT WE SHOULD IMPROVE

1. **The daemon needs a writable Go cache, in the unit, by name.**
   `Environment=GOCACHE=/var/lib/pma/go-build` would sit inside the
   existing `ReadWritePaths=/var/lib/pma` (a suggestion; the host config
   is the owner's). A user's cache behind a symlink into the store is not
   a service's cache.
2. **An environment fault must not look like a broken tree.** `EROFS` on
   the cache, a missing toolchain or a killed process are infrastructure
   classes; cooling down 60 repos one by one, for hours, hides a
   five-minute host fix behind "tree does not build". One health line on
   the daemon's own status endpoint ("build gate failing in N repos with
   the same infrastructure error") would have named it at 22:22.
3. **A held batch must be retried on a timer.** "Held, not discarded"
   that is never revisited is discarded with extra steps: this repo sat
   14.5 hours after two attempts.
4. **Write the report first, verify it after** (d.2), and put the
   acceptance check in the same step as the change (d.4).
5. **Derive the FEATURES row count mechanically** (d.7): count the status
   cells, compare with the line, fail the docs-command smoke when they
   differ. The check is ten lines.
6. **File or draft the finding in the session that verified it** (d.8).
   The `github-voice` skill wants drafts in `docs/drafts/`; a report
   section is not a draft.
7. **Fix on sight when the owner said so** (d.3): two-line staleness
   gets two minutes, not a TODO row.
8. **Handoffs should stamp their own expiry.** Next-step lists that
   depend on remote state ("ahead 2", "unpushed") should say "re-check
   `git status -sb` first"; steps that need an answer should be labelled
   so, so the continuation does not spend an hour working around it.
9. **Tool facts belong where the next session reads them:** this shell
   has no `PIPESTATUS` (redirect to a file and echo `$?`); the `edit`
   tool refuses a file changed since the last read, `multiedit` applies
   the other edits and reports the refusal per file (seen today with
   FEATURES.md after dprint touched it).

## f) Next (31 things, most valuable first)

1. Host: give the daemon a writable `GOCACHE` and restart it; every Go
   repo in the fleet is held until then (owner).
   <!-- fresh:skip: routed to TODO_LIST row 38 -->
2. Find why the daemon exited with status 2 at 22:21:38 (journal around
   that second, or the pma repo). <!-- fresh:skip: routed to TODO_LIST row 38 -->
3. File the pma issue from today: a read-only Go cache is reported as
   "tree does not build" and cools down every repo; a held batch is never
   retried. <!-- fresh:skip: routed to TODO_LIST row 38 -->
4. Diagnose the `vulnix` step (`buildflow -s vulnix --verbose`): a binary
   that is neither on PATH nor in the devShell, behind a fallback that
   prints `[]` and exits 2. Decide where vulnix belongs (devShell or host
   profile, row 21's system-profile question); until then the dev gate
   cannot pass on this host. <!-- fresh:skip: routed to TODO_LIST row 39 -->
5. Say "commit": ten files and three reports as coherent commits.
   <!-- fresh:skip: routed to TODO_LIST row 39 -->
6. Clear `vulture`'s note on `scripts/audit-series.py:184` (unused
   variable `offset`) or accept it in the BuildFlow policy.
   <!-- fresh:skip: routed to TODO_LIST row 39 -->
7. Rewrite the AGENTS.md daemon gotcha (commits, never pushes, 120 s
   discard, starvation, read-only Go cache since 22:21, heuristic
   messages) plus `git fetch` before history surgery.
   <!-- fresh:skip: routed to TODO_LIST row 38 -->
8. AGENTS.md: `test -w`, never `touch`, to probe a store path; this
   shell has no `PIPESTATUS`. <!-- fresh:skip: routed to TODO_LIST row 38 -->
9. File the BuildFlow `--format` probe issue (22:15 report, a.14).
   <!-- fresh:skip: routed to TODO_LIST row 21 -->
10. File the pma silent-discard issue (22:15 report, a.15).
    <!-- fresh:skip: routed to TODO_LIST row 38 -->
11. Draft files for all three under `docs/drafts/` before filing.
    <!-- fresh:skip: routed to TODO_LIST row 21 -->
12. Explain the "before" half: the same sandbox built Go repos until
    22:21 (a `systemd-run` experiment, read-only).
    <!-- fresh:skip: routed to TODO_LIST row 38 -->
13. pma worker count: `PMA_COMMITTER_WORKERS=2` against a code default of
    eight (owner, host config). <!-- fresh:skip: routed to TODO_LIST row 38 -->
14. Concurrent-session policy for the main checkout; who pushed at
    21:13:52. <!-- fresh:skip: routed to TODO_LIST row 38 -->
15. Row 21: table sizes of the state DB, read-only.
    <!-- fresh:skip: routed to TODO_LIST row 21 -->
16. Row 21: one lychee run through `nix shell nixpkgs#lychee`.
    <!-- fresh:skip: routed to TODO_LIST row 21 -->
17. Row 21: one `--profile-io` run. <!-- fresh:skip: routed to TODO_LIST row 21 -->
18. Row 21: the two BuildFlow reproduction gotchas in AGENTS.md
    (`BUILDFLOW_NO_RESULT_CACHE=1`; a fail-open probe shows only with
    `-v`). <!-- fresh:skip: routed to TODO_LIST row 21 -->
19. A mechanical FEATURES row-count check in `scripts/docs-command-smoke.sh`.
    <!-- fresh:skip: routed to TODO_LIST row 39 -->
20. Row 29.1: screenshot of the audit dashboard; re-run
    `audit-series.py`. <!-- fresh:skip: routed to TODO_LIST row 29.1 -->
21. Boot the locally built image on this tree with `scripts/image-smoke.sh`.
    <!-- fresh:skip: routed to TODO_LIST row 39 -->
22. Rebuild `result` before a dev gate run: `vulnix: scan target may be
    stale … ./result predates flake.nix`. <!-- fresh:skip: routed to TODO_LIST row 39 -->
23. `buildflow --build-mode full` on an idle host (last green 2026-11-22).
    <!-- fresh:skip: routed to TODO_LIST row 39 -->
24. Re-check go-appkit for `preset/v0.1.2`; when it tags, the by-hand
    bump. <!-- fresh:skip: routed to TODO_LIST row 22 -->
25. Re-read the nine filed issues for replies.
    <!-- fresh:skip: routed to TODO_LIST row 30 -->
26. Tick the MANUALLY REVIEWED banners on the filed issues (owner).
    <!-- fresh:skip: routed to TODO_LIST row 30 -->
27. Throwaway `v*` tag to prove the `image-push.yml` trigger (owner).
    <!-- fresh:skip: routed to TODO_LIST row 30 -->
28. `ghcr.io/larsartmann/app`: rename, keep or delete (owner).
    <!-- fresh:skip: routed to TODO_LIST row 30 -->
29. Row 30 remainder and go-error-family #15.
    <!-- fresh:skip: routed to TODO_LIST row 30 -->
30. Row 34: owner review of the containers/image draft, then file.
    <!-- fresh:skip: routed to TODO_LIST row 34 -->
31. Row 3: `nix flake check` build on a macOS host (needs the host).
    <!-- fresh:skip: routed to TODO_LIST row 3 -->

## g) Questions I cannot answer myself

1. **The daemon is down for every Go repo in the fleet since 22:21:38
   yesterday** (read-only Go cache under its sandbox; a.9 to a.11). Is
   that already known or being handled by another session, and do you
   want the fix drafted (a one-line unit `Environment=GOCACHE=…` in
   whichever repo owns that unit; I did not look for it), or is the host
   config yours alone?
2. **The commit word.** Ten edited files and three status reports are
   uncommitted since 20:51 yesterday and the daemon cannot take them. Say
   "commit" and I make four coherent commits (docs sync, harvest, the two
   older reports, this one).
3. **File the three verified issues now, or hold them for your read?**
   BuildFlow `--format` probe; pma silent batch discard; pma
   read-only-cache-as-tree-failure. Each would carry the unchecked review
   banner, like #108 to #136.

**Standing state:** waiting for instructions.
