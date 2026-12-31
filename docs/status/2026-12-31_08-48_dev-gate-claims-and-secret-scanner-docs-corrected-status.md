# Status: dev-gate claims and the secret-scanner policy corrected, issues #13 and #14 closed, plus the self-review you asked for

> **Scope.** One session started from `gh issue list` showing two open issues:
> #14 (CONTRIBUTING claims `--build-mode dev` wraps golangci-lint when it
> never runs) and #13 (SECURITY.md calls the CI secret scanner "planned, not
> present" while `ci.yml` runs gitleaks). I read both issues, verified what
> BuildFlow `4ce7f37` actually does, corrected the living docs, recorded a
> CHANGELOG entry, and closed both issues. Report time: 2026-12-31 08:48 CET;
> HEAD pinned at `30aa49d`; the session's doc edits landed in daemon commit
> `8400e95` (mixed with another session's `go.mod`/`go.sum`). The checkout
> was concurrently edited by other sessions during the work: `flake.nix`
> `ci-lint-pin`, `ci.yml` lint pin v2.16.0, `.buildflow.yml`
> `skip_steps: [go-tool-run]`, and Go lint fixes.
>
> VERIFIED in this session (commands run or files read; scratch logs under
> `~/.cache/lint-claim-*.log`, scratch clone at
> `~/.cache/lint-claim-check.prIqYU`):
>
> - `buildflow --build-mode dev --dry-run --verbose` (binary `4ce7f37`):
>   plan included `workspace-build-verify`, `test-race`, `test-coverage`,
>   `docs-gates`, `nix-build`, `nix-flake-check`, `templ-generate`,
>   `golangci-lint:detect`, and the formatters; no `-tags events` step.
>   `gitleaks` was listed as an on-demand tool.
> - BuildFlow source at `4ce7f37`: `domain/config/build_mode.go` gives dev
>   mode only fuzz-test and on-demand skips (`golangci-lint` is in the
>   pre-commit lane skip, not dev); `tools/providers/output_parser.go`
>   `ParseColonFormat` creates every finding with `SeverityWarning`;
>   `--fail-on` defaults to `error`.
> - Scratch clone: injected `internal/app/lintprobe.go` returning
>   `fmt.Errorf("probe failure")`.
>   - `golangci-lint run ./...` caught it as `err113` (3 issues total).
>   - `buildflow --build-mode dev -s golangci-lint` ran the linter, reported
>     3 warning findings, and exited 0 ("BuildFlow passed with warnings").
>   - Full dev with `go-tool-run` enabled failed there first:
>     `go-tool-run` fails because `go tool golang.org/x/tools/cmd/goimports
>     --help` exits 2; the run reported "22 skipped (blocked by failures
>     above)". `go tool templ --help` also exits 2.
>   - Full dev with `skip_steps: go-tool-run` added in the scratch copy ran
>     `golangci-lint:detect` (1.6 s) and reported the same findings as
>     warnings; the failed step was `nix-build` for
>     `checks.x86_64-linux.ci-lint-pin` (scratch `ci.yml` had v2.15.0, the
>     devShell binary 2.16.0), not lint.
> - Templ drift probe in scratch: appended `// drift-probe` to
>   `views/home_templ.go`; `buildflow --build-mode dev -s templ-generate`
>   exited 0 and rewrote the file (`git diff --stat views/` empty afterward),
>   so dev repairs drift instead of failing on it.
> - `go build -tags events ./... && go vet -tags events ./... && go test -tags
>   events ./... -race -count=1` on the main checkout: exit 0, 7 packages ok.
> - `golangci-lint run ./...` on the main checkout: exit 0, `0 issues`.
> - `buildflow -s gitleaks`: exit 0, 409 commits scanned, "no leaks found".
> - `grep -n "planned, not present" SECURITY.md`: no match. `TODO_LIST.md` has
>   neither row 12 nor any secret-scanner/gitleaks row.
> - `ci.yml` `secrets` job: `fetch-depth: 0`, pinned gitleaks v8.30.1
>   (`go install .../v8@v8.30.1`), `gitleaks git . -v --redact`; triggers are
>   `push: branches: [master]` and `pull_request`.
> - `dprint check CONTRIBUTING.md README.md SECURITY.md AGENTS.md`: exit 0
>   after `dprint fmt AGENTS.md`; `bash scripts/docs-command-smoke.sh
>   --self-test`: clean (FEATURES row count 54 = 42+8+0+4+0);
>   `docs-gates run .` at that time: 9 gates PASS, only cadence FAIL (21
>   unarchived reports, threshold 15; oldest 39 days); `docs-gates annotate
>   .`: CLEAN, 0 findings; `git diff --check`: clean.
> - Session edits are in `8400e95` and still present at `30aa49d`
>   (`grep` on CONTRIBUTING.md, SECURITY.md, README.md, AGENTS.md). Issues
>   #13 and #14 were closed; immediately after, `gh issue list --state open`
>   returned nothing.
> - Report-time re-check: `docs-gates freshness .` now reports 1 unharvested
>   open section-f item in the 2026-12-25 report (SystemNix item 31, "Push
>   the local commits (63 ahead)"). `docs/status/README.md` and
>   `scripts/docs-index-check.sh` do not exist in this repo.
>
> NOT VERIFIED in this session, and why:
>
> - A full `buildflow --build-mode dev` on the main tree after the final
>   edits: the checkout was changing under other sessions and docs-gates
>   cadence was already red, so only targeted gates were run.
> - Any CI run for `8400e95` or `30aa49d`: no push/CI observation was made.
> - The unmodified fresh-clone dev run after `.buildflow.yml` gained
>   `skip_steps: [go-tool-run]`; the isolation run used a scratch copy with
>   that skip added.
> - Exact flag parity between `buildflow -s gitleaks` and CI's `gitleaks git
>   . -v --redact` (the local step's output did not show its flags).
> - `go test -tags events` / `golangci-lint` at report-time HEAD `30aa49d`
>   (both were run earlier, before HEAD moved); the `securitymd` upstream
>   template; and the concurrent session's `ci-lint-pin` check in CI.
> - `docs-gates` result after adding this report: its section-f items are
>   unharvested by design until the owner says harvest (see section c).

## a) FULLY DONE

| # | Item                                                                                                                                                                                                                                                                                                                                                                                                     | Evidence                                                                                                                        |
| - | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| 1 | Corrected the issue #14 claim in `CONTRIBUTING.md`: dev runs the pipeline dry, covers workspace build, race/coverage tests, docs gates, formatters, Nix build/flake checks and golangci-lint; lint findings are warning-severity and do not fail the default error gate; CI's `lint` job (golangci-lint), the `-tags events` build/vet/test and the templ regen drift check are the gating/CI-only legs. | `CONTRIBUTING.md:18-28`, commit `8400e95`; checked still present at `30aa49d`.                                                  |
| 2 | Aligned the same claim in `README.md` (quick-start comment and merge-bar sentence), `AGENTS.md` (Build & verify block, plus the `-tags events` fallback line and templ/golangci comments), and `SECURITY.md` (security practices bullet).                                                                                                                                                                | `README.md:147,156`; `AGENTS.md:74,84-86`; `SECURITY.md:35-43`; `8400e95`.                                                      |
| 3 | Corrected issue #13 in `SECURITY.md`: the secret-scanner bullet now names the existing `ci.yml` `secrets` job, pinned gitleaks v8.30.1, `gitleaks git . -v --redact`, and the on-demand local `buildflow -s gitleaks`; removed the stale `TODO_LIST.md` row 12 reference (the row was already absent). Updated "Last updated" to 2026-12-31.                                                             | `SECURITY.md:48-53,60`; `TODO_LIST.md` grep; `grep -n "planned, not present" SECURITY.md` no match.                             |
| 4 | Recorded both fixes in `CHANGELOG.md` under `[Unreleased] -> Fixed` with the corrected diagnosis and the scratch-clone verification.                                                                                                                                                                                                                                                                     | `CHANGELOG.md` Fixed entry 2026-12-31; `8400e95`.                                                                               |
| 5 | Closed issues #14 and #13; confirmed no open issue remained in `go-service-template` immediately afterward.                                                                                                                                                                                                                                                                                              | `gh issue close 14`, `gh issue close 13`, `gh issue list --state open` empty.                                                   |
| 6 | Re-verified the actual BuildFlow behavior instead of trusting the issue premise: dev mode does run `golangci-lint`, but its findings are warnings and exit 0 under the default gate; the earlier fresh-clone blocker was `go-tool-run` failing on `--help` exit 2.                                                                                                                                       | Scratch run logs `~/.cache/lint-claim-dev*.log`, `single-lint.log`; BuildFlow `4ce7f37` `build_mode.go` and `output_parser.go`. |
| 7 | Verified the documented CI-only legs work locally: `-tags events` build/vet/test pass, `golangci-lint run ./...` is 0 issues, and `buildflow -s gitleaks` scans the full history clean.                                                                                                                                                                                                                  | `/tmp/events-verify.log`, `/tmp/lint-verify.log`, `/tmp/bf-gitleaks.log`.                                                       |
| 8 | Kept `AGENTS.md` formatted and under the line budget: `dprint fmt AGENTS.md` fixed the version-stamp table drift from a concurrent edit; file was 217 lines at edit time.                                                                                                                                                                                                                                | `dprint check` exit 0; `wc -l AGENTS.md` = 217.                                                                                 |
| 9 | Ran the docs gates over the tree and recorded the one remaining red gate (`cadence`) and its cause.                                                                                                                                                                                                                                                                                                      | `docs-gates run .` output; `docs-gates annotate .` CLEAN.                                                                       |

## b) PARTIALLY DONE

| # | Item                                         | What works now                                                                                                        | What remains / blocker                                                                                                                                                                                                                               | Effort |
| - | -------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| 1 | `SECURITY.md` scan-coverage wording          | Names the real `secrets` job, gitleaks pin and command                                                                | It says "Every push and pull request"; `ci.yml` runs on `push` to `master` only plus `pull_request`. Should say "every push to master and every pull request". I noticed this while writing this report and left it unfixed per "report, then wait". | S      |
| 2 | BuildFlow-semantics docs                     | Accurate for BuildFlow `4ce7f37` (warn-only finding severity, `go-tool-run` workaround, templ drift repaired locally) | Not guarded by a test or a version note; a future BuildFlow bump can make the wording stale silently.                                                                                                                                                | S      |
| 3 | `.buildflow.yml` `skip_steps: [go-tool-run]` | Another session added it with a detailed comment; it unblocks fresh-clone dev runs                                    | Not in `AGENTS.md` gotchas, and the upstream BuildFlow canary bug is not confirmed filed.                                                                                                                                                            | S      |
| 4 | Issue #14 closure                            | Issue closed, repo docs and CHANGELOG carry the corrected diagnosis                                                   | The issue body still asserts "golangci-lint is a not-applicable step — it never runs", which the scratch probe disproved.                                                                                                                            | S      |
| 5 | Scratch verification environment             | Proved the lint-severity behavior and templ drift behavior                                                            | Scratch used `git archive HEAD` after another session's `ci-lint-pin` check landed, so the full dev run failed on that check; isolation needed a scratch-only skip_steps edit. A full clean-clone run after the skip landed was not repeated.        | S      |
| 6 | Local gitleaks claim                         | `buildflow -s gitleaks` scanned 409 commits with no leaks                                                             | Flag parity with CI's `-v --redact` was not checked; "the same scan" may be slightly loose.                                                                                                                                                          | S      |
| 7 | Verification at report HEAD                  | Events tests, golangci-lint, and scratch probes were run                                                              | `go test -tags events` and `golangci-lint run ./...` ran before report-time HEAD `30aa49d`; not re-run after the concurrent `go.mod`/`go.sum` commit.                                                                                                | S      |
| 8 | `ci-lint-pin` documentation                  | The flake check exists (another session added it) and blocks stale CI lint pins                                       | Not mentioned in CONTRIBUTING/AGENTS/FEATURES.                                                                                                                                                                                                       | S      |
| 9 | Main-tree full dev gate                      | Targeted gates (dprint, docs-command-smoke, docs-gates, lint, events tests) are clean                                 | Full `buildflow --build-mode dev` after edits was not run; docs-gates cadence was already red and other sessions were writing the tree.                                                                                                              | S      |

## c) NOT STARTED

| #  | Item                                                                                                | Why not started                                                                                                                                            | Priority |
| -- | --------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- |
| 1  | Harvest section f into `TODO_LIST.md` / `ROADMAP.md`                                                | You said report, then wait; rationale follows the 2026-12-25 report's same deferral.                                                                       | High     |
| 2  | Archive ritual for `docs/status/`                                                                   | 21 unarchived reports at report time (threshold 15), oldest 39 days; adding this report makes 22; needs banners, manifest rows and live-table maintenance. | High     |
| 3  | Fix the `docs-freshness` drift on the 2026-12-25 report                                             | Default freshness gate flags SystemNix item 31 ("Push the local commits (63 ahead)") as one unharvested open section-f item.                               | Medium   |
| 4  | Post a correction comment on closed issue #14                                                       | Closed silently in line with the repo's recent closure pattern; the wrong root-cause sentence remains publicly visible.                                    | Medium   |
| 5  | Audit the `securitymd` upstream/template                                                            | `SECURITY.md` says it is maintained with `securitymd`; the stale "planned, not present" line likely originated in that template.                           | Medium   |
| 6  | Status-report index step                                                                            | `docs/status/README.md` and `scripts/docs-index-check.sh` do not exist in this repo, so the skill's indexing step is impossible without creating them.     | Low      |
| 7  | Regression guard for dev-gate claims                                                                | No test/doc check forbids a future doc edit from reintroducing the false "dev wraps gating lint" wording.                                                  | Medium   |
| 8  | BuildFlow upstream issues (canary `--help` exit 2; warning-severity findings vs default error gate) | Not filed/verified in this session; only observed from the binary and source at `4ce7f37`.                                                                 | Medium   |
| 9  | CI verification of the concurrent fixes                                                             | No CI run observed after `8400e95`/`30aa49d`.                                                                                                              | High     |
| 10 | Re-run lint/events tests at current HEAD                                                            | HEAD moved after the earlier green runs.                                                                                                                   | Low      |

## d) TOTALLY FUCKED UP!

| # | Problem                                                                                                                                                                                                                                                                  | Severity                              | Root cause                                                                                              | Mitigation                                                                                                    |
| - | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------- | ------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| 1 | The dev gate is still a lint-gate illusion for consumers: on BuildFlow `4ce7f37`, golangci-lint colon findings are always `SeverityWarning`, and the default `--fail-on=error` gate exits 0. A green `buildflow --build-mode dev` can carry err113 and friends silently. | High (quality gate credibility)       | BuildFlow provider maps colon-format findings to warning and the default threshold is error.            | Docs now warn explicitly; the real fix is a severity/flag decision (see question 1).                          |
| 2 | Closed issue #14 still carries a wrong root-cause statement: "golangci-lint is a not-applicable step — it never runs." The verified behavior is that it runs when not blocked, plus `go-tool-run` failure blocks 22 downstream steps on a fresh clone.                   | Medium (future readers/adopters)      | Diagnosis in the issue body was written before testing; I closed without a correcting comment.          | Add a comment or edit the closed issue (section f / question 2).                                              |
| 3 | `SECURITY.md` overclaims CI trigger coverage: my new line says "Every push and pull request", but `ci.yml` triggers on pushes to `master` only and on pull requests.                                                                                                     | Medium (policy accuracy)              | I read the `secrets` job but not the `on:` block before writing the sentence.                           | Change to "Every push to master and every pull request" (section f item 1).                                   |
| 4 | `docs-gates cadence` is red: 21 unarchived status reports (threshold 15), oldest 39 days; this report adds a 22nd.                                                                                                                                                       | Medium (documentation maintenance)    | Archive ritual has not run while reports accumulated.                                                   | Run the archive ritual; do not keep adding without archiving.                                                 |
| 5 | `docs-freshness` (newest-report gate) is red at report time: 2026-12-25 report item 31 is unharvested. This new report's section f will add more unharvested items.                                                                                                      | Medium (docs gate)                    | Section-f harvest was deferred and never fully caught up.                                               | Harvest §f after owner instruction; avoid blanket `<!-- fresh:skip -->` without scope justification.          |
| 6 | Fresh-clone dev gate was blocked by `go-tool-run` because `go tool goimports --help` (and `go tool templ --help`) exits 2; another session added `skip_steps: [go-tool-run]` to `.buildflow.yml`.                                                                        | Medium (local gate usability)         | BuildFlow `4ce7f37` treats the Go flag package's help exit 2 as a failed canary.                        | Workaround landed in `.buildflow.yml`; upstream fix still owed; verify after landing.                         |
| 7 | Concurrent multi-session checkout mixed our five doc files with another session's `go.mod`/`go.sum` in daemon commit `8400e95`.                                                                                                                                          | Low (attribution noise, no data loss) | The auto-commit daemon swept the shared checkout; I worked in the main checkout rather than a worktree. | Use per-task worktrees for future edits; never `git add -A`.                                                  |
| 8 | Scratch-clone contamination: the clone picked up another session's in-flight `ci-lint-pin` check and failed on `ci.yml` v2.15.0 vs devShell 2.16.0 before lint behavior was isolated.                                                                                    | Low (experiment noise)                | Cloned from a moving `HEAD` instead of a pinned pre-change commit.                                      | Use a pinned archive (`git archive <commit>`) for probes; I eventually isolated with scratch-only skip_steps. |

## e) WHAT WE SHOULD IMPROVE! (the self-review you asked for)

**What did you forget?**

- Checking the `ci.yml` `on:` trigger block before writing "Every push and pull request" in `SECURITY.md`; the push trigger is `master` only.
- Posting the corrected diagnosis on issue #14 before closing it; the issue body is now the only place still claiming dev never runs golangci-lint.
- Mentioning the new `checks.<system>.ci-lint-pin` flake check in the docs; I only discovered it when the scratch run failed on it.
- Re-running `golangci-lint run ./...` and `go test -tags events ./...` at report-time `HEAD` after the daemon merged another session's `go.mod`/`go.sum`.
- Verifying the local `buildflow -s gitleaks` flag parity with CI's `gitleaks git . -v --redact`; I only observed its summary line.
- Noting that the status-report skill expects `docs/status/README.md` and `scripts/docs-index-check.sh`, neither of which exists here.
- Considering that a new status report would turn the `docs-freshness` gate red until section f is harvested.

**What could you have done better?**

- Challenged the issue's "never runs" premise at the start. I accepted it while reading and only disproved it after building the scratch harness; the doc wording is better for that correction, but the issue body stayed wrong.
- Used a clean pinned commit for the scratch probe instead of `git archive HEAD` while another session was committing (`ci-lint-pin` landed mid-session and polluted the probe's first full run).
- Worked in a per-task worktree (AGENTS "Worktree workflow") to keep commits clean and avoid the daemon mixing our docs with another session's `go.mod`/`go.sum`.
- Coordinated with the concurrent session's `go-tool-run` workaround instead of re-discovering it from a failing scratch run.
- Run the full main-tree dev gate once, or at least re-run the targeted checks at final HEAD, rather than stopping at the daemon commit.

**What could you still improve?**

- Fix the one-sentence trigger overclaim in `SECURITY.md` and add the `ci-lint-pin` note.
- Decide whether dev should hard-gate lint and whether to correct issue #14 publicly.
- Harvest section f so freshness goes green, and schedule the archive ritual so cadence goes green.
- Add a lightweight doc regression guard so the false claim cannot return.
- Audit the upstream `securitymd` template so adopters do not re-inherit the stale secret-scanner sentence.

**Design/process improvements noticed:**

- A green BuildFlow gate that carries warning findings is a split truth: the summary says "passed with warnings", docs call it "the gate", and CI fails. Make the severity policy explicit at one owner (BuildFlow flag or project `.buildflow.yml`) and document it in the gate's definition.
- The `.buildflow.yml` `skip_steps: [go-tool-run]` workaround belongs in `AGENTS.md` gotchas beside the other tool facts; otherwise a future session removes it as dead config.
- `docs-status` skill index contract and this repo's `docs/status/` layout disagree (no README, no index script). Either add the index or record the repo's exception.
- The auto-commit daemon makes session attribution fuzzy in a shared checkout; per-task worktrees remain the right discipline even for doc-only changes.

## f) Up to 50 things to get done next

Not harvested yet; section c item 1 waits for your instruction. Tags say where each belongs; impact/effort/category follow.

1. [TEMPLATE, TODO] Tighten `SECURITY.md`: say "every push to master and every pull request" (or "push and pull request" with the trigger named). (High/S/Documentation)
2. [TEMPLATE, TODO] Add a correction comment to closed issue #14 recording the measured behavior: golangci-lint runs in dev, findings are warning-severity and exit 0; `go-tool-run` `--help` exit 2 blocked it on fresh clones. (Medium/S/Documentation)
3. [TEMPLATE, TODO] Harvest this report's section f into `TODO_LIST.md`/`ROADMAP.md` after your pick. (High/S/Documentation)
4. [TEMPLATE, TODO 41] Run the archive ritual for `docs/status/`: 21 unarchived reports at report time, oldest 39 days; banners, manifest rows, live table. (High/M/Documentation)
5. [TEMPLATE, TODO] Resolve `docs-freshness` drift on the 2026-12-25 report item 31 (SystemNix "Push the local commits"): harvest, skip-mark with justification, or tick. (Medium/S/Documentation)
6. [TEMPLATE, TODO] Document the `checks.<system>.ci-lint-pin` flake check (CI lint pin equals the devShell binary) in CONTRIBUTING/AGENTS/FEATURES. (Medium/S/Documentation)
7. [TEMPLATE, TODO] Record the `.buildflow.yml` `skip_steps: [go-tool-run]` reason in `AGENTS.md` gotchas and confirm the upstream BuildFlow issue exists with the `go tool goimports --help` exit-2 repro. (Medium/S/Documentation)
8. [TEMPLATE, TODO] Re-run `buildflow --build-mode dev` on current `HEAD` and record the complete step/finding summary. (Medium/S/Verification)
9. [TEMPLATE, TODO] Watch CI on the post-session commits: `lint` (v2.16.0), `ci-lint-pin` in `nix-checks`, `secrets`, events and templ steps, image build/boot. (High/S/Verification)
10. [TEMPLATE, TODO] Re-run `go build/vet/test -tags events ./...` and `golangci-lint run ./...` at report-time HEAD; earlier runs predate the daemon's `go.mod`/`go.sum` commit. (Low/S/Verification)
11. [TEMPLATE, TODO] Verify `buildflow -s gitleaks` uses the same history scope/flags as CI's `gitleaks git . -v --redact`, or reword SECURITY to avoid "same scan". (Low/S/Quality)
12. [TEMPLATE, TODO] Run `gitleaks git . -v --redact` locally once and record output; optionally mention `scripts/docs-command-smoke.sh`'s `gitleaks git .` leg in SECURITY. (Low/S/Quality)
13. [TEMPLATE, UPSTREAM] Audit the `securitymd` template/upstream for "A CI secret scanner is planned, not present" so adopters do not inherit the stale policy. (High/M/Upstream)
14. [TEMPLATE, TODO] Add a doc regression guard (or pinned version note) that would catch living docs claiming dev gates golangci-lint under the current BuildFlow severity behavior. (Medium/M/Quality)
15. [TEMPLATE, OWNER] Decide whether the dev gate should hard-gate golangci-lint (`--fail-on=warning`/`--strict` or an error-severity mapping), closing the local gate illusion at the cost of local failures. (High/M/Feature)
16. [UPSTREAM] BuildFlow: colon-format findings are always `SeverityWarning` and the default error gate passes them; propose severity mapping or an explicit opt-in flag. (Medium/S/Bug)
17. [UPSTREAM] BuildFlow: `go-tool-run` canary treats Go flag package `--help` exit 2 as failure; probe `-h`/subcommand or accept exit 2. (Medium/S/Bug)
18. [TEMPLATE, TODO] Check every adopter `go.mod` `tool` directive against the `--help` exit-2 canary; confirm no other tool breaks the fresh-clone gate. (Low/S/Quality)
19. [TEMPLATE, OWNER] If desired, add the correction to issue #14's body/comment so the public record matches the repo docs; otherwise record the divergence as historical. (Low/S/Documentation)
20. [TEMPLATE, TODO] Create or record a decision on `docs/status/README.md` + `scripts/docs-index-check.sh` (the status-report skill expects them; this repo has neither). (Medium/M/Documentation)
21. [TEMPLATE, TODO] Check whether `securitymd` regeneration would overwrite the edited SECURITY.md bullets; pin the wording in its source/generator or add a test. (Medium/M/Quality)
22. [TEMPLATE, TODO] Add "CI-only leg", "warn-only lint" and "gitleaks scan" to `docs/DOMAIN_LANGUAGE.md` if they remain project vocabulary; verify docs-gates vocabulary. (Low/S/Documentation)
23. [TEMPLATE, TODO] Grep living docs for any remaining `treefmt` claims tied to the dev gate after the CONTRIBUTING rewrite. (Low/S/Documentation)
24. [TEMPLATE, TODO] Keep `AGENTS.md` under 220 lines after concurrent edits; re-run `go-structure-linter` once its stale-pin issue is resolved. (Low/S/Quality)
25. [TEMPLATE, TODO] Clean up `~/.cache/lint-claim-check.prIqYU` and the lint/templ probe logs after you have reviewed this evidence. (Low/S/Cleanup)
26. [TEMPLATE, TODO] Use a per-task worktree for the next edit batch so the daemon does not mix this session's docs with another session's `go.mod`/`go.sum`. (Medium/S/Process)
27. [TEMPLATE, TODO] Re-check `git status`/`HEAD` immediately before and after edits in this shared checkout; announce when concurrent sessions touch the same files. (Low/S/Process)
28. [TEMPLATE, OWNER] Decide whether issue closures should carry a one-line evidence comment instead of the repo's current silent close. (Low/S/Process)
29. [TEMPLATE, TODO] Extend the CHANGELOG entry with a link to issues #13/#14 and the verified commit so the daemon-commit mix is traceable. (Low/S/Documentation)
30. [TEMPLATE, TODO] Re-run `docs-gates run .` at current HEAD after other sessions' commits; confirm only expected gates are red and annotate stays clean. (Medium/S/Verification)
31. [TEMPLATE, TODO] Re-run `scripts/docs-command-smoke.sh --self-test` after any doc edit; run its full local mode when the host is quiet. (Low/S/Verification)
32. [TEMPLATE, TODO] If freshness flags this report's `f` items, harvest them first and use `<!-- fresh:skip -->` only for genuinely sibling-scoped items. (Medium/S/Documentation)
33. [TEMPLATE, TODO] Run `dprint check` on this report and the edited docs after the daemon commit; fix any F/spacing findings that `docs-gates annotate` reports. (Low/S/Quality)
34. [TEMPLATE, TODO] Check whether any living doc or index references `docs/status/` reports; if a status index is desired, wire it before the next report. (Low/S/Documentation)
35. [TEMPLATE, TODO] Add a CI/docs drift alarm tying `ci.yml` `on:` triggers to the SECURITY.md push/PR wording. (Low/S/Quality)

## g) Questions I can not figure out myself

1. Should the dev gate stop being an illusion — make golangci-lint findings fail locally (for example `--fail-on=warning`/`--strict`, or map colon findings to error severity), or keep dev warn-only with CI's `lint` job as the only gating lint? I verified the current behavior; the local-time-versus-gate-strength tradeoff is yours.
2. Issue #14 is closed with a body that still states "golangci-lint is a not-applicable step — it never runs"; my scratch probe showed it does run and the warning-severity gate plus `go-tool-run` failure explain the observed false green. Do you want a correction comment (or body edit) on the closed issue, or leave it as history?
3. Should I harvest this report's section f into `TODO_LIST.md`/`ROADMAP.md` now, or leave it as the snapshot and wait for your pick — knowing `docs-gates freshness` will flag the new section-f items until they are harvested?

_Written 2026-12-31 08:48 CET. Waiting for instructions._
