# TODO List

> Short-term, actionable, bounded work for go-service-template. Open items
> only — completed work is recorded in [CHANGELOG.md](CHANGELOG.md) and git
> history, never kept here as a "Closed" section.
>
> Long-term direction lives in [ROADMAP.md](ROADMAP.md); what already works is
> in [FEATURES.md](FEATURES.md). The current work order is
> [the Pareto plan](docs/planning/2026-11-24_09-05_fleet-hardening-pareto-plan.md).
>
> **Last sweep:** 2026-12-03 · Crush (status report pass) · basis: the
> 2026-11-26/27 execution on top of the 2026-11-24 planning pass (rows 5, 6,
> 10, 19 and 20 closed; rows 14 and 21 re-scoped; rows 32-34 added). The
> 2026-11-24 pass had mapped rows 1-31 into the plan unchanged.

## Status legend

| Status      | Meaning                                                       |
| ----------- | ------------------------------------------------------------- |
| TODO        | Not started. Needs doing.                                     |
| IN_PROGRESS | Actively being worked on.                                     |
| BLOCKED     | Cannot proceed: external dependency, push, or owner decision. |

## Open items

Impact and effort are S/M/L. Evidence is the file/line or the command that
proves the item is still open — every row was checked this sweep.

| ID | Task                                                                                                                                                                                                                                                                   | Status | Impact | Effort | Evidence                                                                                                                                                                                                                                                   |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ------ | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 3  | Verify `nix flake check` BUILDS on a darwin host — eval is already proven cross-platform, and the container outputs must not appear there.                                                                                                                             | TODO   | High   | S      | Eval verified this sweep: `.#packages.aarch64-darwin` = `app default` and `.#checks.aarch64-darwin` = `build format treefmt vendor-hash` (no image, no container-structure), so the Linux-only guard holds. Remaining gap is an actual build on macOS. §f7 |
| 11 | Write the ADR "OCI images from Nix, no Dockerfile" (decision, rejected alternatives, what would reopen it) under `docs/decisions/`.                                                                                                                                    | TODO   | Low    | S      | The decision lives only in CHANGELOG prose and a status report today. §f49                                                                                                                                                                                 |
| 14 | Pre-commit hook for fresh clones: the decision is made (recommended, not required: `buildflow precommit install` runs the fast lane on staged files and blocks a failing commit, while CI and the dev gate stay the merge bar); write it into CONTRIBUTING and README. | TODO   | Low    | S      | Scratch-clone proof 2026-11-27: a badly formatted staged file was refused; on a loaded machine the lane can fail with `environment_starvation` and refuse the commit until a rerun.                                                                        |

