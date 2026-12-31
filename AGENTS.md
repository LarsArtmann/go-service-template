# Agent Notes

Production posture: go-appkit preset spine + cmdguard CLI. Module truth lives
in the appkit READMEs (this repo contains no framework code).

## Docs map — each doc owns one thing

| File                      | Owns                                                                                      |
| ------------------------- | ----------------------------------------------------------------------------------------- |
| `README.md`               | Why the archetype exists, install, rename, the brand, how to verify                       |
| `FEATURES.md`             | What ships, with honest per-feature status + evidence                                     |
| `TODO_LIST.md`            | Open bounded work only (never completed items)                                            |
| `ROADMAP.md`              | Long-term direction and raw ideas, not tasks                                              |
| `CHANGELOG.md`            | Dated history of what changed                                                             |
| `docs/DOMAIN_LANGUAGE.md` | The archetype's vocabulary (verify terms against code)                                    |
| `docs/status/`            | Timestamped reports — annotate, never rewrite                                             |
| `docs/decisions/`         | Architecture decision records: decision, alternatives, reopen conditions                  |
| `docs/review/libs/`       | Fleet library audits — 21 per-lib .md + index.html (snapshot semantics, like docs/status) |

Doctrine: a completed TODO leaves `TODO_LIST.md` for `CHANGELOG.md`; a fact
lives in exactly one doc; `docs-gates run .` is the gate over all of it.

## Version stamp (drift control — bump via the ritual, not by hand)

| Component                   | Value                                                                                                                                                                                  |
| --------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Template source             | github.com/LarsArtmann/go-service-template                                                                                                                                             |
| Generated                   | 2026-12-03                                                                                                                                                                             |
| go-appkit preset            | v0.2.0 (core v0.14.0, httpx v0.3.0, cqrs v0.11.0, config v0.1.2, appshell v0.1.1, otel v0.4.1, realtime v0.2.1, security v0.3.1)                                                       |
| cmdguard                    | v5.1.0                                                                                                                                                                                 |
| templ (runtime + generator) | v0.3.1118 (templ-components v1.28.0 + go-health-dashboard v0.15.0; cmdguard v5.1.0 requires ≥ v0.3.1100); the generator is pinned to the same version by the `go.mod` `tool` directive |
| Go floor                    | 1.27.5 (three pins move together: `go.mod`, `.buildflow.yml` `GOTOOLCHAIN`, `flake.nix` `goTarballVersion` + `goTarballHash.nix`)                                                      |

Refresh ritual: every preset/core-touching appkit train bumps this stamp and
re-runs the dogfood probe (build, boot, `/healthz` + `/api/status` probe,
SIGTERM graceful-stop). An appkit adopter refreshing from the template
re-clones rather than merging — the template is a starting point, not a
shared module.

**Posture-only changes do NOT bump this stamp** (docs, CI, flake
packaging): the ritual exists to make dependency drift loud, not to
date-stamp every commit. The 2026-12-07 thirteen-tag wave that stamped the
whole tuple is CHANGELOG history; `nix build .#app` plus the dogfood probe
are the proof after every bump.

## Fleet library audits (2026-11-23)

