# Changelog

All notable changes to this project are documented in this file.

## [0.1.0] — 2026-12-29

First working release: the fleet-wide star dashboard.

### Added

- The census: a bounded-concurrent GitHub sweep of one owner's public
  repositories (forks dropped) and their stargazers with star timestamps,
  served behind a TTL with a refresh budget (`internal/stars`).
- The dashboard: stat tiles, the newest 100 star events, the per-repository
  rollup, the sweep-again affordance, the token hint, and the
  sweep-failure-with-last-good-census contract (`views/`).
- The JSON surface: `GET /api/stars` (ETag-cached) and
  `POST /api/sweeps` (`internal/api`).
- The dependency decision record (`STACK.md`), the domain vocabulary
  (`docs/DOMAIN_LANGUAGE.md`), and the app's agent notes (`AGENTS.md`).

### Scaffolded

- From [go-service-template](https://github.com/LarsArtmann/go-service-template)
  (go-appkit preset spine v0.2.0, cmdguard v5.1.0, templ v0.3.1118):
  module path, names, brand, and nix outputs renamed end to end; the
  archetype's rename proofs (zero old-path matches, race suite, flake
  check) all green under the new identity.
- Foundation decisions recorded per the stack-selection skill: go-appkit
  preset (fleet default), appshell + templ-components, go-github-kit v0.3.3
  over google/go-github/v69, deliberately-excluded rows for CQRS,
  persistence, and charting.
- The template-era docs corpus (status reports, drafts, planning scratch)
  was removed with the scaffold: it is the archetype repo's own history,
  and a renamed adopter starts a clean corpus (docs-gates freshness,
  cadence, and annotate all green over the clean corpus).
- `scripts/probe.sh` clean against the flake-built binary: the endpoint
  matrix, brand routes, drain phases, bind-failure classification, and the
  in-flight drain wait all pass (`nix flake check` all-green besides).
