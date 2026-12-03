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

| ID | Task                                                                                                                                       | Status | Impact | Effort | Evidence                                                                                                                                                                                                                                                   |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------ | ------ | ------ | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 3  | Verify `nix flake check` BUILDS on a darwin host — eval is already proven cross-platform, and the container outputs must not appear there. | TODO   | High   | S      | Eval verified this sweep: `.#packages.aarch64-darwin` = `app default` and `.#checks.aarch64-darwin` = `build format treefmt vendor-hash` (no image, no container-structure), so the Linux-only guard holds. Remaining gap is an actual build on macOS. §f7 |

| 21 | Small verification debts. Verified 2026-12-03: an invalid `APP_LOG_LEVEL` is rejected at `preset.New` before the listener binds (`[rejection:log.level_invalid]`, not fail-fast at `config.Load`); the FlakeHub annotation on `nix-image` is noise (the cache disables itself for a missing `id-token: write` permission and magic-nix-cache serves the job; verdict: ignore). Remaining: lychee is not installed (doctor error); one `--profile-io` run for the io-history-ratchet WARN; the 1.24 GB buildflow state DB (VACUUM ran, size unchanged); `buildflow upgrade` when the binary-freshness warning matters; confirm `ghcr.io/larsartmann/app` is pullable (needs a `read:packages` token; the 2026-11-27 push run succeeded). | TODO | Low | S | `buildflow doctor` findings `env/binary-freshness`, `system/io-history-ratchet`, `system/db-size`, lychee. |
| 22 | Appkit refresh ritual — wait for the staged preset train, then stamp the whole tuple in one ritual. BLOCKED until `preset/v0.1.2` tags: `preset/go.mod` at appkit HEAD already requires core v0.13.0 + security v0.3.0, so hand-bumping core or cqrs earlier would split the tuple; README.md:136-137 forbids hand-edits between stamps. When it tags: preset + core v0.13.0 + cqrs v0.10.0 + security pins, the AGENTS stamp table, the dogfood probe. | BLOCKED | High | S | `docs/review/libs/go-appkit.md:88` ("Cheapest correct move: wait for the staged preset tag and stamp the whole tuple in one ritual"); `README.md:136-137`; corrected in `docs/status/2026-11-23_20-13_fleet-library-utilization-audit-status.md` §d4 (this row first said "bump now", inverted from the report). Dependabot PR #2 (templ v0.3.1118, appkit v0.13.1, cqrs v0.10.0) is red by construction, run 47150178481: the templ regen drift check fails (generated `views/*_templ.go` must be regenerated) and `nix-image` fails on the stale `vendorHash` (go-modules FOD hash mismatch); Dependabot cannot do either. When the preset tags, take the bump by hand: `go get` the tuple, `go tool templ generate`, `buildflow -s nix-hash-fix --fix`, the dogfood probe, then close #2. |
| 29.1 | Series remainder: show the applicable-row count beside every score in the report headers (go-retry 75 rests on 2 rows); normalize the 4 H1 variants; add a flip trigger to every absent or NOT-NOW verdict; DOMAIN_LANGUAGE entries (utilization audit, adoption score, TEMPLATE-DIRECT/PRESET-MEDIATED/GRAPH-ONLY/ABSENT, routing tags, refresh train); in-repo screenshot of index.html. The markdown index `docs/review/libs/README.md` shipped 2026-12-03. | TODO | Medium | S | `docs/status/2026-11-23_20-13_fleet-library-utilization-audit-status.md` §b8-§b9; H1 variants listed in §d6. |
| 30 | (repo: go-appkit, go-health-dashboard, templ-components, go-sse, go-error-family, go-output, go-retry, go-cqrs-lite, go-business-rules, go-credentials-store, go-filewatcher, cmdguard) Upstream intake, remainder: filed 2026-12-03 = go-appkit #108/#109, templ-components #106, go-health-dashboard #40, go-daemon #12, go-business-rules #25, go-output #36, go-sse #19, go-nix-helpers #12 (row 33). Remaining `open` rows of `docs/review/UPSTREAM_INTAKE.md`: the go-appkit medium/low rows, the low-severity hygiene rows in the other repos, go-error-family (tracked as #15, behavior fix undecided). Each verified at its owning repo's HEAD before filing. | TODO | High | L | `docs/review/UPSTREAM_INTAKE.md`; go-appkit issues #108, #109 (2026-12-03). |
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
