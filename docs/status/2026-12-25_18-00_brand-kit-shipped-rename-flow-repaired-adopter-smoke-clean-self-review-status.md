# Status: the brand kit shipped in PapDashboard and the template, the rename flow repaired and proven by a new adopter smoke, plus the self-review you asked for

> **Scope.** One session (2026-12-24 afternoon to 2026-12-25 18:00 CET) on
> one request: "SystemNix needs a proper logo for PapDashboard we should
> make sure we build the proper templates for that too". I read it as three
> parts: a generated brand set for PapDashboard, the same brand pipeline in
> the archetype (`go-service-template`), and the SystemNix-side docs. A
> fourth part appeared from the archetype's own rules: its CONTRIBUTING
> demands a dogfood probe (a clone renamed per the README) for every scaffold
> change, and that probe found the documented rename broken. HEAD at report
> time: `go-service-template` `9de9ba1`, `PapDashboard` `89a1a4e`,
> `SystemNix` `f221da3df` (63 commits ahead of its origin; that head
> carries other sessions' work too).
>
> VERIFIED in this session, each by a command run in it (logs under
> `~/.cache/tpl-logo/`):
>
> - `go-service-template`, `scripts/adopter-smoke.sh` at `9de9ba1`: a fresh
>   clone renamed end to end, `ADOPTER SMOKE: CLEAN`, exit 0
>   (`final2-smoke-full.log`); the same with `--keep-command`, CLEAN, exit 0
>   (`final2-smoke-keep.log`). Inside each run: the README section's three
>   proof `grep`s empty, `gofmt -l` empty, `go vet`, the race suite and the
>   `-tags events` suite pass under the new module path, `nix flake check`
>   passes, `scripts/probe.sh` clean on the flake-built binary with the
>   `<rev>-dirty` stamp, the brand read from the wire (title, lockup, head
>   links, manifest name, SVG type, five drain phase lines).
> - The clone's OCI image under rootless podman: `scripts/image-smoke.sh`
>   PASS on the clone's layout (`dogfood/image-smoke-wobble.log`: image
>   `localhost/wobble:latest`, entry point `/bin/wobble`, every endpoint
>   and brand file 200, the stamp, the drain phases).
> - The archetype's own image at `6787b84`: `scripts/image-smoke.sh` PASS
>   (`image-smoke.log`, 15 `ok` lines).
> - `go-service-template`: `nix flake check` exit 0 three times (04:51,
>   after the rename work, and on the final tree: `flake-check-final3.log`).
> - `go-service-template`: `buildflow --build-mode dev`, final run on the
>   final tree: `BuildFlow passed with warnings`, 70 of 80 steps, 0 failed
>   (`buildflow-final3.log`), exit 69 for pre-existing findings only:
>   art-dupl 6, bandit-check 1, branching-flow 4, docs-gates 3, erraudit 5,
>   go-structure-linter 1, golangci-lint-auto-configure 1, govulncheck 37,
>   md-go-validator 12, nix-checker 3, pytest-test 6. `shfmt`: 0 findings
>   after one alignment fix in `scripts/docs-command-smoke.sh`.
> - `go-service-template`, CI run 51761595754 on `9de9ba1`: success, six
>   jobs (`build-vet-test`, `secrets`, `nix-checks`, `nix-image`,
>   `nix-eval-all-systems`, `lint`). Green before that on `6787b84` and
>   `f7a1ed6`.
> - `go-service-template`: `scripts/docs-command-smoke.sh` local run: one
>   failure, the pre-existing `docs-gates run .`; the new
>   `scripts/adopter-smoke.sh` row is classified and documented.
>   `--self-test`: clean, FEATURES row count 54 = 42 + 8 + 0 + 4 + 0.
> - `go-service-template`: `shfmt -l`, `shellcheck -S style` and `dprint
>   check` clean on every file this session touched; `AGENTS.md` still 220
>   lines after its line-neutral edit.
> - The smoke's archetype guard: run inside the renamed clone it refuses
>   with exit 1 and creates no work directory (`guard-probe.log`).
> - `PapDashboard`: `go build ./...`, `go vet` and `go test -race -tags
>   fts5 -count=1` over `internal/brand`, `internal/middleware`,
>   `internal/templates`, `cmd/server`: ok (2026-12-25). Earlier in
>   the session: the full suite with the same flags green except the
>   pre-existing `TestIdempotencyClaimContractSuite`, reproduced at
>   `858b916`; `scripts/smoke.sh` exit 0; `golangci-lint` without a finding
>   in my files.
> - `SystemNix`: `scripts/check-doc-links.sh --selftest` OK and the full
>   scan OK; `dprint check` clean on `docs/services/papdashboard.md`; the
>   registry doc's formatter drift is the pre-existing generated matrix.
>
> NOT VERIFIED, and why:
>
> - PapDashboard's `buildflow --build-mode dev` is red for two reasons that
>   predate this session: `test-race` runs `go test` without `-tags fts5`
>   (`TestFragments_AuditRuns_EventsPassSearchThrough`,
>   `TestContractEchoAbsorptionTwoNodes`) and `.#checks.x86_64-linux.test`
>   hits the execution deadline and the idempotency suite anyway. Not fixed
>   (not mine to fix unasked). `nix flake check` there is red on that check.
> - PapDashboard is not deployed: no image push, no live check that the
>   site serves the new tab icon and manifest.
> - SystemNix was not evaluated or built after my edits (docs only, three
>   files). Its CI has not seen them: the commits are local, and the
>   "Negative lint tests" workflow fails on the runner for an unrelated
>   reason (294 of 383 cases: `Failed to fetch git repository
>   'ssh://git@github.com/LarsArtmann/ai-meter'`).
> - `scripts/adopter-smoke.sh` is not run by any CI. Its committed version
>   passed only from `9de9ba1`; the version committed at `a0b30da` failed
>   its own placeholder check for 11 minutes (section d).
> - Visual quality of the generated marks: spot checks of rendered PNGs for
>   the names `app`, `PapDashboard` and `Wobble` only; no review at 16 px,
>   no review by a designer.
> - The dark lockup (`logo-light.svg`): not re-checked in this stretch for
>   a `prefers-color-scheme` switch in the shell.
> - No systemd smoke on a renamed clone (the adopter smoke covers the
>   binary and the image).
> - `buildflow --build-mode full`: not run; dev mode only.
> - Nothing pushed and nothing committed by me (harness rule); the
>   auto-commit daemon swept every tree.

