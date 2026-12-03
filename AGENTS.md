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
| `docs/review/libs/`       | Fleet library audits — 21 per-lib .md + index.html (snapshot semantics, like docs/status) |

Doctrine: a completed TODO leaves `TODO_LIST.md` for `CHANGELOG.md`; a fact
lives in exactly one doc; `docs-gates run .` is the gate over all of it.

## Version stamp (drift control — bump via the ritual, not by hand)

| Component                   | Value                                                                                                                                                                                                              |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Template source             | github.com/LarsArtmann/go-service-template                                                                                                                                                                         |
| Generated                   | 2026-11-21                                                                                                                                                                                                         |
| go-appkit preset            | v0.1.1 (core v0.12.0, httpx v0.2.0, cqrs v0.9.0, config v0.1.1)                                                                                                                                                    |
| cmdguard                    | v5.1.0                                                                                                                                                                                                             |
| templ (runtime + generator) | v0.3.1100 (the fleet-migrated pairing: templ-components v1.27.2 + go-health-dashboard v0.13.3; cmdguard v5.1.0 requires ≥ v0.3.1100); the generator is pinned to the same version by the `go.mod` `tool` directive |
| Go floor                    | 1.27.4                                                                                                                                                                                                             |

Refresh ritual: every preset/core-touching appkit train bumps this stamp and
re-runs the dogfood probe (build, boot, `/healthz` + `/api/status` probe,
SIGTERM graceful-stop). An appkit adopter refreshing from the template
re-clones rather than merging — the template is a starting point, not a
shared module.

**Posture-only changes do NOT bump this stamp.** Docs, CI, flake packaging and
the Dockerfile→Nix-OCI migration changed the repo without moving the appkit
pins, so `Generated` still reads 2026-11-21. The ritual exists to make
dependency drift loud, not to date-stamp every commit.

## Fleet library audits (2026-11-23)