| 21 | Small verification debts, one command each: triage the 1.1 GB buildflow state DB (VACUUM ran, size unchanged); probe `APP_LOG_LEVEL`; exercise `buildflow upgrade`; export GITHUB_TOKEN for lychee private links; one `--profile-io` run for the io-history-ratchet WARN; decide whether the FlakeHub auth annotation on the nix-image job is noise (advisory, observed on every CI run since 2026-11-24) and record the verdict; confirm the published image is pullable (the anonymous `skopeo inspect` failed on DNS from the dev machine on 2026-11-27). | TODO | Low | S | `nix-hash-fix` is isolated, its verdict is BuildFlow issues 123 and 124; the remaining debts come from `buildflow doctor` plus the gate logs of the 2026-11-23 tooling session and the 2026-11-27 publish proof. |
| 22 | Appkit refresh ritual — wait for the staged preset train, then stamp the whole tuple in one ritual. BLOCKED until `preset/v0.1.2` tags: `preset/go.mod` at appkit HEAD already requires core v0.13.0 + security v0.3.0, so hand-bumping core or cqrs earlier would split the tuple; README.md:136-137 forbids hand-edits between stamps. When it tags: preset + core v0.13.0 + cqrs v0.10.0 + security pins, the AGENTS stamp table, the dogfood probe. | BLOCKED | High | S | `docs/review/libs/go-appkit.md:88` ("Cheapest correct move: wait for the staged preset tag and stamp the whole tuple in one ritual"); `README.md:136-137`; corrected in `docs/status/2026-11-23_20-13_fleet-library-utilization-audit-status.md` §d4 (this row first said "bump now", inverted from the report). |
| 24 | Upstream preset passthroughs (one Config field each, unblock multiple audit findings): `HealthOptions []health.Option` (WithVersion one-liner + WithCriticalServices reachability), `DashboardOptions` (WithEmbeddedDatastarSDK kills the jsdelivr/Play-CDN dependency, WithCSSPath), realtime `HubOptions` (Last-Event-ID replay for env-flag adopters), SSE-vs-WriteTimeout NoTimeout application or grammar-doc pairing (the WithVersion one-liner is also the row 23b boot-panic fix). | TODO | High | M | `docs/review/libs/index.html` findings 3/5/8; go-health.md, go-health-dashboard.md, go-sse.md gap sections. All cite preset file:line. |
| 25.2 | Add a `cmdguard describe`-contract test for the CLI (machine-readable contract of the three verbs), if cmdguard v5 ships a describe surface; otherwise purge this row. | TODO | Low | S | Deferred from row 25 (closed 2026-12-03); verify the API exists in the cmdguard skill before writing. |
| 26.1 | Annotate the four cqrs-htmx.md status cells and go-retry.md's Scoring reconciliation paragraph (15/13 vs 16/14) in place, as errata; done so far only for index.html and the headers. | TODO | Low | S | Noticed 2026-11-26; listed in `docs/review/libs/README.md`. |
| 27 | Mechanize the series gates as committed scripts; wire them as the flake check `checks.audit-series`: score reconciliation (inventory to score), index derivation from report headers, citation sweep over the ~1,116 `path:line` tokens (existence + line range, cross-repo qualified), a verify-block lint for display-replace flags, H1 and front-matter conformance. | TODO | High | M | This pass found 1 non-conforming report and 5 typos by hand; no script exists. `docs/status/2026-11-23_20-13_fleet-library-utilization-audit-status.md` §e4. |
| 28 | Independent QC of the 21 reports: read-only subagents re-verify at least 10 citations per report, recount scores, replay verify blocks; then a cross-report contradiction pass (e.g. view.templ line ranges 125-134 vs 125-141) and a full orchestrator read-through (none of the 21 reports was read end-to-end by the orchestrator). | TODO | High | M | `docs/status/2026-11-23_20-13_fleet-library-utilization-audit-status.md` §b2, §d1. |
| 29.1 | Series remainder: show the applicable-row count beside every score in the report headers (go-retry 75 rests on 2 rows); normalize the 4 H1 variants; add a flip trigger to every absent or NOT-NOW verdict; DOMAIN_LANGUAGE entries (utilization audit, adoption score, TEMPLATE-DIRECT/PRESET-MEDIATED/GRAPH-ONLY/ABSENT, routing tags, refresh train); in-repo screenshot of index.html. The markdown index `docs/review/libs/README.md` shipped 2026-12-03. | TODO | Medium | S | `docs/status/2026-11-23_20-13_fleet-library-utilization-audit-status.md` §b8-§b9; H1 variants listed in §d6. |
| 30 | (repo: go-appkit, go-health, go-health-dashboard, templ-components, go-sse, go-datastar, go-cqrs-lite, cmdguard, go-error-family, samber-do-auditlog, go-output, go-retry, go-daemon, go-business-rules, go-credentials-store, go-filewatcher, cqrs-htmx) Upstream intake: land the LIB-UPSTREAM and PRESET-UPSTREAM findings in their owning repos (issue or TODO row, per the owner's intake answer; verify-before-filing first; rows 23/24 are the go-appkit slice). The audit exists for collective improvement; today the findings live only in this template's docs. | TODO | High | L | `docs/review/libs/*.md` gap sections (routing tags); `docs/status/2026-11-23_20-13_fleet-library-utilization-audit-status.md` §c1. |
| 32 | Living-docs integration of the 2026-11-26/27 changes: rebuild FEATURES.md (the CI rows still say DISABLED with zero runs and the OCI image row says never booted; add rows for the image smoke, the systemd smoke, the publish workflow and the templ generator pin), write the systemd smoke, the image-push workflow and the pre-commit recommendation into README, AGENTS.md and CONTRIBUTING.md, and add `scripts/systemd-smoke.sh` to the docs-command inventory once it is documented. | TODO | High | S | `FEATURES.md:66` and `FEATURES.md:80-83`; commits `a2f1f72`, `10e5447`, `7b7f6f8` carry no doc updates. |
| 33 | (repo: go-nix-helpers) treefmt's goimports rewrites generated `*_templ.go` (it merges templ's two import lines) while `checks.templ-freshness` diffs raw generator output, so a repo enabling both can satisfy neither. The consumer excludes the files per repo (`treefmt.programs` in `flake.nix`); the module should do it by default. Verify at the module's HEAD, then file. | TODO | Medium | S | treefmt check log 2026-11-26 (`formatted 10 files (1 changed)` on `views/hello_templ.go`); `flake.nix` treefmt block; `modules/go-standard.nix` in go-nix-helpers (templ-freshness uses `cmp -s`). |
| 34 | (repo: containers/image) `skopeo copy ... docker-archive:` stages its temp layer at a hard-coded `/var/tmp` and ignores `CONTAINERS_IMAGE_TMP`, so a Nix build sandbox cannot emit a docker archive (`creating temporary on-disk layer: open /var/tmp/container_images_stream-blob...`). External project: draft only, file after the owner's review. | BLOCKED | Low | S | In-sandbox reproduction 2026-11-26 with skopeo 1.25.1, both `nix:` and `oci:` sources; the `oci:` destination works with the variable set. |

## Not in this list

- **Long-term direction** (multi-arch images, signing, SBOM, publish automation,
  the deploy-story ADR set, fleet census, prepared-source migration): see
  [ROADMAP.md](ROADMAP.md).
- **Closed this sweep** (evidence in [CHANGELOG.md](CHANGELOG.md)):
  LICENSE/README/CONTRIBUTING/editorconfig/gitattributes gaps, flake.lock
  dedupe, image reproducibility + posture, version-stamp end-to-end, the
  `nix-image` CI job (attribute path corrected), `APP_ADDR`-vs-`ExposedPorts`
  documentation, dependabot ecosystem coverage, erraudit findings (0
  violations; samber/oops is not a dependency), the full-mode gate (60/60;
  `internal/api` at 100% statement coverage), `goTarballHash` extraction, and
  the docs-gates annotate repair.