`docs/review/libs/` holds 21 library-utilization audits (`index.html` is
the dashboard, `README.md` the markdown index). Verdicts to not re-litigate:
the composition root is canonical, the default binary carries zero
event-sourcing weight, and five libs are correctly ABSENT (business-rules,
filewatcher, daemon, credentials-store, cqrs-htmx, which composes ON TOP
of the preset via `setup.RunWithAppkit`). The "not to the max" items are
UPSTREAM and listed in `docs/review/UPSTREAM_INTAKE.md`: go-appkit
[#84](https://github.com/LarsArtmann/go-appkit/issues/84) and
[#85](https://github.com/LarsArtmann/go-appkit/issues/85) are closed;
the open ones are TODO_LIST rows 22 and 30. Re-review trigger: the
next appkit preset train or a preset/dashboard release.

- **Re-running the audit:** follow the library-deep-dive skill's Fleet Runs
  runbook (read the skill to the end): concurrency 3, sequential dispatch,
  a QC subagent per report, a citation sweep, orchestrator re-derives every
  number. The 2026-11-23 run skipped it and paid
  (`docs/status/2026-11-23_20-13_fleet-library-utilization-audit-status.md`).
- **The series has a gate:** `scripts/audit-series.py` = flake check
  `checks.<system>.audit-series` (21 reports, headers, every score
  re-derived from its own table, dashboard agreement, verify-block lint).
  Reports are snapshots: a failing score needs an errata note, never a
  silent rewrite; stale in-repo `path:line` citations are notes only.

## Build & verify

```bash
buildflow --build-mode dev     # local gate: build, race tests, nix, docs-gates, formatters; golangci-lint is warn-only (CI's lint job gates)
buildflow doctor               # environment/binary triage
docs-gates run .               # the docs battery alone (freshness, audit-all, annotate, routing, cadence)
nix build .#app-image          # OCI image (packages shorthand)
nix build .#checks.<system>.container-structure  # posture gate (per-system attrset)
# CI's nix-checks job builds every checks.x86_64-linux.* by name from the flake: a new check is gated with no CI edit
# raw fallbacks (what the gate wraps):
go build ./...
go vet ./...
go test ./... -race -count=1
go build -tags events ./... && go vet -tags events ./... && go test -tags events ./... -race -count=1  # CI-only leg: dev mode never runs the events tag
go tool templ generate && go tool goimports -w views/*_templ.go   # regenerate committed views: the pinned generator, then the pinned normalizer (CI gates drift with `git diff --exit-code views/` + gofmt)
golangci-lint run ./...        # the gating lint; config copied from the appkit fleet standard (BuildFlow's dev step reports findings as warnings only)
nix build                      # vendorHash.nix + goTarballHash.nix are filled; a floor bump prints the new hash
nix run .#logo                 # regenerate the committed brand files from scripts/logo.py (-- --check compares; logo-drift is the flake check)
scripts/probe.sh result/bin/app          # dogfood probe: endpoint matrix, exact stamp, drain phases, edge cases
scripts/image-smoke.sh result/layout     # boot the OCI image (podman or docker) and probe it
scripts/systemd-smoke.sh                # transient systemd unit: READY, watchdog, STOPPING, drain
scripts/docs-command-smoke.sh            # every documented command is classified (also a flake check)
python3 scripts/audit-series.py          # the library audit series is internally consistent (also a flake check)
python3 scripts/ci-nix-out-links.py      # no CI step reads a `nix build` link that a later build re-points (also a flake check)
```

## Image smoke ritual (proven 2026-11-24 on podman, 2026-11-26 on docker)

No container daemon runs on the dev machine. `nix build
.#checks.<system>.image-smoke-archive` emits an OCI layout and
`scripts/image-smoke.sh <layout>` loads it (rootless podman via `nix shell
nixpkgs#podman` here: subuid/subgid `lars:100000:65536`, storage
`~/.local/share/containers`; docker on the runner), boots on a free port,
asserts the endpoint matrix and a rev-identical `/version`, SIGTERMs and
greps the five drain phases from the logs. A layout, never a docker
archive: skopeo's `docker-archive:` destination ignores
`CONTAINERS_IMAGE_TMP` (that check's comment in `flake.nix`). podman tags
a tarred layout itself, docker does not, so under docker the script
converts it first (`nix shell nixpkgs#skopeo`) and resolves the ref before
running. `nix run .#app-image-load` (straight to a daemon) is unproven: it
fails against podman's docker-API socket (`writing blob: io: read/write on
closed pipe`, 2026-11-26) and has never met a real dockerd. Result on
both runtimes: all endpoints 200, exact stamp, 404, five drain phases.

## OCI image (no Dockerfile, by policy)

Decision, asserted posture and reopen conditions: ADR 0001 in
`docs/decisions/`. Outputs (Linux only): `packages.app-image`,
`apps.app-image-load`, `apps.app-image-push` (skopeo to
`ghcr.io/larsartmann/app`), `checks.<system>.container-structure`.

**systemd vs container deploy paths.** `systemd/app.service` (`Type=notify` +
watchdog) pairs with the preset's sd_notify spine for bare-metal/systemd
hosts; its sibling `systemd/app-user.service` is the same contract for the
systemd USER manager (no `User=`/`DynamicUser=` — a user manager refuses
them, `WantedBy=default.target`), user-verified by the
`checks.<system>.systemd-unit-verify` flake check (the system unit has no
sandbox gate: system-scope verify mkdirs `/run`, absent in the build
sandbox; proven host-side on systemd 262). Inside the OCI container
there is no systemd — the preset detects the missing `NOTIFY_SOCKET` and the
sd_notify calls degrade to no-ops, so the same binary runs in both without
flags. Pick one path per deploy target; they are not layered.
`scripts/systemd-smoke.sh` proves the notify contract (READY before the
first request, watchdog pings, STOPPING, five drain phases) as a transient
user unit; neither shipped unit file has ever booted as an installed unit
(the system unit needs root, the user unit an adopter install).

**Publishing.** `.github/workflows/image-push.yml` runs on a `v*` tag or on
`gh workflow run image-push.yml`, never on a plain push: `nix run
.#app-image-push` (content-hash tag) plus the 12-character commit sha as a
second tag, through the built-in `GITHUB_TOKEN`. The public package
`ghcr.io/larsartmann/app` was pulled back anonymously on 2026-12-03 and
passed `scripts/image-smoke.sh`. The `v*` trigger has never fired (the repo
has no tags); only the manual dispatch has been observed.

## Gotchas

- **The rename is not confined to Go files.** `go.mod`, the `flake.nix`
  `ldflags -X` path, `pname`, `command` (the binary), the repository
  identity (advisory URL, contributor title, image repository) and the
  single-token `Name` (the CLI root verb is its first word) carry it;
  README "Start" numbers every rewrite with its proof.
- `scripts/adopter-smoke.sh` replays README "Start" on a throwaway clone after every scaffold change. It is the archetype's own tool: step 8 (`--uninstall`) removes it with its inventory row and every doc mention.
- **`origin` is reserved for the adopter.** "Start" clones with `--origin archetype` and makes that remote push-dead (`git remote set-url --push archetype no_push`): a lone remote is a default push destination, and a renamed adopter's `git sync` once fast-forwarded 100+ commits onto this master (2026-12-30, repaired by force-push).
- **`dprint.json` pins its four plugins by remote URL** — byte for byte
  BuildFlow's default without its vendored plugin bundle, so a fresh clone
  fetches each plugin once into `~/.cache/dprint`. `BUILDFLOW_DPRINT_PLUGINS`
  only adds a doctor warning: BuildFlow writes `dprint.json` only when absent,
  never rewrites one (verified 2026-11-26 against `ff4aaa4`).
- **`buildflow --fix` is not a blanket repair.** Dev mode is dry by default
  (only `--fix` writes); `go-mod-normalize` transiently rewrites a live `go.mod`
  (BuildFlow #124). Prefer `buildflow -s <step> --fix`, here `dprint-format`.
- **Pre-commit hook: optional, not in the main checkout.** Behaviour, the
  stash-restore conflict (BuildFlow [#133](https://github.com/LarsArtmann/BuildFlow/issues/133))
  and the recovery recipe: CONTRIBUTING "Pre-commit hook". With the
  auto-commit daemon active, `git stash pop` is not the remedy.
- **One worktree per task, fast-forward master** — the recipe is CONTRIBUTING
  "Worktree workflow"; a worktree is not a shelter from the daemon (below).
- `.dockerignore` was a Dockerfile-era leftover, not posture — removed
  2026-12-03. BuildFlow's gitignore-upserter only writes one when a Dockerfile
  exists, and it did not regenerate after removal (verified). A planted
  Dockerfile is refused by the `no-dockerfile` error rule in `.buildflow.yml`.
- **`nix-checker` warns "goTarballHash is inlined in goTarballHash.nix"**, a
  self-referential false positive: the hash is there because the checker
  asked for it to move out of `flake.nix`. Do not extract a third file.
- `internal/events/` is behind the `events` build tag; `go mod tidy` keeps
  the cqrs require alive because tidy considers all build configurations.
- `views/*_templ.go` files are COMMITTED so plain `go build` needs no templ
  install. Their committed form is what BuildFlow's `templ-generate` step
  writes: `go tool templ generate`, then `go tool goimports -w
  views/*_templ.go` (goimports folds the generator's one-line imports into a
  block; BuildFlow normalizes unconditionally since the 2026-12-19 dnsblockd
  incident). Both tools are `go.mod` `tool` pins and CI's drift check runs
  the same two commands, so local and CI emit the same bytes — committing
  raw output instead turned master red on 2026-12-28 (`62e2113`). Never bare
  `templ generate`: PATH's version differs. treefmt excludes `*_templ.go`;
  the devShell ships no templ. The brand files in `internal/brand/assets/`
  are generated too: `nix run .#logo`, never by hand (README "Brand").
- Signal handling is the framework's (core `Run`); no second NotifyContext.
- Preset facts the tests pin: `testkit.Serve` needs
  `Timeouts.DrainDelay = appkit.NoDrainDelay`; `NoDashboard` swaps `/health`
  for core's plain health family (200 either way); `config.Keys` returns keys
  SORTED, not in declaration order; `pinPresetLegs` (app and cmd/app copies) pins every env-switched leg, `APPKIT_UI` included: a new preset leg joins both.
- Probe boot on a non-8080 port (`APP_ADDR=:18089`) — dev machines squat 8080;
  the app classifies the bind failure as `[Infrastructure:server.listen_failed]`.
- **Every `nix build` re-points a workspace link** (`result` or its
  `--out-link`), so a step reading a link two earlier builds in one job gets the
  wrong output (CI run 47264562905: `archive not found: result/layout`). Give
  a later-read artifact its own `--out-link`; the out-link guard
  `scripts/ci-nix-out-links.py` (flake check `ci-nix-out-links`) fails CI.
- **Confirm every `edit` with `git diff`.** The Crush edit tool reported
  success twice on `ci.yml` without writing (2026-12-04; unreproduced).
- **The auto-git daemon (`pma`, unit `projects-management-automation.service`)
  commits the working tree but never pushes, also inside linked worktrees** —
  it scans every directory under `~/projects` (observed 2026-12-15). It is no
  safety net: a batch inside `min_commit_interval` is deleted, not deferred
  ([pma #357](https://github.com/LarsArtmann/projects-management-automation/issues/357)),
  and its Go build gate fails when `go` must write its cache ([pma #358](https://github.com/LarsArtmann/projects-management-automation/issues/358);
  starvation: TODO rows 38-39). Commit each verified unit yourself within
  seconds of the last test; on an unpushed branch fold a daemon commit away
  with `git reset --soft <last-good>` plus one real commit. More than one
  session holds the main checkout: stage your own paths only (never
  `git add -A`), `git fetch` + `git status -sb` before any history rewrite,
  and resolve every `done at <hash>` verdict with `git log -S'<phrase>' --
  <path>` — heuristic commits make `HEAD` useless as a citation (8 of 22
  verdicts in the 2026-12-03 pass were unrelated auto-commits). Details:
  TODO rows 38-39, CONTRIBUTING "Worktree workflow".
