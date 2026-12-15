# Agent Notes

Production posture: go-appkit preset spine + cmdguard CLI. Module truth lives
in the appkit READMEs (this repo contains no framework code).

## Docs map — each doc owns one thing

| File                      | Owns                                                                                      |
| ------------------------- | ----------------------------------------------------------------------------------------- |
| `README.md`               | Why the archetype exists, install, rename, how to verify                                  |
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

| Component                   | Value                                                                                                                                                                                                              |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Template source             | github.com/LarsArtmann/go-service-template                                                                                                                                                                         |
| Generated                   | 2026-12-03                                                                                                                                                                                                         |
| go-appkit preset            | v0.1.2 (core v0.14.0, httpx v0.3.0, cqrs v0.11.0, config v0.1.2)                                                                                                                                                   |
| cmdguard                    | v5.1.0                                                                                                                                                                                                             |
| templ (runtime + generator) | v0.3.1100 (the fleet-migrated pairing: templ-components v1.27.2 + go-health-dashboard v0.13.3; cmdguard v5.1.0 requires ≥ v0.3.1100); the generator is pinned to the same version by the `go.mod` `tool` directive |
| Go floor                    | 1.27.4                                                                                                                                                                                                             |

Refresh ritual: every preset/core-touching appkit train bumps this stamp and
re-runs the dogfood probe (build, boot, `/healthz` + `/api/status` probe,
SIGTERM graceful-stop). An appkit adopter refreshing from the template
re-clones rather than merging — the template is a starting point, not a
shared module.

**Posture-only changes do NOT bump this stamp** (docs, CI, flake packaging).
The whole tuple was stamped on 2026-12-07 by the go-appkit thirteen-tag wave
(preset v0.1.2, the first preset tag since v0.1.1), which retires the
split-tuple wait: the graph resolves core v0.14.0, httpx v0.3.0, cqrs v0.11.0
and config v0.1.2 directly, and health v0.3.2, errorpages v0.1.3, otel v0.4.0,
realtime v0.2.0, security v0.3.0 and systemd v0.2.0 through preset's own
requirements (an honest MVS result, not a hand-pinned one). `vendorHash.nix`
was recomputed with the bump, so `nix build .#app` and the dogfood probe are
the proof. The ritual exists to make dependency drift loud, not to date-stamp
every commit.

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
buildflow --build-mode dev     # the gate: build, race tests, golangci-lint, nix, treefmt, docs-gates
buildflow doctor               # environment/binary triage
docs-gates run .               # the docs battery alone (freshness, audit-all, annotate, routing, cadence)
nix build .#app-image          # OCI image (packages shorthand)
nix build .#checks.<system>.container-structure  # posture gate (per-system attrset)
# CI's nix-checks job builds every checks.x86_64-linux.* by name from the flake: a new check is gated with no CI edit

# raw fallbacks (what the gate wraps):
go build ./...
go vet ./...
go test ./... -race -count=1
go tool templ generate     # regenerate committed views with the pinned generator
golangci-lint run ./...        # config copied from the appkit fleet standard
nix build                      # vendorHash.nix + goTarballHash.nix are filled; a floor bump prints the new hash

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
  `ldflags -X` path and `pname` (the image repository: `container.registry` +
  package name) all carry the template identity. The README's rename section
  has the `grep -rl | xargs perl -pi` command and the proof step; run the proof.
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
- **One worktree per task, fast-forward master** — and a worktree is NOT a
  shelter from the daemon: it scans every directory under `~/projects`, so a
  linked worktree gets the same per-file heuristic commits (observed
  2026-12-15 04:51, four commits in nine minutes of edits). Commit each
  verified unit at once; an unpushed branch can be rewritten with
  `git reset --soft master`. Recipe: CONTRIBUTING "Worktree workflow".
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
  install and are the generator's raw output, byte for byte. After editing
  `.templ` files run `go tool templ generate` and commit the output as
  generated (no formatter pass). The `go.mod`
  `tool github.com/a-h/templ/cmd/templ` directive pins the generator to the
  module's templ version; BuildFlow's templ-generate/templ-fmt steps detect it,
  run `go tool templ` too. Never bare `templ generate`: it runs whatever is on
  PATH (here 0.3.1123). treefmt excludes `*_templ.go` (`treefmt.programs` in
  `flake.nix`): its goimports merges the generator's two import lines — the
  formatter-vs-generator split that kept CI's byte-for-byte drift check red
  2026-11-24 to 26, not a templ version difference (0.3.1100 and 0.3.1123
  emit the same shape). The devShell deliberately ships no templ.
- Signal handling is the framework's (core `Run`); no second NotifyContext.
- Two preset facts the tests pin: `testkit.Serve` on a preset-built service
  needs `Timeouts.DrainDelay = appkit.NoDrainDelay` (production default 5 s),
  and `preset.Config.NoDashboard` does NOT remove `/health` — it swaps the
  dashboard for core's plain health family, which answers 200 either way.
  `config.Keys` returns keys SORTED, not in declaration order.
- Probe boot on a non-8080 port (`APP_ADDR=:18089`) — dev machines commonly
  have other services squatting 8080; the app classifies the bind failure
  as `[Infrastructure:server.listen_failed]`.
- **Every `nix build` re-points a workspace link** (`result` or its
  `--out-link`), so a step reading a link two earlier builds in one job gets the
  wrong output (CI run 47264562905: `archive not found: result/layout`). Give
  a later-read artifact its own `--out-link`; the out-link guard
  `scripts/ci-nix-out-links.py` (flake check `ci-nix-out-links`) fails CI.
- **Confirm every `edit` with `git diff`.** The Crush edit tool reported
  success twice on `ci.yml` without writing the file (2026-12-04; cause
  unknown, not reproduced since).
- **The auto-git daemon is `pma`, unit `projects-management-automation.service`:
  it commits the working tree but never pushes.** `auto_push: false` in
  `/etc/projects-management-automation/service.yaml`: sessions push. While
  `127.0.0.1:52625` is down its messages are heuristic (`chore: auto-commit N
  changed file(s) (heuristic)`). It is no safety net: a batch inside
  `min_commit_interval` (120 s) is deleted, not deferred ([pma #357](https://github.com/LarsArtmann/projects-management-automation/issues/357));
  since its 2026-12-04 22:21 restart its Go build gate fails whenever `go`
  must write its cache (`~/.cache/go-build` ends at `/mnt/buildcache`,
  read-only inside the unit, no `GOCACHE`; [pma #358](https://github.com/LarsArtmann/projects-management-automation/issues/358)),
  logged as `tree does not build` with an exponential cooldown; and it starves
  under load (`batch queue full`; TODO rows 38-39). Check `journalctl -u
  projects-management-automation.service | grep <repo>` before relying on it.
  Commit coherent work yourself (2026-11-22 `fb7200c`: eleven files from three
  authors; 2026-12-04: a whitespace edit sat uncommitted five hours). More
  than one session can hold the main checkout (another actor pushed
  `origin/master` from it on 2026-12-04): stage your own paths only
  (`git add <file>`), never `git add -A`, and run `git fetch` and `git
  status -sb` right before any history rewrite. Its heuristic commits
  also make `HEAD` useless as a citation: resolve every `done at <hash>`
  verdict with `git log -S'<phrase>' -- <path>` (8 of 22 verdicts in the
  2026-12-03 pass on `2026-11-24_23-56` named unrelated auto-commits,
  corrected 2026-12-06).