## a) FULLY DONE

| #  | Where               | What                                                                                                                                                                                                                                                               |
| -- | ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 1  | PapDashboard        | `scripts/logo.py` writes the brand set (`papdashboard.svg` mark, `favicon.svg`, `logo.svg`, `logo-light.svg`, PNG icons, manifest); files under `internal/templates/static/`                                                                                       |
| 2  | PapDashboard        | `internal/brand/brand.go` serves 9 public routes; `cmd/server/main.go` and `internal/middleware/auth.go` (public paths) wired; `scripts/smoke_steps.py` pins the routes                                                                                            |
| 3  | PapDashboard        | `flake.nix`: `nix run .#logo`, `logo-drift`, `passthru.brandAssets` (`papdashboard.svg`, `favicon.svg`, `logo.svg`, `logo-light.svg`)                                                                                                                              |
| 4  | PapDashboard        | Docs: README `## Brand`, FEATURES rows 7.6, CHANGELOG, AGENTS.md                                                                                                                                                                                                   |
| 5  | go-service-template | Brand kit: `scripts/logo.py`, `internal/brand/` (embed, one `Assets()` table, `Mount`), `views/brand.templ` lockup, shell wiring (sidebar mark, head links to tab icon, touch icon, manifest, theme color)                                                         |
| 6  | go-service-template | Flake: `apps.logo`, `checks.<system>.logo-drift`, `passthru.brandAssets`; `.go-structure-linter.yaml` records why the assets sit beside their package                                                                                                              |
| 7  | go-service-template | Tests: `internal/brand/brand_test.go`, `views` tests, `TestChain_BrandOwnsTheTabIcon` through the real middleware chain; `routingtest.AssertStopsOnRefusal` as the one refusal assertion; brand panics carry coded errors                                          |
| 8  | go-service-template | Probes: `scripts/probe.sh` and `scripts/image-smoke.sh` assert the brand routes; `scripts/docs-command-smoke.sh` classifies `nix run .#logo`                                                                                                                       |
| 9  | go-service-template | Rename flow repaired: `flake.nix` has `pname` and `command` as two `let` bindings that every reference follows (`subPackages`, `extraMeta.mainProgram`, the entry-point assertion, the systemd-unit check, the smoke archive)                                      |
| 10 | go-service-template | README "Start": seven steps; package name and command name are mechanical rewrites with proofs; `nix fmt` is part of the flow; the stale "That set is" list replaced by the observed set                                                                           |
| 11 | go-service-template | `scripts/adopter-smoke.sh`: clone, rename, build, boot, probe; `--keep-command`, `--image`; refuses outside the archetype (ROADMAP section 3's adopter smoke)                                                                                                      |
| 12 | go-service-template | Docs: CONTRIBUTING (verdict rule, the rename half of the dogfood probe), FEATURES (row, header, count 54), DOMAIN_LANGUAGE (`Adopter smoke`, `Smoke script`, `Dogfood probe` rows), ROADMAP section 3, CHANGELOG (Added, Fixed, Changed), AGENTS.md (line-neutral) |
| 13 | go-service-template | CI green on the final head `9de9ba1`; template and origin in sync                                                                                                                                                                                                  |
| 14 | SystemNix           | `docs/services/papdashboard.md`: brand refresh runbook subsection; `docs/agents/integration-registry.md`: registry conventions note on brand sources (brandAssets first, assets copy second); CHANGELOG entry; a rule the dead subagent had invented was removed   |

## b) PARTIALLY DONE

| # | Where               | State                                                                                                                                                                                                                                                 |
| - | ------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1 | PapDashboard        | Code, flake and docs are in; the repo's own gate stays red for two reasons that predate the session (fts5 tags, idempotency suite), so "green under buildflow" is not true there                                                                      |
| 2 | PapDashboard        | Brand exists in the repo and on `master` (in sync with origin); not deployed, the live site is unchanged                                                                                                                                              |
| 3 | SystemNix           | Docs only. No SystemNix module reads `papdashboard.brandAssets`; the only consumer-side piece is the pre-existing `dashboardIcons` pack in `modules/nixos/services/papdashboard.nix`. Whether SystemNix should render the mark anywhere is question 1 |
| 4 | SystemNix           | Commits are local (the branch is 63 ahead of origin). I never push                                                                                                                                                                                    |
| 5 | go-service-template | The rename still has hand edits (step 2: `Name`/`Short`, the `<name>` placeholders); the one-pass helper stays a ROADMAP idea                                                                                                                         |
| 6 | go-service-template | `scripts/adopter-smoke.sh` is wired into the docs and CONTRIBUTING but into no CI job; it protects the rename only when someone runs it                                                                                                               |
| 7 | go-service-template | The docs battery: `docs-gates run .` red before this session (annotate 1, unharvested items, cadence) and still red; this report makes it 21 unarchived reports                                                                                       |
| 8 | go-service-template | `buildflow` exit 69 on the final tree: no failing step, but four error-severity findings that predate the session (three docs gates, the AGENTS.md line count, TODO rows 41 and 43)                                                                   |

## c) NOT STARTED

| # | What                                                                                                              | Why it is open                                         |
| - | ----------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------ |
| 1 | Harvest of section f into `TODO_LIST.md` / `ROADMAP.md`                                                           | You said: report, then wait                            |
| 2 | The docs archive ritual (21 live reports, oldest 33 days)                                                         | TODO row 41, predates the session                      |
| 3 | Pushing SystemNix; deploying PapDashboard through the runbook                                                     | Owner actions (lock bump is probe-before-lock)         |
| 4 | A CI job (nightly or dispatch) for `scripts/adopter-smoke.sh`                                                     | Needs network and minutes; a decision                  |
| 5 | Unit tests for `scripts/logo.py` (both repos)                                                                     | Verified by `--check`, the drift gate and the eye only |
| 6 | Upstream issues: go-nix-helpers (`pname` doubles as `mainProgram`), BuildFlow (single-step verdict, result cache) | Not filed; candidates only                             |
| 7 | TODO row 44: the `GET /` page links `/app.css`, nothing serves it                                                 | Opened by this session on 2026-12-24, not fixed        |
| 8 | The one-pass `rename` helper                                                                                      | ROADMAP section 3                                      |
| 9 | Open-graph preview image (`og:image`) for the brand                                                               | Not in the request                                     |

## d) TOTALLY FUCKED UP!

Honest list, all mine unless marked:

| #  | What happened                                                                                                                                                                                                                                                                                                                                                                | Cost / state now                                                                                                    |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| 1  | The first flake hoist was syntactically broken (`${pname}-image-load` parses as subtraction in Nix); the daemon committed it (`178120c`, 05:23) before I fixed it (`f7a1ed6`, 05:27)                                                                                                                                                                                         | A flake that does not evaluate sits in history; CI never ran on it (it ran on the fix); the window was four minutes |
| 2  | `scripts/adopter-smoke.sh` went through six full runs, three lost to its own bugs: an edit aimed at a directory before it was renamed, a lost closing quote in `Name = "Wobble`, `grep` without `-E` (the alternations never matched), a guessed page title, the dirty-clone stamp passed to nobody, and a placeholder check that matched the script's own `<name>` literals | The last one was committed at 07:04 (`a0b30da`) and failed on its own clone until the fix at 07:15 (`9de9ba1`)      |
| 3  | README, FEATURES and CHANGELOG said "ADOPTER SMOKE: CLEAN" while the committed script failed (true for the development copy, same commands, false for the committed one)                                                                                                                                                                                                     | True again since `9de9ba1` (07:15); the window was 11 minutes                                                       |
| 4  | I renamed `ExecStart` to a binary that does not exist in the first clone, my own deviation from the README, and chased the image entry point for a while                                                                                                                                                                                                                     | About 20 minutes                                                                                                    |
| 5  | A pointless `rm -rf /dev/null` prefix in one command; the guard blocked it, nothing was deleted                                                                                                                                                                                                                                                                              | None, but it was careless                                                                                           |
| 6  | Heavy jobs overlapped (two BuildFlow gates, nix builds, the machine at load 35 to 100): the clone gate and two template gates failed on timeouts and were rerun                                                                                                                                                                                                              | About 30 minutes; three reruns                                                                                      |
| 7  | The in-shell `jq` is the Go builtin: `.packages.x86_64-linux` and `.locks.nodes["go-nix-helpers"]` failed three times before I called the real binary                                                                                                                                                                                                                        | Small, repeated                                                                                                     |
| 8  | An in-place `perl -pi` on my own script mangled it (unterminated `if`); a `write` was refused because that perl had changed the file                                                                                                                                                                                                                                         | One rewrite                                                                                                         |
| 9  | I believed `nix fmt` (treefmt) formats markdown here; it does not, dprint does. Two files were committed unaligned until `dprint fmt`                                                                                                                                                                                                                                        | Caught by `dprint check`                                                                                            |
| 10 | I added a line to `scripts/docs-command-smoke.sh` without shfmt; the gate reported 11 findings                                                                                                                                                                                                                                                                               | One alignment fix                                                                                                   |
| 11 | Scope: the request was a logo and templates; about 60 percent of the template effort went into the rename flow. The trigger was the repo's mandatory probe and the defects were real                                                                                                                                                                                         | Justified, not planned                                                                                              |
| 12 | The one subagent I dispatched died on the provider limit and had written an invented rule into SystemNix docs before dying                                                                                                                                                                                                                                                   | Removed and re-verified against the tree                                                                            |
| 13 | This report adds the 21st unarchived report to a cadence gate that is already red                                                                                                                                                                                                                                                                                            | TODO row 41                                                                                                         |

## e) WHAT WE SHOULD IMPROVE! (the self-review you asked for)

**What did you forget?**

- That the fleet module sets `meta.mainProgram = pname`. I assumed the
  binary's name flows from `cmd/<dir>`; the image entry point silently
  followed `pname` and pointed at a missing binary after a rename. The
  clone's `nix flake check` found it, nothing in the archetype could.
- That `.gitignore` is a rename site: `go-structure-linter` wants a binary
  named after the module's last path segment ignored.
- That the smoke script contains the template's own patterns, so the
  rewrites hit it and the placeholder check matches itself.
- That a dirty clone stamps `<rev>-dirty`, which `image-smoke.sh` must be
  told.
- shfmt after a one-line edit; dprint after markdown edits.
- To re-run the committed artifact. Every "final" claim before `9de9ba1`
  rested on a development copy of the script.

**What is stupid that we do anyway?**

- `AGENTS.md` is capped by a stale linter pin (`go-structure-linter`
  v0.11.5 counts one line too many; the fix is untagged upstream, TODO row
  43), so every edit must be line-neutral.
- The auto-commit daemon commits non-building intermediates; only pushed
  heads meet CI.
- `buildflow -s <step>` on a clean tree scans nothing and reports no
  findings; a single step is for fixes, not verdicts (now in CONTRIBUTING).
- The docs cadence gate has been red since 2026-12-06.
- Three copies of the brand generator exist now (monitor365, PapDashboard,
  the template) with no shared core.

**What could you have done better?**

- Run the adopter smoke first. The README's own "Prove it" step, executed
  on a clone before any lint polish, surfaced every real defect in minutes.
- Dry-run each documented command on a scratch copy before the first full
  run (basic versus extended regex, quoting through three nested languages,
  step order).
- Write "Verified" into a living doc only after the committed artifact
  passed, not the development copy.
- One heavy job at a time on this machine.
- Edit my own scripts with the edit tool, never in place with perl.

**What could you still improve?** Section f.

**Did you lie to me?** No deliberate lie. Three things I stated too early:
"clean" for a dogfood run that had not yet built the image; "CLEAN" in
three living docs while the committed script failed (d3); "about three
minutes" in CONTRIBUTING is an estimate (observed 2 to 5.5 minutes).

**How can we be less stupid?** Make the rename flow a checked artifact: the
smoke in CI (nightly), an eval-time assertion that `./cmd/${command}`
exists, and a drift alarm between the README's step titles and the script.

**Ghost systems (a capability nothing uses):**

- `passthru.brandAssets` on both packages: produced, documented, consumed by
  nothing. Its stated consumer is a deployment that shows the mark outside
  the app; SystemNix is that deployment and does not read it yet. Value:
  one source for the mark everywhere, same rev as the binary. It should be
  integrated (section f, SystemNix item) or the passthru is decoration.
- `scripts/adopter-smoke.sh`: wired into docs, not into CI. Value is real
  but only on demand.
- Pre-existing, unchanged: `nix run .#app-image-load` has never met a
  daemon; the `GET /` page links a stylesheet nothing serves (TODO 44).

**Scope creep trap?** Yes, see d11. The probe was mandatory; the depth was
my choice (two rename axes, a new script, a guard).

**Did we remove something useful?** No code removed. Replaced: the README's
stale "That set is" list, the "Image name" step (its registry note lives in
step 3), one ROADMAP bullet (the adopter smoke exists now), one AGENTS.md
gotcha line (rewritten line-neutral, same four facts plus `command`).

**Split brains created?**

- The binary's name now lives in two places: the directory `cmd/<name>` and
  the `command` binding. They must agree; only the module's empty-binary
  guard notices when they do not. An eval-time `builtins.pathExists` check
  would close it.
- README "Start" and `scripts/adopter-smoke.sh` state the same rewrites
  twice (prose and code). A title-matching check would catch drift.
- `scripts/image-smoke.sh` keeps an `app:latest` fallback tag while the
  flake tags `${pname}:latest`; harmless, unused when the annotation exists.
- `internal/app.Name` is the brand's single source; the smoke derives it
  from the service name, so the two names agree only in the smoke.

**Tests:** the brand has unit tests, a chain test and two probes. The two
`logo.py` generators have none (drift gate and `--check` compare output
with output). The adopter flow has one script and no assertion library of
its own. Next: pytest for the generator's pure geometry, a CI slot for the
smoke.

**Inherited claims re-verified:** the dead subagent's SystemNix rule
(re-read against the module, removed); README "green by construction"
(false: twelve unformatted files, fixed); README "That set is" (stale,
replaced); "step 3: `pname` renames the repository" (true, and it broke
the flake, fixed).

## f) Up to 50 things to get done next

A brainstorm, not a commitment list. Nothing here is harvested into
`TODO_LIST.md` or `ROADMAP.md` yet; tags say where each would belong.

Template

1. [TEMPLATE, TODO] Harvest this list: keep what is bounded as TODO rows,
   the rest as ROADMAP fuel or WONT-DO.
2. [TEMPLATE, TODO 41] Archive ritual for `docs/status/`: 21 live reports,
   oldest 33 days; banners, manifest rows, live table.
3. [TEMPLATE, TODO 43] Bump the `go-structure-linter` pin in BuildFlow once
   the `CountLines` fix is tagged; then the AGENTS.md budget is real again.
4. [TEMPLATE, TODO 44] `GET /` links `/app.css`, nothing serves it: mount
   the library stylesheet or drop the link; the lockup renders unstyled
   until then.
5. [TEMPLATE, TODO] CI: run `scripts/adopter-smoke.sh` nightly and on
   dispatch (`--image` needs a runtime on the runner).
6. [TEMPLATE, TODO] Eval-time assertion that `./cmd/${command}` exists and
   holds a `package main`, so the `command` binding cannot drift.
7. [TEMPLATE, TODO] A drift alarm in `scripts/docs-command-smoke.sh`: the
   step titles of README "Start" must match the headings in
   `scripts/adopter-smoke.sh`.
8. [TEMPLATE, TODO] pytest for `scripts/logo.py`: viewBox, path counts,
   determinism, the name's initial; the gate's `pytest-test` step then has
   something to run (today: "no tests ran").
9. [TEMPLATE, TODO] Raise the `nix-build` and `nix-flake-check` step
   budgets in `.buildflow.yml`; under load the default deadline (1m22s)
   killed a healthy build twice.
10. [TEMPLATE, TODO] Add shfmt to treefmt (`programs.shfmt`) so shell
    formatting is caught by `nix fmt`, not only by the gate.
11. [TEMPLATE, TODO] Decide whether markdown belongs to `nix fmt` (dprint
    plugin in treefmt) or document that dprint is BuildFlow-only here.
12. [TEMPLATE, TODO] Dark lockup: check that the shell switches to
    `logo-light.svg` under `prefers-color-scheme: dark`, or drop the file
    from the served table.
13. [TEMPLATE, TODO] A brand test for the `NoDashboard` leg: the brand owns
    `/favicon.svg` by pattern specificity there too.
14. [TEMPLATE, ROADMAP] Open-graph preview image (`og:image`, 1200x630) in
    the generator and a head link.
15. [TEMPLATE, ROADMAP] The one-pass `rename` helper that folds step 2's
    hand edits into the rewrites (ROADMAP section 3).
16. [TEMPLATE, TODO] Visual QA of the marks at 16, 32 and 180 px, and a
    maskable safe-zone check against the platform guidance.
17. [TEMPLATE, TODO] Cache-busting for the brand files after a rename
    (`max-age=86400` keeps an old tab icon for a day): a `?v=<rev>` query
    or a shorter max-age on `/manifest.webmanifest`.
18. [TEMPLATE, TODO] `--systemd` leg for the adopter smoke: the transient
    unit on the renamed clone's binary.
19. [TEMPLATE, TODO] Triage the 37 `govulncheck` findings (dependency
    bumps through the appkit train).
20. [TEMPLATE, TODO] Decide `nix run .#app-image-load`: retire or prove
    (report of 2026-12-16, item 35).
21. [TEMPLATE, TODO] Rows 38 and 39: the daemon's commit gate and
    starvation (pma #357, #358).
22. [TEMPLATE, TODO] An ADR under `docs/decisions/`: "the brand is
    generated, never hand-edited; the drift check is the contract".
23. [TEMPLATE, TODO] README "Verify": one example line each for
    `scripts/adopter-smoke.sh --keep-command` and `--image`.

PapDashboard

24. [PAP, TODO] Make the gate honest: `-tags fts5` in the BuildFlow test
    step, or skip those two tests when the binary lacks fts5.
25. [PAP, TODO] Fix or quarantine `TestIdempotencyClaimContractSuite` so
    `nix flake check` and `.#checks.x86_64-linux.test` go green.
26. [PAP, TODO] Raise the `nix-build` budget in PapDashboard's
    `.buildflow.yml` (killed by the deadline in this session's run).
27. [PAP, TODO] The six `assets-directory` findings of
    `go-structure-linter` on `internal/templates/static/*.svg`: record an
    exclusion with its reason, as the template does.
28. [PAP, TODO] pytest for PapDashboard's `scripts/logo.py` (same shape as
    item 8).
29. [PAP, TODO] Confirm AGENTS.md names the SystemNix consumption path
    (`brandAssets`) beside the brand bullet.
30. [PAP, OWNER] Publish: image push, then the SystemNix deploy.

SystemNix

31. [SX, DECISION] Wire `papdashboard.brandAssets` into
    `modules/nixos/services/papdashboard.nix` (tile mark, any page SystemNix
    renders), or record why not. Today the passthru has no consumer.
32. [SX, TODO] `scripts/pre-deploy-check.sh`: assert the brand files exist
    in the package the module will use.
33. [SX, OWNER] Push the local commits (63 ahead).
34. [SX, OWNER] Fix the "Negative lint tests" runner credential (ssh fetch
    of the private `ai-meter` input fails; 294 cases).
35. [SX, OWNER] Lock bump for `papdashboard` per the runbook
    (probe-before-lock), then `nix run .#deploy`.
36. [SX, TODO] After the deploy: curl the live `/favicon.svg`,
    `/manifest.webmanifest` and the lockup; record the result.

Fleet and upstream

37. [UPSTREAM] go-nix-helpers: a warning when `subPackages` names a
    directory that differs from `pname` and `extraMeta.mainProgram` is
    unset (would have caught the entry-point defect at eval).
38. [UPSTREAM] BuildFlow: single-step mode reports nothing on a clean tree;
    a cached `--fix` writes nothing. File or document.
39. [UPSTREAM, OWNER] go-structure-linter: tag the line-count fix (TODO 43
    unblocks).
40. [FLEET, ROADMAP] One brand core for the three generators (monitor365,
    PapDashboard, template): shared font loading, rasterizing, manifest;
    per-service geometry only.
41. [FLEET, ROADMAP] `scripts/logo.py --mirror <dest>` in the template as
    monitor365 has it, for projects without a `brandAssets` passthru.
42. [FLEET, TODO] A fleet check that every service built from the template
    carries `logo-drift` green (a census row, not a rewrite).
43. [FLEET, TODO] The adopter smoke idea ported to the other archetypes
    (cqrs-htmx app, go-daemon) if they share the rename shape.
44. [FLEET, ROADMAP] Brand tokens (the two brand colors) exported beside
    the SVGs for pages that want to paint with them.

This session's loose ends

45. [TEMPLATE, DECISION] What `passthru.brandAssets` should carry for a
    tile that wants PNG: today three SVGs only; add the PNG icons, or leave
    rasterizing to the consumer.
46. [SESSION] Re-run `scripts/systemd-smoke.sh` on the template once a
    session touches the units again (untouched here).
47. [SESSION] The intermediate broken flake commit `178120c`: note it in
    the CHANGELOG or leave history as it is.
48. [SESSION] Keep `~/.cache/tpl-logo/` until the owner has read this
    report, then trash it.
49. [SESSION] Re-verify the dark lockup and the `NoDashboard` favicon
    ownership on the built binary (items 12 and 13) in one boot.
50. [SESSION] WONT-DO candidates, listed so they are not rediscovered:
    `favicon.ico` (latest browsers only, by policy), a rename helper
    beyond README section 3, an image for every social network.

## g) Questions I can not figure out myself

1. Should SystemNix itself show PapDashboard's mark anywhere (a dashboard
   tile, a page SystemNix renders), reading `papdashboard.brandAssets`? I
   found no SystemNix surface that renders a PapDashboard logo today; only
   the pre-existing `dashboardIcons` pack exists. If no: the brand work is
   complete as it stands. If yes: which surface, and at what size?
2. Should an adopter rename the command directory by default
   (`cmd/app` becomes `cmd/<service>`, README step 4), or should the
   archetype keep a fixed `app` command name and drop step 4 to a note? I
   made the rename the default and `--keep-command` the alternative.
3. Do you want the three upstream items filed (go-nix-helpers warning on
   `pname` versus `mainProgram`, BuildFlow single-step verdict and cache,
   the go-structure-linter tag request), each with the evidence from this
   session? I did not file them unasked.
