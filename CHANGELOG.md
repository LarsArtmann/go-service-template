# Changelog

All notable changes to this project are documented in this file.

## [Unreleased]

### Documentation

- Reconciled historical follow-ups with shipped work and routed unresolved
  decisions to the roadmap. Freshness, full replay, annotation and routing
  pass; archive cadence remains open in TODO row 41.

### Added

- 2026-12-31: the issue sweep, six fixes with their proofs.
  - Master's own `Templ regen drift check` was red (run 52760716917):
    BuildFlow's `templ-generate` step normalizes the generated files with
    goimports (unconditionally since 2026-12-19) while this repo committed
    raw output and CI compared raw. The committed form is now BuildFlow's,
    goimports is pinned as a `go.mod` tool so CI and the local step emit
    identical bytes, and the drift check runs the same two commands. The
    pin trips BuildFlow's `go-tool-run` canary (`--help` exits 2); that
    step is skipped until BuildFlow probes tools differently (TODO row 45).
  - #15: `image-push.yml`'s header states the cadence without the
    archetype self-reference.
  - #11: `scripts/docs-command-smoke.sh --self-test` checks every
    classified row — three had vanished from every living doc behind a
    green self-test — and `CHANGELOG.md` left `DOCS`: history is not
    documentation.
  - #16: `TestName_IsASingleToken`. cmdguard derives the CLI root verb
    from `Name`'s first word, so `Name = "Stargazer Log"` made the binary
    answer to "Stargazer" alone; reproduced, and the new test fails first
    with the fix in its message.
  - #10, #12: README "Start" clones with `--origin archetype` and makes
    that remote push-dead (`git remote set-url --push archetype no_push`):
    a remote's name is no guard, a lone remote is a default push
    destination — proven in a scratch sandbox, where a bare `git push`
    and `git push archetype` exit 128 and `git town sync` reaches
    nothing. The adopter's repository becomes `origin` before any rename
    work. Step 3 rewrites the advisory URL, the contributor title and the
    image repository, with a proof in step 9. Step 8 is
    `scripts/adopter-smoke.sh --uninstall`: it removes the archetype's own
    tool with its inventory row and every doc mention and proves nothing
    survives. The smoke replays steps 0, 3, 8 and 9: CLEAN with `--image`,
    on `d052029` and again on the merged `d4aae18`.
  - #5: the Go floor is 1.27.5. `go.mod`, `.buildflow.yml` `GOTOOLCHAIN`,
    `flake.nix` `goTarballVersion` and `goTarballHash.nix` move together
    (the SRI hash decodes to go.dev's checksum). `buildflow -s govulncheck`
    reports no vulnerabilities (six stdlib findings on 1.27.4), the
    flake-built binary reports go1.27.5, the dogfood probe is clean, and
    `vendorHash.nix` stayed valid.
  - Dependabot ignores `go.opentelemetry.io/*`: all thirteen otel modules
    are indirect here and arrive through go-appkit/otel, so PRs #6, #7 and
    #8 moved the preset tuple piecemeal and were red on the nix jobs by
    construction (every `go.mod` change needs a `vendorHash` Dependabot
    cannot compute). CONTRIBUTING.md carries the recipe for the Go PRs
    that remain, and no longer calls ruff, mypy, bandit and govulncheck
    full-pipeline-only.
- 2026-12-31: skills sweep — all 19 requested skills applied and verified.
  Fixed: the CI golangci-lint pin now matches the dev shell (v2.16.0, the
  `ci-lint-pin` check is green); `internal/api` and `internal/app` wrap
  failures with go-error-family codes instead of `fmt.Errorf`; golines and
  the stream scanner error check are clean; docs-gates annotate/audit-all
  findings are fixed (9 of 10 gates pass; cadence remains row 41). Bumped
  ginkgo v2.41.1, gomega v1.47.7, templ-components v1.30.1 and regenerated
  `vendorHash.nix`; `nix build .#app` succeeds. Added the Ginkgo acceptance
  suite (`internal/api/api_behavior_test.go`, `api_suite_test.go`), the
  `art-dupl:accept` rationales for the three intentional test clones, ADR
  0002 (one Go module, no sub-modules), a templ-components re-audit
  (score 59 → 71), the 21-report libs dashboard refresh, and the eight
  review artifacts under `docs/architecture-understanding/`,
  `docs/reviews/` and `docs/planning/`. `.buildflow.yml` skips the
  BuildFlow `go-tool-run` false positive (TODO row 45); TODO rows 45-51 (including two
  harvested freshness items and the banned-indirect-dependency record) and
  the updated stamp table land here. Verified: `go build ./...`, `go vet
  ./...`, `go test ./... -race -count=1`, `go test -tags events ./...
  -race -count=1`, `golangci-lint run ./...` (0), `erraudit lint ./...
  --type-aware` (0), `docs-gates run .` (9/10), `python3
  scripts/audit-series.py` (clean).
- 2026-12-25: `scripts/adopter-smoke.sh`, the adopter smoke ROADMAP section 3
  asked for: it clones the commit into a throwaway directory and walks the
  README's "Start" section (module path, names, package name, command name,
  brand, tidy, format, build), runs the section's three proof `grep` calls, both
  test suites and `nix flake check`, then boots the flake-built binary for
  `scripts/probe.sh` and reads the brand from the wire. `--keep-command`
  plays the adopter who keeps the generic `app` binary, `--image` adds
  `scripts/image-smoke.sh` on the clone's OCI layout. Result 2026-12-25:
  `ADOPTER SMOKE: CLEAN` for the full rename (image smoke PASS under
  podman on the clone's layout) and for `--keep-command`. README "Start"
  numbers seven steps now: the package name and the command name are
  mechanical rewrites with their own proof, each proved like the module
  path; FEATURES carries the row.
- 2026-12-24: the brand kit — every scaffolded service ships its whole
  face, generated from one definition and wired end to end.
  `scripts/logo.py` writes `internal/brand/assets/`: `mark.svg` (the
  service's initial on an ink tile), `favicon.svg`, the 192/512 PNG pair,
  the maskable pair, `apple-touch-icon.png`, the `logo.svg`/`logo-light.svg`
  lockups and `manifest.webmanifest`. The name is `internal/app.Name`, which
  the generator reads, so a rename plus `nix run .#logo` regenerates
  everything; the wordmark is Space Grotesk 2.0.0 (OFL-1.1), outlined. The
  new `internal/brand` package embeds the files and serves them from one
  table (`Assets()`: routes, the shell's links, the tests); `views.Mount`
  registers them before the shell, whose sidebar now shows the mark beside
  the name and whose head links the tab icon, the touch icon, the manifest
  and the brand's theme color. `/favicon.svg` was the preset dashboard's
  route, answering its own mark; the brand's `GET` pattern is the more
  specific one, so one icon serves every page — pinned through the real
  middleware chain by `TestChain_BrandOwnsTheTabIcon`. Flake: `nix run
  .#logo` (`-- --check` compares), the check `logo-drift` (hermetic; red on
  a planted edit) and `passthru.brandAssets` (`mark.svg`, `logo.svg`,
  `logo-light.svg`) for a deployment that shows the mark outside the app.
  `scripts/probe.sh` and `scripts/image-smoke.sh` assert the brand routes;
  `scripts/docs-command-smoke.sh` classifies the two commands. The README
  carries the lockup and a Brand section, and the rename ritual its step.
  `routingtest.AssertStopsOnRefusal` is the one refusal assertion behind the
  route packages' Mount tests, the brand's own panics carry coded errors
  (`brand.*`, go-error-family), and `.go-structure-linter.yaml` records why
  the brand files sit beside their package (an embed directive reaches no
  other directory).
- 2026-12-15: the go-appkit utilization work (plan
  `docs/planning/2026-12-15_03-51_SUPERB-appkit-utilization-100.md`). The
  composition root gains a `presetOption` seam plus `APP_LOG_FORMAT` and the
  `APP_METRICS_USER`/`APP_METRICS_PASS` pair (both or neither, else the
  `app.metrics_credentials_incomplete` rejection — core accepts a half pair).
  Routes and pages register through the new `internal/routing.Registrar`:
  served AND listed under a one-line summary, and a bad pattern comes back as
  an error instead of the mux's panic. The create example answers 201
  Created via `httpx.WithStatus`. `internal/app/chain_test.go` walks every
  surface through the real middleware stack via `testkit.Serve`, and
  `internal/app/legs_test.go` exercises each env leg (security standard and
  strict incl. the #84 fail-fast, otel with a stdout-exporter span, realtime
  under `NoTimeout` per #109, metrics behind Basic Auth, the log-format
  grammar). The event skeleton is wired into `app.Serve` behind
  `-tags events` (`APP_EVENTS_DSN`; projections in a StartHook, ready check
  on /readyz, shutdown in the spine's hooks) and CI now runs the tagged
  tree's tests (`Test (events tag)`). Both systemd units ship
  `APPKIT_SECURITY=standard`.
- 2026-12-04: the out-link guard, `scripts/ci-nix-out-links.py`, and its
  flake check `checks.<system>.ci-nix-out-links`. Rule, per job and in
  step order: a workflow step that reads a `nix build` workspace link
  (`result`, or an `--out-link` name and its `-1`/`-2` siblings) which two
  or more earlier `nix build` commands in the same job produced is a
  finding. Its first self-test case is the regression under Fixed below;
  9 of 9 cases, built in the Nix sandbox. Not analyzed: composite actions
  and reusable workflows.
- 2026-12-04: CI job `nix-checks` builds every `checks.x86_64-linux.*`,
  the names evaluated from the flake, so a declared check is gated from
  the moment it exists. It closes the class behind two earlier gaps:
  `systemd-unit-verify` was in no CI job since 2026-12-03, and
  `docs-command-smoke` sat red on master for days before 2026-12-03.
- 2026-12-05: a FEATURES row-count gate inside
  `scripts/docs-command-smoke.sh --self-test` (the same script is the flake
  check `checks.<system>.docs-command-smoke`, built in CI by the
  `nix-checks` job). It re-derives the `**Row count:**` prose line of
  `FEATURES.md` from the status cells of that file's tables (second cell of
  each table row; the five statuses FULLY_FUNCTIONAL, PARTIALLY_FUNCTIONAL,
  BROKEN, DISABLED, PLANNED) and fails with both the counted and the stated
  numbers when they differ. Reason: the hand-written line had drifted before
  (it claimed 38 FULLY_FUNCTIONAL and 4 PARTIALLY_FUNCTIONAL where the
  tables held 37 and 5). Proven on the host (clean, exit 0), against a
  tampered copy that said `49 rows` (FAIL naming the drift, exit 1), and
  inside the Nix sandbox
  (`nix build .#checks.x86_64-linux.docs-command-smoke`, exit 0).

### Fixed

- 2026-12-31: corrected the dev-gate claims (#14) and `SECURITY.md`'s secret
  scanner bullet (#13). `CONTRIBUTING.md`, `README.md`, `AGENTS.md` and
  `SECURITY.md` no longer present `buildflow --build-mode dev` as a gating
  golangci-lint run: dev runs the linter, but its findings are
  warning-severity and do not fail the default error gate, and the
  `-tags events` build and templ regen drift check are CI-only. `SECURITY.md`
  now names the existing `secrets` job (`gitleaks git . -v --redact`, pinned
  v8.30.1) and its on-demand local step `buildflow -s gitleaks`; the stale
  `TODO_LIST.md` row 12 reference is gone (the row itself was already
  absent). Verified on a scratch clone: an `err113` finding surfaced as a
  warning and the dev linter step exited 0, while `golangci-lint run ./...`
  showed it.
- 2026-12-25: the documented rename broke the flake, found by the dogfood
  probe the brand kit required. Renaming `pname` failed `nix flake check`
  with `attribute 'app' missing`: `flake.nix` named `packages.app`,
  `apps.app-image-load` and `packages.app-image` by literal, and every
  doc, script and workflow mention of `.#app` went stale with them; and
  since the fleet module names the main program after `pname`, the image
  entry point became `/bin/<new name>` for a binary still built as
  `bin/app`. Now `pname` and `command` are two `let` bindings at the top
  of `flake.nix` that every reference follows (`subPackages`,
  `extraMeta.mainProgram`, the entry-point assertion, the systemd-unit
  check, the smoke archive), and the README rewrites the mentions.
- 2026-12-04: the `nix-image` CI job builds the packaged OCI image into its
  own `smoke-archive` link. The docs and audit-series step added on
  2026-12-03 ran a second `nix build`, which re-pointed the shared `result`
  symlink, so the boot/probe/drain step failed with
  `archive not found: result/layout` (run 47264562905). Green since
  `6053ea7` (run 47268620656).
- 2026-12-04: `scripts/audit-series.py` passes ruff again (`re.S` became
  `re.DOTALL`, one long line is wrapped); the gate still reports clean
  over 21 reports.
- 2026-12-05: `docs/review/libs/README.md` line 77 linked `AGENTS.md` as
  `../../AGENTS.md#fleet-library-audits-2026-11-23`, which resolves to the
  non-existent `docs/AGENTS.md`; it is now
  `../../../AGENTS.md#fleet-library-audits-2026-11-23` (the repo-root file).
  It was the link checker's only finding:
  `lychee --offline docs/review/libs/README.md` now reports 0 errors (24
  links OK) and `scripts/audit-series.py` stays clean over 21 reports.
- 2026-12-05: `scripts/audit-series.py` line 184 had an unused loop
  variable (`offset`, reported by vulture); it is now `_`.

### Changed

- 2026-12-25: the rename ritual formats after the module-path rewrite (README
  step 6 is `go mod tidy && nix fmt && go build ./...`). Why: the first
  end-to-end rename of a clone built and tested green but left twelve Go
  files failing gofmt and gofumpt, because the new module path sorts
  inside the import blocks where the old one did not; `nix fmt` re-sorts
  them. CONTRIBUTING "The workflow" now also says that a verdict comes
  from the full gate, not from `buildflow -s <step>`, and "Template
  changes" names `scripts/adopter-smoke.sh` as the rename half of the
  dogfood probe.
- 2026-12-24: FEATURES corrects the `GET /` templ page to
  PARTIALLY_FUNCTIONAL, found while wiring the brand: the frame links
  `/app.css` and nothing serves it, so the page renders without the
  library's styles (wire check on the built binary: 404 for the stylesheet,
  no `<style>` in the document). Opened as TODO_LIST row 44.
- 2026-12-24: nine upstream issues filed from the two 2026-12-22 status
  reports after a verify pass at each owning repo's HEAD: go-appkit #140,
  #141 and #142, go-nix-helpers #13 and #14, docs-gates #21, SKILLS #12
  and #13, go-structure-linter #22 (drafts under `docs/drafts/`, rows in
  `docs/review/UPSTREAM_INTAKE.md`). The dev gate's `AGENTS.md has 221
  lines` finding is traced to go-structure-linter v0.11.5, which counts a
  newline-terminated file one line too many; the fix is on its master in
  no tag and BuildFlow pins the tag (TODO row 43). The file itself is at
  its 220-line budget, so the earlier "bring it to 219 lines" item is
  withdrawn.
- 2026-12-07: the appkit tuple stamped in one ritual, now that preset has
  tagged again: preset v0.1.1 → v0.1.2, core v0.13.1 → v0.14.0, httpx
  v0.2.0 → v0.3.0, cqrs v0.10.0 → v0.11.0, config v0.1.1 → v0.1.2. Preset's
  requirements carry health v0.3.2, errorpages v0.1.3, otel v0.4.0, realtime
  v0.2.0, security v0.3.0 and systemd v0.2.0. `vendorHash.nix` recomputed, so
  `nix build .#app` is green; the dogfood probe is clean (endpoint matrix,
  classified bind failure, drain phases under load). This retires the blocked
  refresh row: no consumer code changed, the bump is dependency-only.

- 2026-12-04: `nix-image` is image-only again (build, structure check,
  package into its own `smoke-archive` link, boot). The docs and
  audit-series steps it carried since 2026-12-03 moved to `nix-checks`.
- 2026-12-05: `.buildflow.yml` gained
  `env: BUILDFLOW_VULNIX_RUNTIME_CLOSURE: "1"`. BuildFlow's vulnix step
  scans `./result`; by default vulnix 1.12.5 scans the runtime plus
  build-time closure, which flagged 21 nixpkgs toolchain packages that
  never ship (binutils, gcc, go, cargo, ...). In runtime-closure mode it
  reports one package, glibc-2.44-57 (CVE-2026-5435, CVSS 7.3;
  CVE-2026-6238, 6.5), and the step was green with that single warning on
  2026-12-05 at 19:09. The step still turns red whenever nix prints a line
  after the JSON array (for example `waiting for another Nix process...`
  under lock contention): BuildFlow's JSON extraction tolerates text only
  before the array, so it reports `wait for vulnix: exit status 2` instead
  of the findings. That is BuildFlow
  [#142](https://github.com/LarsArtmann/BuildFlow/issues/142), filed on
  2026-12-05.

- 2026-12-03: `systemd/app-user.service` ships the user-manager half of the
  deploy path (owner task T63, item 35 of lead-engine's always-on research).
  It is the system unit minus what a user manager refuses — no `User=`/`DynamicUser=`
  (`systemd-analyze --user verify` on the shipped system unit answers
  "DynamicUser= enabled for user unit … Refusing.", reproduced on systemd
  262), no `After=/Wants=network-online.target` (not a user-manager target),
  `WantedBy=default.target` — and keeps the same `Type=notify` +
  `WatchdogSec=30s` contract that `scripts/systemd-smoke.sh` already proves
  against a real user manager with its transient unit. The remaining
  hardening (`NoNewPrivileges`, `ProtectSystem=strict`,
  `ProtectHome=read-only`, `PrivateTmp`) is the part of the system unit's
  set that is valid under a user manager. The user unit's verify is also a
  gate: a new Linux flake check, `checks.<system>.systemd-unit-verify`, runs
  `systemd-analyze --user verify` on every `nix flake check` with ExecStart
  rewritten to the flake-built binary (a bare template unit fails verify on
  the missing executable, system and user alike — the shipped-file verify is
  documented in README with that caveat). The system unit has no sandbox
  gate: system-scope verify mkdirs `/run` unconditionally and the build
  sandbox has none; its verify was proven host-side on systemd 262.
  Neither shipped unit has ever been installed and booted (system unit
  needs root, user unit an adopter install); FEATURES keeps both rows
  PARTIALLY_FUNCTIONAL.
- 2026-12-03: the appkit core/cqrs pins moved ahead of the preset tag
  (owner task T63, item 34): `go-appkit` v0.12.0 → v0.13.1 and
  `go-appkit/cqrs` v0.9.0 → v0.10.0 — the named targets; cqrs v0.11.0
  exists since 2026-12-03 (default-on command/query audit trail) and stays
  for the next train. No consumer code changed: core v0.13.1 carries zero
  Go source changes over v0.13.0 (its delta is the `go 1.27` floor reset
  plus repo infra; v0.13.0's listener-injection and log-handler seams are
  additive), and cqrs v0.10.0's dependency sweep rides transitively
  (go-cqrs-lite `metaengine` → v4.26.0, `sqliteengine` → v4.9.1 — the
  EnforceCap deadlock fix — `system` → v4.19.0, `id` → v4.7.5). The preset
  stays v0.1.1 (v0.1.2 is not tagged yet; TODO row 22's tuple refresh stays
  blocked on it), templ stays v0.3.1100 (`go tool templ generate`: zero
  drift), the `go` floor stays 1.27.4, `vendorHash.nix` recomputed. Gates:
  build/vet/race green, `-tags events` vet green, `go mod tidy -diff`
  empty, `go mod verify` clean, AGENTS stamp bumped, dogfood probe green.
- 2026-12-03: the library audit series is normalized: one H1 shape for all
  21 reports, a flip trigger on every ABSENT / GRAPH-ONLY verdict and NOT-NOW
  gap (38 bullets in the errata sections), and the audit vocabulary in
  `docs/DOMAIN_LANGUAGE.md`.
- 2026-12-03: seven more upstream findings filed after verification at each
  owning repo's HEAD: templ-components
  [#106](https://github.com/LarsArtmann/templ-components/issues/106),
  go-health-dashboard [#40](https://github.com/LarsArtmann/go-health-dashboard/issues/40),
  go-daemon [#12](https://github.com/LarsArtmann/go-daemon/issues/12),
  go-business-rules [#25](https://github.com/LarsArtmann/go-business-rules/issues/25),
  go-output [#36](https://github.com/LarsArtmann/go-output/issues/36),
  go-sse [#19](https://github.com/LarsArtmann/go-sse/issues/19) and
  go-nix-helpers [#12](https://github.com/LarsArtmann/go-nix-helpers/issues/12)
  (treefmt must leave generated templ output alone by default).
- 2026-12-03: the audits' upstream findings are grouped by owning repo in
  `docs/review/UPSTREAM_INTAKE.md`. The go-appkit slice is filed upstream as
  [#108](https://github.com/LarsArtmann/go-appkit/issues/108) (no option
  passthrough for the health probe and dashboard) and
  [#109](https://github.com/LarsArtmann/go-appkit/issues/109) (the preset's
  SSE streams are cut by the default 30s WriteTimeout), both verified at
  appkit HEAD `16f23b5`; #84/#85 are closed and the go-idempotency pin is
  fixed there. The remaining rows stay open in TODO_LIST row 30.
- 2026-12-03: ADR 0001 "OCI images come from Nix, there is no Dockerfile"
  (`docs/decisions/0001-oci-images-from-nix.md`): the decision, its asserted
  posture, the rejected alternatives and what would reopen it. Until now it
  lived only in changelog prose.
- 2026-12-03: the 21 library audit reports passed an independent QC pass
  (three read-only reviewers; 42 citations re-verified at the pinned HEAD and
  at HEAD, every score recounted). No fabricated citation, no score error.
  Five citations were wrong when written and a dozen findings were overtaken
  by later commits; each affected report now ends with an "Errata (QC pass
  2026-12-03)" section. The go-retry row count and the cqrs-htmx status cells
  are annotated in place.
- 2026-12-03: CI's `nix-image` job builds the `docs-command-smoke` and
  `audit-series` flake checks, so a red docs check is visible in CI instead
  of only in the local gate (the smoke check sat red on master for days).
- 2026-12-03: Dependabot ignores `templ` and the `go-appkit` modules. Both
  move by hand through the stamp ritual (regenerate views, recompute the
  `vendorHash`, keep the preset tuple together); the bot's PR #2 for them was
  red by construction.
- 2026-12-03: the library audit series has a mechanical gate.
  `scripts/audit-series.py` (flake check `checks.<system>.audit-series`)
  asserts the report count, the provenance headers, that all 21 header
  scores equal the score re-derived from each report's inventory table, that
  the dashboard shows them, and that no verify block carries a
  display-replace typo. Clean on the current series; a tampered score, a
  typo and a missing header each turn it red.
- 2026-12-03: the living docs now describe what shipped in late November.
  README, AGENTS.md and CONTRIBUTING cover the three smoke scripts
  (`scripts/probe.sh`, `scripts/image-smoke.sh`, `scripts/systemd-smoke.sh`),
  the `image-push.yml` publish path (content-hash tag plus 12-character sha
  tag, built-in `GITHUB_TOKEN`) and the optional `buildflow precommit install`
  hook with its stash-conflict caveat. The docs-command inventory lists the
  new commands, which turned its flake check green again. ROADMAP drops the
  two owner questions that were decided (publish path, Go floor).
- 2026-12-03: the library audit series under `docs/review/libs/` got its
  markdown index (`README.md`, GitHub-renderable, every score re-derived from
  its inventory table) and a provenance header in all 21 reports (consumer
  HEAD, auditor). The dashboard's errata are applied in place and marked:
  the NoDashboard fix is the `health.WithVersion` stamp, not a floor bump;
  the core/cqrs pin refresh waits for the preset tag; the Method sentence
  counts 301 of 362 verify commands executed; severity labels are marked as
  editorial. Five `rg -rn` display-replace typos are corrected.
- 2026-12-03: `internal/api` gained the second canonical route shape: `POST
  /api/examples` decodes into a tagged request and validates through
  `httpx.ResultHandlerWithValidation` (400 with a classified code, no
  internals), and `GET /api/status` is wrapped in `httpx.Conditional` so a
  poller gets a 304 on `If-None-Match`. Tests cover both, the rendered error
  shape and the no-leak contract. The events skeleton comments now match the
  code (`New(ctx)`) and spell out the wiring, shutdown and retry posture; it
  has a lifecycle test under `-tags events` (75% coverage). README gained a
  "Service or web app?" routing table with adopter pointers.
- 2026-12-03: the untested scaffold has tests. `cmd/app` (three verbs
  registered, `serve` + `version` output), `internal/app` (config load,
  composition root, version fallback) and `views` (rendered page) are covered
  race-clean; statement coverage is now `cmd/app` 64.3%, `internal/app` 89.5%,
  `views` 82.1% (was 0% in all three). To make the root testable, `Serve` now
  delegates to `newService`, which assembles without binding a port. Plain
  `go build` binaries report the toolchain's VCS stamp instead of `dev`
  (`BuildVersion`); ldflags-stamped builds are unchanged.
- 2026-12-03: the no-Dockerfile posture is enforced, not merely un-generated.
  `.buildflow.yml` elevates BuildFlow's `no-dockerfile` step to a gate error
  (`error_rules: no-dockerfile: [prefer-nix-docker-image]`), so a planted
  Dockerfile fails the gate — proven in a throwaway clone (`buildflow -s
  no-dockerfile --format finding`, exit 69). Closes TODO row 8: the rule
  already existed upstream (trigger `**/Dockerfile`); only the escalation
  was missing.
- 2026-12-03: `.dockerignore` deleted as a leftover. TODO row 7 does not
  reproduce: BuildFlow's gitignore-upserter regenerates the file only when a
  Dockerfile exists, and none does — the committed copy was inert debris of
  the Dockerfile era. The AGENTS gotcha now says so; the original upstream
  question (why the `hasDockerfile` gate missed it on 2026-11-22) stays
  recorded in the status reports, nothing filed.
- 2026-12-03: TODO row 9 refuted — nothing to file upstream. `go version -m`
  on the `buildflow` and `golangci-lint` binaries shows both are compiled
  with go1.27.4, and BuildFlow pins 1.27.4 in its own flake, so the analyzer
  toolchain already satisfies the workspace floor 1.27.4. The row's premise
  (a go1.27.3-compiled binary) is stale; `GOTOOLCHAIN` in `.buildflow.yml`
  stays for the auto-derived fleet floor, not the binaries.
- 2026-11-26: generated templ code has one owner again, and that fixed the
  red `build-vet-test` job. Root cause (runs 45478490139, 45541569014, red
  since `a310619`): treefmt's goimports merges the two `import` lines templ
  emits, while CI's regen check compared against `gofmt` output, which does
  not merge, so the committed file and every regen disagreed. It was not a
  templ version difference: v0.3.1100, v0.3.1118 and the host's v0.3.1123
  all emit the same two-line shape (verified), which retires the 2026-11-25
  interim diagnosis (standardize on a go-installed v0.3.1118, skip
  templ-generate locally). Two changes. (1) `flake.nix` excludes
  `*_templ.go` from treefmt's gofumpt and goimports, so committed output IS
  generator output. (2) The generator is pinned by construction: `go.mod`
  declares `tool github.com/a-h/templ/cmd/templ`, so `go tool templ` runs
  the CLI at the module's own pin (v0.3.1100, the one the runtime uses),
  BuildFlow's templ-generate and templ-fmt steps detect the directive and
  switch to `go tool templ`, and CI's drift check is `go tool templ
  generate`, `git diff --exit-code views/`, plus a gofmt-clean assertion.
  18 fleet repos already pin templ this way. `vendorHash.nix` moved with
  the tool's indirect requires (`buildflow -s nix-hash-fix --fix`). README
  fixed on sight: `nix develop` ships neither templ nor treefmt.
- 2026-11-24 (Pareto plan, T-1.1-T-1.3): TODO row 1 (image boot-smoke) is
  closed. The image now boots: rootless podman (nixpkgs) loads it via the
  n2c-patched skopeo's `nix:` transport (stock nixpkgs skopeo rejects that
  transport, so `apps.app-image-load` alone is broken on this pin — fleet
  finding). `checks.<system>.image-smoke-archive` packages the image into an
  OCI layout daemonlessly in the build sandbox and asserts posture and the
  rev-identical version stamp; `scripts/image-smoke.sh` boots it, probes the
  endpoint matrix, asserts `/version` equals the git rev (drift fails
  loudly), SIGTERMs and greps the five drain phases. CI runs the same script
  against docker. Evidence 2026-11-24: full matrix 200, 404 path, five
  phases in `podman logs`; stamp drift proven to fail.
- 2026-11-24 (Pareto plan, T-17.1-T-17.2): TODO row 17 (mechanized dogfood
  probe) is closed. `scripts/probe.sh` boots a binary on a free port, gates
  the endpoint matrix behind a version-stamp assertion (mismatch fails:
  proven against a stale flake binary and a wrong expected rev), walks the
  healthz/readyz/startupz/health/api/status/root/404 matrix, drains on
  SIGTERM asserting the five phases, and adds the two historical failure
  modes as edge cases: a squatted port must boot-fail with the classified
  `[Infrastructure:server.listen_failed]`, and an in-flight request must
  produce `drain_wait`. Documented in CONTRIBUTING as the probe ritual.
- 2026-11-24 (Pareto plan, T-2.1-T-2.2): TODO row 2 (dogfood of the rename
  flow) is closed. A clean `git archive` copy was renamed exactly per the
  README: zero old module-path matches after the rewrite, `go mod tidy`,
  race suite green under `github.com/you/your-service`, boot probe green
  (7x200 + 404 + graceful drain), and the OCI image builds from the renamed
  flake (`packages.your-service-image`; the attr follows `pname`, and
  vendorHash is unchanged because the module graph is). One rename-docs gap
  fixed: the `cmd/app` doc comment carries a `<name>` placeholder the
  README's step-2 list omitted.
- 2026-11-24 (Pareto plan, T-16.1-T-16.2): TODO row 16 (docs-command smoke
  check) is closed. Every command the living docs name is inventoried
  (T-16.1) and classified: ten runnable commands execute under timeout in
  `scripts/docs-command-smoke.sh`, four container/registry/systemd commands
  carry documented skip reasons, mutating commands are proven present but
  not executed. The inventory half runs sandboxed as
  `checks.<system>.docs-command-smoke` (flake) and fails when a documented
  command disappears (proven). `go vet ./...` is now named in AGENTS' raw
  fallbacks — the smoke check caught it missing.
- 2026-11-24 (Pareto plan, T-23.1-T-23.3): TODO row 23 (upstream preset
  defects) is closed. Both defects re-verified against appkit origin/master
  `5897476` (`preset/` identical to the audit's HEAD), then reproduced at
  runtime: `APPKIT_SECURITY=strict` via env boots the standard profile
  (cross-origin request: 200 degraded vs 403 `ORIGIN_REJECTED` on the config
  path), and `NoDashboard: true` panics at `preset.New` when go-health
  >= v0.9 rides the graph (tuple-traced: v0.8.1 has no Version route; the
  template gets v0.10.0 from go-health-dashboard v0.13.3). Filed upstream as
  go-appkit issues #84 and #85 with the full evidence tables.
- 2026-11-24 (Pareto plan, T-31.1-T-31.3): TODO row 31 (formatter gate) is
  closed. One atomic `dprint fmt` pass over the 21 `docs/review/libs/*.md`
  audits, the 2026-11-23 fleet status report, and `AGENTS.md` (813 lines
  reflowed, zero alphanumeric content drift, verified per file against HEAD).
  The two reflow artifacts were repaired for the annotate gate: `go-sse.md`
  now quotes the go-get command inside the NOT-NOW tag (nested backticks
  never rendered as code and were unformattable), and `go-appkit.md` keeps
  the literal Go struct tag with the gate's `format:allow` opt-out. The full
  `buildflow --build-mode full` gate is green again (63 steps, 0 failed) —
  the first time since the audit corpus landed.
- 2026-11-24 (Pareto plan, T-4.1): TODO row 4 (CI execution evidence) is
  closed. Push `ebca772` ran as CI run 45375102476 with all three jobs green
  (build-vet-test, lint, nix-image); two earlier runs on 2026-11-23
  (45099511327, 45121169253) had already exercised the same three jobs after
  the 2026-11-22 `checks.<system>.container-structure` fix, so the row's
  "zero runs observed" evidence was stale when written. The Pareto plan's
  "never executed" sentence was corrected in the same pass.
- 2026-11-22 (docs-health audit): `buildflow --build-mode full` was run for
  the first time (the dev lane had masked it). Final runs report 0 failed
  (60 steps on the first run, 62 once optional steps joined; the count moves,
  the zero is the invariant). Advisory findings are env/tool noise: nixpkgs
  CVE feed, `go-humanize` availability, the self-referential
  `goTarballHash` hint. Coverage is honest rather than flattering:
  `internal/api` is at 100% of statements, while `cmd/app`, `internal/app` and
  `views` carry no tests at all.
- 2026-11-22 (docs-health audit): the doc set now covers every file the
  fleet expects. New `FEATURES.md` (29-row honest inventory, each row with
  code or probe evidence), new `ROADMAP.md` (long-term direction — this
  reverses the earlier "the template keeps no roadmap" decision, which had
  been pushing long-term fuel into a timestamped report), and new
  `docs/DOMAIN_LANGUAGE.md` (the archetype's vocabulary, with the bounded
  contexts: stamp, probe, gate, template, serve, status). `TODO_LIST.md` was
  rebuilt as an open-only ranked table; the old "Closed" section is gone
  because completed work belongs in this file. README's rename checklist was
  wrong: it listed only `cmd/ internal/ views/`, omitting `go.mod` and the
  `flake.nix` `ldflags` path, and said nothing about `pname` naming the image
  repository. It now carries the `grep -rl | xargs perl -pi` command and a
  proof step. The README repo map gained `docs/`, the doc set, `CONTRIBUTING.md`,
  `SECURITY.md`, `LICENSE`, and the `nix-image` CI job; the framework-surface
  list now names the dashboard at `/health` and the SSE hub at `/events`.
  AGENTS.md gained a docs map, the rename-coverage contract, the
  absolute-`dprint.json` gotcha, the `.dockerignore` artifact note, the
  `docs-gates run .` command, the ruling that posture-only changes do NOT bump
  the version stamp (so `Generated` still reads 2026-11-21), and the
  auto-commit daemon note. The 2026-11-22 status report's 50 §f items were
  harvested: each one is now a TODO row, a ROADMAP theme, a CHANGELOG entry,
  or an explicit not-do/non-goal, and the report itself stays untouched.
- 2026-11-22: `goTarballHash` moved out of `flake.nix` into
  `goTarballHash.nix` (a `nix-checker` finding). A Go floor bump is now a
  version line plus a hash file, matching the `vendorHash.nix` shape, and
  `nix-update`-style tooling can read the hash without parsing the flake.
- 2026-11-22: removed the Dockerfile — OCI images build from the flake
  (go-standard `container` option, nix2container). Same posture, no daemon:
  non-root `65532:65532`, `/bin/app serve`, `8080/tcp`, cacert included,
  content-hash tag. Outputs: `app-image`, `app-image-load`/`app-image-push`,
  `checks.container-structure`. The version stamp moved from the Docker
  build arg into the flake's `ldflags` (`internal/app.Version`).
- 2026-11-22 (verification loop closed): Nix-built binary dogfood probe
  passed (boot, `/healthz`, `/api/status`, `/version` reporting the git rev,
  full five-phase SIGTERM drain); `.#app-image` proven bit-reproducible;
  image posture verified in the image JSON (user, ports, cacert env,
  entrypoint). `flake.lock` duplicate `flake-parts` pin deduped via
  `follows`. README gained image verify commands and the `APP_ADDR` vs
  `ExposedPorts` footgun note; AGENTS.md gained buildflow-first commands,
  systemd-vs-container deploy paths, and templ/treefmt gotchas.

- 2026-11-26 (backlog correction): TODO rows 12, 13 and 18 were already done
  but still listed. All three landed in `dc563f2` on 2026-11-24 (the gitleaks
  PATH fix in `689780f`) and are exercised by CI run 45809437610: the
  `secrets` job scans the full history with gitleaks (87 commits, no leaks),
  the `lint` job restores the cached golangci-lint v2.15.0 binary, and
  `build-vet-test` compiles and vets the `events` tag and runs the templ
  drift check (reworked in `7ff6c8e` to the byte-exact `go tool templ`
  form). The rows leave TODO_LIST with this entry.

- 2026-11-27 (TODO row 19): the systemd deploy path stopped being a doc
  claim. `scripts/systemd-smoke.sh` booted the Nix-built binary as a
  transient `Type=notify` unit under the user's systemd manager (no root,
  systemd 262) and asserted the sd_notify contract end to end: two control
  units failed as designed (no `READY=1` gave `Result=timeout`, alive but
  silent gave `Result=watchdog`), then the app unit's `READY=1`, four
  `WATCHDOG=1` receipts at 1.50 s gaps across two watchdog intervals and
  `STOPPING=1` 5.00 s before a clean exit were all logged by the manager,
  the endpoint matrix answered with the commit's stamp, and all five drain
  phases reached the journal on `systemctl stop`. A wrong expected stamp
  exited 1 with a FAIL line. The shipped `systemd/app.service` itself was
  still not booted as a system unit.
- 2026-11-27 (TODO row 5): the image publish path is wired and proven.
  `.github/workflows/image-push.yml` logs in with the built-in
  `GITHUB_TOKEN` (`packages: write`, no secret configured), pushes through
  the module's own `nix run .#app-image-push` under the reproducible
  content-hash tag, and adds the commit's short sha as a second tag. It is
  explicit by design (a `v*` tag or a manual dispatch), so the template's
  placeholder image is not republished on every push. Proof: dispatch run
  45918411494 pushed `ghcr.io/larsartmann/app:7ni89vl8q0jiq361ng90ww8njmxmi5f0`
  and `ghcr.io/larsartmann/app:7b7f6f8913be`. Not verified: an anonymous
  pull of that tag (the dev machine could not resolve `ghcr.io` at the
  time), so the package visibility is unknown.
- 2026-11-27 (TODO row 6): the Go floor stays patch-pinned (`go 1.27.4`)
  and BuildFlow is told so through
  `tool_options.go-version-auto-configure.respect_patch_floor` in
  `.buildflow.yml`. The `go-directive-patch-form` warning is gone, and the
  first `buildflow --fix` after the change ended exit 0 (the race filed as
  BuildFlow #124 is narrower with the option but still open). A later pair
  of commits (`134478f`, reverted in `20f2456` on 2026-11-28) shows the
  major.minor form being tried and rolled back again.
- 2026-11-27 (TODO row 10): `dprint.json` now pins its four plugins by
  remote URL, byte for byte the default BuildFlow generates on a machine
  without its plugin bundle, so a fresh clone formats on any machine. The
  premise of the row was wrong: BuildFlow generates `dprint.json` only when
  the file is absent and never rewrites an existing one (source plus a live
  test against `ff4aaa4`), so the committed form is stable.
- 2026-11-27 (TODO row 20): both BuildFlow issues are filed with doctor and
  erraudit evidence: #125 (`buildflow doctor` fails tool checks for stacks a
  Go-only repo does not contain, 28 of them) and #126 (erraudit's
  `stdlib_constructor` reports "project enforces samber/oops" in repos
  without oops). The CLI wording the row originally complained about no
  longer exists in the embedded lane.
- 2026-11-27 (TODO row 21, first half): `buildflow --fix` exiting 69 on a
  clean tree is explained and filed. A 10 ms md5 watcher showed
  `go-mod-normalize` rewriting the live `go.mod` to `go 1.27` for about
  120 ms to probe a downgrade before restoring it; `go-generate` and
  `govalid-generate` read the file inside that window and failed with
  "updates to go.mod needed". And `nix-hash-fix` force-rebuilt the Go
  toolchain tarball after every dependency change because the lock-drift
  heuristic pairs any hash attribute containing `go` with `go.sum`. Filed
  as BuildFlow #124 and #123 with source quotes at `7aff44cc3`. The four
  issue drafts passed the voice checker and live in `docs/drafts/`.
- 2026-11-27: `scripts/probe.sh` no longer hangs on a machine without
  python3. Its bind-failure case used a python squatter; when python3 was
  missing the second boot simply served forever. The binary itself now
  holds the port and the second boot is bounded by `timeout`. Proven with a
  PATH that has no python3: the full probe is clean in 16 s and a wrong
  expected stamp fails with exit 1. `shellcheck` is clean for all three
  scripts (`SC2164`, `SC2034` and `SC2329` fixed) and `flake.nix` uses
  `stdenv.hostPlatform.isLinux`, so the deprecation warning is gone.
- 2026-11-27: the pre-commit hook question (TODO row 14) has its answer,
  not yet its paragraph: in a scratch clone `buildflow precommit install`
  refused a commit with a badly formatted staged file. The hook is
  recommended, not required; CI and the dev gate stay the merge bar.

### Fixed

- 2026-11-26: CI red since `a310619` (runs 45478490139, 45541569014,
  45757856115), one cause per job. (1) `build-vet-test`, templ drift: the
  generator-ownership change above. (2) `nix-image`: `docker load` on a
  tarred OCI layout prints `Loaded image:
  app:latest` but never applies the tag, so the run fell through to a pull
  (`pull access denied for app`). `scripts/image-smoke.sh` now converts a
  layout to a docker archive when the runtime is docker (stock skopeo, via
  `nix shell nixpkgs#skopeo` when it is not on PATH; podman tags a layout
  itself and keeps the tar path) and asks the runtime to resolve the loaded
  ref before running it, so an untagged load fails with that diagnosis.
  CI runs `nix shell nixpkgs#skopeo -c bash scripts/image-smoke.sh
  result/layout "$GITHUB_SHA"`. Proven locally on every branch: podman +
  layout, podman + docker archive, the docker branch through podman's
  docker-compatible CLI, the untagged-load guard (stub runtime), the
  missing-skopeo message. The check itself cannot emit the docker archive:
  skopeo's `docker-archive:` destination hard-codes `/var/tmp` for its temp
  layer and ignores `CONTAINERS_IMAGE_TMP` (reproduced in-sandbox). README's
  manual docker path fixed too: its `skopeo copy … docker-archive:/tmp/app.tar`
  loaded an untagged image, so the `docker run app:latest` after it could
  never work; it now names the ref. Green since `7ff6c8e`: CI run 45809437610
  passed all five jobs, the first run in which the image boots in CI on real
  docker (`image app:latest`, rev-identical `/version`, five drain phases,
  `PASS image-smoke`).
- 2026-11-22 (docs-health audit): the `nix-image` CI job ran
  `nix build .#checks.container-structure`, which does not resolve — `checks`
  is a per-system attrset and the `.#name` shorthand only reaches
  `packages`/`apps`. It is now `.#checks.x86_64-linux.container-structure`,
  and every doc that named the bare attr says `checks.<system>` instead.
  Verified locally: the check builds and passes under that path.
- 2026-11-22 (docs-health audit): `SECURITY.md` claimed "Automated security
  scanning runs in CI" while `ci.yml` carries no scanner. The claim is gone
  and the gap is now TODO_LIST row 12 (gitleaks step). `.config/metadata.yaml`
  `updated_at` bumped to the last change date.

### Added

- 2026-11-22: `nix-image` CI job (builds `.#app-image` +
  `.#checks.container-structure` on every push/PR) and the fleet-standard
  proprietary LICENSE file.
- Initial scaffold from go-service-template (generated 2026-11-21): cmdguard
  `serve` CLI, preset spine, httpx example route, templ page, cqrs stub
  (`-tags events`), flake/BuildFlow/CI/systemd posture.

### Dogfood probe (2026-11-21, recorded friction)

One real app scaffolded from THIS commit: build green, booted, probed
(`/healthz` JSON, `/api/status`, templ `/` page, pretty 404), SIGTERM
graceful-stop with the full five-phase drain lines, exit clean. Friction
found and already absorbed: the first `go get` picks the LATEST templ, which
collides with the pre-1100-generated dashboard/templ-components the preset
spine pins — the committed go.mod carries the ALIGNED pairing (templ
v0.3.1100 + templ-components v1.27.2 + go-health-dashboard v0.13.3), so
consumers never see it; regenerate views only with a v0.3.1100 templ binary
(generator and runtime move in lockstep). Second note: `:8080` was occupied
by an unrelated dev server during the probe — `APP_ADDR` env (config module)
made that a non-event; the config seam earned its keep on day one.