`docs/review/libs/` holds 21 library-utilization audits (one .md per
LarsArtmann library; `index.html` is the series dashboard and `README.md`
the markdown index with every score re-derived). Durable outcomes:
the composition root is canonical and the default binary carries zero
event-sourcing weight (verified); five libs are correctly ABSENT
(business-rules, filewatcher, daemon, credentials-store, cqrs-htmx —
cqrs-htmx composes ON TOP of the preset via `setup.RunWithAppkit`, never
inside a service); the biggest "not to the max" items are UPSTREAM, not
template-local: preset `APPKIT_SECURITY=strict` via env silently degrades
(runtime-reproduced 2026-11-24), `NoDashboard`
panics at boot (reproduced twice; root cause: the preset never stamps the
probe, the fix is `health.WithVersion(cfg.Version)` at preset/preset.go:109),
default WriteTimeout cuts all SSE at 30s (incl. the dashboard spine), the
dashboard serves CDN assets while embedded ones sit unserved, and
error-family BSD exit codes never reach os.Exit. All are routed as TODO_LIST
rows 22-30; rows 23 filed upstream 2026-11-24 as go-appkit issues [#84](https://github.com/LarsArtmann/go-appkit/issues/84) (env-strict degradation, runtime-reproduced) and [#85](https://github.com/LarsArtmann/go-appkit/issues/85) (NoDashboard panic, reproduced + tuple-traced to go-health v0.9+). Remaining rows 24 (preset option passthroughs) wait on those fixes. Re-review trigger: the next appkit
preset train or any preset/dashboard release landing the routed fixes (full
findings + routing in `docs/review/libs/index.html`; the index's finding-2
Fix callout is wrong, TODO_LIST row 26).

**Re-running the audit:** follow the library-deep-dive skill's Fleet Runs
runbook (it sits below the single-library phases; read the skill to the end):
cap concurrency at 3, dispatch sequentially and resume failures in place, a
QC subagent per report, a mechanical citation sweep, and the orchestrator
re-derives every stamped number. The 2026-11-23 run skipped that section and
paid for it (`docs/status/2026-11-23_20-13_fleet-library-utilization-audit-status.md`).

**The series has a mechanical gate:** `scripts/audit-series.py`, wired as
the flake check `checks.<system>.audit-series`. It asserts 21 reports,
provenance headers, that every header score equals the score re-derived from
the report's own inventory table, that `index.html` shows those scores, and
that no verify block carries a display-replace typo. Run it after any edit
to `docs/review/libs/`; reports are snapshots, so a failing score means
the table or the header is wrong as written and needs an errata note, not a
silent rewrite. Line-number citations into this repo are printed as notes,
not failures (they describe the audited HEAD).

## Build & verify

```bash
buildflow --build-mode dev     # the gate: build, race tests, golangci-lint, nix, treefmt, docs-gates
buildflow doctor               # environment/binary triage
docs-gates run .               # the docs battery alone (freshness, audit-all, annotate, routing, cadence)
nix build .#app-image          # OCI image (packages shorthand)
nix build .#checks.<system>.container-structure  # posture gate (per-system attrset)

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
```

The three smoke/probe scripts are the repeatable forms of the claims below;
run them instead of hand-walking a matrix.

Verified 2026-11-22 on the Nix-built binary (`result/bin/app`): boot via
`APP_ADDR=:18089`, `/healthz` + `/readyz` + `/startupz` + `/api/status` +
`/version` + `/health` + `/` all 200, `/nope` 404, five-phase SIGTERM drain,
`version` prints the git rev, `doctor` 2/2. Also green the same day: the
full-mode gate (0 failed; 62 steps on the final run), `.#app-image` +
`.#checks.<system>.container-structure` + `.#checks.<system>.vendor-hash`, and
the docs battery.

The IMAGE itself has now been booted (2026-11-24, TODO row 1 — see the
image-smoke ritual below for the repeatable check).

## Image smoke ritual (runtime + load path, proven 2026-11-24)

No daemon ever runs on the dev machine. The proven pipeline:

1. **Runtime:** rootless podman from nixpkgs (`nix shell nixpkgs#podman`) —
   subuid/subgid ranges exist (`lars:100000:65536`), storage at
   `~/.local/share/containers`.
2. **Load:** `checks.<system>.image-smoke-archive` packages the image into
   an OCI layout in-sandbox, through the n2c-patched skopeo that
   `copy-to-docker-daemon` (the `app-image-load` app) wires in
   (`skopeo-nix2container` in nlewo/nix2container, the only skopeo with the
   `nix:` transport; a stock one answers `unknown transport "nix"`). The
   check must `export CONTAINERS_IMAGE_TMP=` somewhere writable (that skopeo
   stages copies in `/var/tmp`, absent in the build sandbox), and it can
   write only the layout, never a docker archive: skopeo's
   `docker-archive:` destination hard-codes `/var/tmp` for its temp layer
   and ignores `CONTAINERS_IMAGE_TMP` (reproduced in-sandbox 2026-11-26,
   skopeo 1.25.1). Outside the sandbox a stock `nix shell nixpkgs#skopeo`
   converts `oci:` to `docker-archive:` fine.
   `nix run .#app-image-load` (direct to a docker daemon) is unproven: it
   fails against podman's docker-API socket with `writing blob: io:
   read/write on closed pipe` (2026-11-26) and has never run against a real
   docker daemon.
3. **Probe:** `bash scripts/image-smoke.sh result/layout` — runs detached on
   a free port, endpoint matrix + `/version` = the exact git rev, `/nope`
   404, `podman stop -t 20` (SIGTERM), logs show all five drain phases.
   podman tags a tarred OCI layout itself; docker prints `Loaded image:
   app:latest` for one and never applies the tag, so for docker the script
   converts the layout to a docker archive first (skopeo; `nix shell
   nixpkgs#skopeo` when it is not on PATH) and asks the runtime to resolve
   the ref before running it (an untagged load fails with that diagnosis
   instead of `pull access denied`).

`scripts/image-smoke.sh` wraps steps 2-3; CI runs it with docker (proven
2026-11-26 on the docker branch through podman's docker-compatible CLI: all
endpoints 200, rev-identical stamp, 404, five phases). Podman evidence
2026-11-24: all endpoints 200, version `a406d8f…` (rev-identical), 404, five
phases (`ready_flip` → `shutdown_hooks`) in `podman logs`.

## OCI image (no Dockerfile, by policy)

The image is assembled by the go-standard `container` option (nix2container,
auto-wired by the composite flakeModule) directly from the flake — the
Dockerfile was deleted because OCI images must come from Nix. Equivalent
posture to the old Dockerfile: non-root `65532:65532`, cacert included,
`app serve` entrypoint, `8080/tcp` exposed, content-hash tag. Outputs
(Linux only): `packages.app-image`, `apps.app-image-load` (pipe into a local
docker/podman), `apps.app-image-push` (skopeo to `ghcr.io/larsartmann/app`),
`checks.<system>.container-structure`. The `Version` stamp rides the flake's `ldflags`
(`-X .../internal/app.Version=${self.rev...}`), not a Docker build arg.

**systemd vs container deploy paths.** `systemd/app.service` (`Type=notify` +
watchdog) pairs with the preset's sd_notify spine for bare-metal/systemd
hosts. Inside the OCI container there is no systemd — the preset detects the
missing `NOTIFY_SOCKET` and the sd_notify calls degrade to no-ops, so the
same binary runs in both without flags. Pick one path per deploy target;
they are not layered. `scripts/systemd-smoke.sh` proves the unit's notify
contract (READY before the first request, watchdog pings, STOPPING, five
drain phases) as a transient user unit; the shipped unit file itself has
never booted as a system unit (that needs root).

**Publishing.** `.github/workflows/image-push.yml` runs on a `v*` tag or on
`gh workflow run image-push.yml`, never on a plain push. It runs
`nix run .#app-image-push` (content-hash tag) and re-tags the same image
with the 12-character commit sha through the built-in `GITHUB_TOKEN`. The
package `ghcr.io/larsartmann/app` is public: an anonymous `skopeo inspect`
and a pull-back were proven 2026-12-03, and the pulled image passed
`scripts/image-smoke.sh`. The `v*` tag trigger has never fired (the repo has
no tags); only the manual dispatch has been observed.

## Gotchas

- **The rename is not confined to Go files.** `go.mod`, the `flake.nix`
  `ldflags -X` path, and `pname` (which names the image repository:
  `container.registry` + package name) all carry the template identity. The
  README's rename section has the `grep -rl | xargs perl -pi` command and
  the proof step; run the proof, not just the rename.
- **`dprint.json` pins its four plugins by remote URL.** That is byte for
  byte the default BuildFlow generates on a machine without its vendored
  plugin bundle, so an adopter's fresh clone formats without local setup;
  first use fetches each plugin once into `~~/.cache/dprint`. A machine that
  exports `BUILDFLOW_DPRINT_PLUGINS` gets an advisory doctor warning about
  the remote plugins and nothing more: BuildFlow generates `dprint.json`
  only when the file is absent and never rewrites an existing one (verified
  2026-11-26 against `ff4aaa4`), so the committed form is stable.
- **`buildflow --fix` is not a blanket repair.** Dev mode is dry by default
  (repairs report without writing; `--fix` applies them), and `go-mod-normalize`
  transiently rewrites a live `go.mod` (BuildFlow #124). Prefer a targeted
  `buildflow -s <step> --fix`, used here for `dprint-format`.
- **Pre-commit hook: optional, and not in the main checkout.**
  `buildflow precommit install` writes a hook that builds/vets the touched
  modules, runs `buildflow docs --check` and the `pre-commit` lane with
  auto-fix on the staged files (12-16 s per commit). Known behavior, mapped
  2026-12-03: the lane has no gofmt step, so badly formatted Go is accepted;
  Go that does not compile is refused with the tree intact. When an
  auto-fixed staged file coexists with an unstaged tracked edit or an
  untracked file, the hook stashes those, fixes, and the stash restore
  conflicts (`CONFLICT (add/add)` or `(content)`), the commit fails with
  `error: Error building trees`, the unrelated change ends up staged and the
  stash is kept (BuildFlow [#133](https://github.com/LarsArtmann/BuildFlow/issues/133)).
  That is why it is not installed in the main checkout, where
  the auto-commit daemon commits every ~2 min. Recovery after that failure:
  `git restore --ours --worktree -- <file>`, `git add <file>`,
  `git restore --staged <unrelated-file>`; `git stash pop` is not the remedy.
- **Work with one worktree per task and fast-forward master.** The daemon
  commits the main checkout every few minutes with heuristic messages, so
  edit in `git worktree add ../wt-<task> -b wt/<task> master`, commit there
  with a real message, rebase onto master, then `git merge --ff-only wt/<task>`
  in the main checkout.
- `.dockerignore` was a Dockerfile-era leftover, not posture — removed
  2026-12-03. BuildFlow's gitignore-upserter only writes one when a
  Dockerfile exists, and it did not regenerate after removal (verified). A
  planted Dockerfile is refused by the `no-dockerfile` error rule in
  `.buildflow.yml`.
- **`nix-checker` warns "goTarballHash is inlined in goTarballHash.nix"** —
  a self-referential false positive: the hash IS in that file because the
  checker asked for it to move out of `flake.nix`. Do not "fix" it again by
  extracting a third file.
- `internal/events/` is behind the `events` build tag; `go mod tidy` keeps
  the cqrs require alive because tidy considers all build configurations.
- `views/*_templ.go` files are COMMITTED so plain `go build` works without a
  templ install, and they are the generator's raw output, byte for byte.
  Regenerate with `go tool templ generate` after editing `.templ` files and
  commit the result as generated: no formatter pass is needed. The `go.mod`
  `tool github.com/a-h/templ/cmd/templ` directive pins the generator to the
  module's own templ version; BuildFlow's templ-generate/templ-fmt steps
  detect it and run `go tool templ` too. Never a bare `templ generate`: it
  runs whatever is on PATH (the host's 0.3.1123 here). treefmt excludes
  `*_templ.go` (`treefmt.programs` in `flake.nix`): its goimports merges
  the generator's two import lines, and that formatter-vs-generator split,
  not a templ version difference (0.3.1100, 0.3.1118 and 0.3.1123 emit the
  same shape), is what kept CI's byte-for-byte drift check red from
  `a310619` to 2026-11-26. The devShell ships no templ on purpose.
- Signal handling is the framework's (core `Run`); do not add a second
  NotifyContext.
- Probe boot on a non-8080 port (`APP_ADDR=:18089`) — dev machines commonly
  have other services squatting 8080; the app classifies the bind failure
  as `[Infrastructure:server.listen_failed]`.
- **An auto-git daemon commits the working tree every few minutes.** Commit
  coherent work yourself before its next tick; otherwise it batches your
  changes with unrelated ones and history attribution blurs (observed
  2026-11-22, commit `fb7200c`: eleven files from three different authors).
