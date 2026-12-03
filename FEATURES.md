# Features

**Created:** 2026-11-22 · Crush (docs-health AUDIT sweep) · basis: code read
plus a run of the Nix-built binary (`result/bin/app`: boot on `APP_ADDR=:18089`,
endpoint sweep, five-phase SIGTERM drain, `version` / `doctor`).
**Rebuilt:** 2026-12-03 · Crush (TODO row 32) · basis: master `c77027e`; every
row re-checked against the code, the CI runs (`gh run view`), and the recorded
output of the three smoke scripts.

> Honest inventory of what this archetype ships, by status. The framework
> code lives in go-appkit and cmdguard — this repo carries only the
> composition, the examples, and the posture. A row is
> `FULLY_FUNCTIONAL` only when working code exists AND it was exercised.

## Status legend

Every label answers ONE question: does working code exist, and if not, why
not?

| Status               | Meaning                                                                                                                            |
| -------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| FULLY_FUNCTIONAL     | Code present AND working (test suite passes or exercised by a probe).                                                              |
| PARTIALLY_FUNCTIONAL | Ships but has known gaps — an unexercised edge, a missing proof, or an undecided policy.                                           |
| BROKEN               | Code exists but fails. Zero BROKEN rows is information: nothing in this repo is known-broken.                                      |
| DISABLED             | Code exists and is correct, but execution is externally switched off (build tag, env leg, not-yet-pushed CI). A switch, not a fix. |
| PLANNED              | No code yet; genuinely next on the build path (see [TODO_LIST.md](TODO_LIST.md) / [ROADMAP.md](ROADMAP.md), not this file).        |

## CLI — `cmd/app` (cmdguard v5)

| Feature        | Status           | Evidence                                                                          | Notes                                                                      |
| -------------- | ---------------- | --------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `serve` verb   | FULLY_FUNCTIONAL | `cmd/app/main.go` (`run`, the `serve` command); probed by every smoke script      | Blocks until SIGINT/SIGTERM; `serveFlags` is empty on purpose (env-driven) |
| `version` verb | FULLY_FUNCTIONAL | `cmd/app/main.go` (`WithCLIVersion`, `WithBatteries`); probed: prints the git rev | Free with `WithBatteries`                                                  |
| `doctor` verb  | FULLY_FUNCTIONAL | `cmd/app/main.go` (`WithBatteries`); probed 2026-11-22: `2 passed, 0 failed`      | Validates the config struct and the flag registry                          |

## HTTP surface

| Feature                                 | Status           | Evidence                                                                                                                                              | Notes                                                                                                                                                |
| --------------------------------------- | ---------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/status` JSON                  | FULLY_FUNCTIONAL | `internal/api/routes.go` (`httpx.Conditional` over `ResultHandler`); probed `{"status":"ok","version":"<rev>"}`; `If-None-Match` answers 304 (tested) | The httpx return-`(T, error)` example: nil error → JSON 200; the stable body gets a strong ETag                                                      |
| `POST /api/examples` validated          | FULLY_FUNCTIONAL | `internal/api/routes.go` (`httpx.ResultHandlerWithValidation`); tests: bound request → 200, empty name → 400 with a classified code                   | The canonical write-side example: decode, validate, render a Rejection without leaking internals                                                     |
| `GET /` templ page                      | FULLY_FUNCTIONAL | `views/views.go` (`Mount`), `views/hello.templ`; probed 200 with the rev                                                                              | Generated `views/hello_templ.go` is committed, so `go build` needs no templ                                                                          |
| `/healthz` `/readyz` `/startupz` probes | FULLY_FUNCTIONAL | preset spine (dashboard owns the health surface); probed 200/200/200 on the binary and in the image                                                   | `/readyz` flips to 503 plus `shutting_down` during drain                                                                                             |
| Health dashboard at `/health`           | FULLY_FUNCTIONAL | preset `health.Mount(..., WithDashboard())`; probed 200                                                                                               | HTML + JSON + SSE views of the same probe state                                                                                                      |
| `GET /version` JSON                     | FULLY_FUNCTIONAL | preset version stamp (`preset.Config.Version`); probed → git rev in the binary and in the published image                                             | Feeds the `appkit_build_info` metric when metrics are enabled                                                                                        |
| Pretty 404/405 pages                    | FULLY_FUNCTIONAL | preset errorpages spine; probed 404 for `/nope`                                                                                                       | Status verified here; the rendered body is framework-owned (appkit tests)                                                                            |
| SSE hub at `/events`                    | DISABLED         | preset leg `APPKIT_REALTIME` (off when absent)                                                                                                        | Mounted only with `APPKIT_REALTIME=on`; never exercised in this repo                                                                                 |
| OTel tracing                            | DISABLED         | preset leg `APPKIT_OTEL` (off when absent)                                                                                                            | Enabling needs an OTLP endpoint; the template ships no collector                                                                                     |
| Security profiles                       | DISABLED         | preset leg `APPKIT_SECURITY` (`none` when absent)                                                                                                     | `standard` = headers + body limit; `strict` = + origin check. Known upstream defect: `strict` set via env boots the standard profile (go-appkit #84) |

## Configuration

| Feature                                         | Status           | Evidence                                                                                           | Notes                                                                        |
| ----------------------------------------------- | ---------------- | -------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| Typed config load (`APP_ADDR`, `APP_LOG_LEVEL`) | FULLY_FUNCTIONAL | `internal/app/service.go` (`Config`, `Load`); probe booted on `APP_ADDR=:18089` and on other ports | Precedence flag > env > file > default; one Rejection naming every bad field |
| Framework leg env grammar                       | FULLY_FUNCTIONAL | preset README grammar table; invalid values fail fast at `preset.New`                              | Frozen vocabulary: `on`/`off`, `none`/`standard`/`strict`                    |

## Lifecycle

| Feature                             | Status           | Evidence                                                                                                                                                                | Notes                                                                                                |
| ----------------------------------- | ---------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| Graceful drain, five phases         | FULLY_FUNCTIONAL | `scripts/probe.sh` asserts `ready_flip` → `drain_hooks` → `drain_wait` → `listener_close` → `shutdown_hooks` on SIGTERM; CI greps the same five from the container logs | Signal handling belongs to core `Run` — never add a second NotifyContext                             |
| sd_notify (READY/STOPPING/watchdog) | FULLY_FUNCTIONAL | `scripts/systemd-smoke.sh` on `10e5447` (2026-11-27): READY=1 before the first request, four WATCHDOG=1 receipts, STOPPING=1, five phases on `systemctl stop`           | Proven against the user's systemd manager; the preset installs it, and it is a no-op outside systemd |

## Packaging & deploy

| Feature                                         | Status               | Evidence                                                                                                                                                                            | Notes                                                                                                                        |
| ----------------------------------------------- | -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| Nix-built Go binary                             | FULLY_FUNCTIONAL     | `flake.nix` (`go-standard` block, `ldflags`); `result/bin/app` probed end-to-end                                                                                                    | `internal/app.Version` stamped from `self.rev` via `ldflags`                                                                 |
| OCI image from the flake                        | FULLY_FUNCTIONAL     | `flake.nix` (`container` block); booted under podman 2026-11-24 and on CI's docker since run 45809437610                                                                            | No Dockerfile, by policy. Content-hash tag: identical inputs, identical tag                                                  |
| Image posture + stamp gate                      | FULLY_FUNCTIONAL     | `checks.<system>.container-structure` (module) and `checks.<system>.image-smoke-archive` (`flake.nix`): user `65532:65532`, `/bin/app serve`, `8080/tcp`, cacert, stamp = git rev   | Both green in every CI run since `7ff6c8e`                                                                                   |
| Image smoke script                              | FULLY_FUNCTIONAL     | `scripts/image-smoke.sh`: endpoint matrix, rev-identical `/version`, 404, five phases                                                                                               | Proven on podman (OCI layout) and on docker (converted archive, CI)                                                          |
| Image publish workflow                          | PARTIALLY_FUNCTIONAL | `.github/workflows/image-push.yml`; dispatch run 45918411494 pushed a content-hash tag and a sha tag; pulled back anonymously 2026-12-03 and booted (stamp = full sha of `7b7f6f8`) | The `v*` tag trigger never fired: the repo carries no tag. The package is public, like the repo                              |
| `nix run .#app-image-load` (direct to a daemon) | PARTIALLY_FUNCTIONAL | module output (go-standard `container`); AGENTS "Image smoke ritual"                                                                                                                | Never run against a real docker daemon; fails against podman's docker-API socket. The smoke path uses the OCI layout instead |
| systemd unit                                    | PARTIALLY_FUNCTIONAL | `systemd/app.service`; notify contract proven by `scripts/systemd-smoke.sh`                                                                                                         | The shipped unit (DynamicUser, hardening) never booted as a system unit: that needs root                                     |
| systemd smoke script                            | FULLY_FUNCTIONAL     | `scripts/systemd-smoke.sh` on `10e5447`: 24 ok lines, PASS; a wrong expected stamp exits 1                                                                                          | User manager only (a user manager refuses `DynamicUser=`); needs no root                                                     |

## Event sourcing skeleton

| Feature                  | Status   | Evidence                                            | Notes                                                                                                                                    |
| ------------------------ | -------- | --------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| cqrs `EventService` stub | DISABLED | `internal/events/events.go:1` (`//go:build events`) | Enable with `-tags events`; not wired into `app.Serve`. CI compiles and vets the tagged build. Delete the file if the service stays CRUD |

## Automation & quality

| Feature                                                  | Status               | Evidence                                                                                                                                     | Notes                                                                                                                                                                 |
| -------------------------------------------------------- | -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| CI: build / vet / race-test                              | FULLY_FUNCTIONAL     | `.github/workflows/ci.yml` (`build-vet-test`); run 47046862567 on `c77027e`                                                                  | Also builds and vets under `-tags events`                                                                                                                             |
| CI: templ regen drift check                              | FULLY_FUNCTIONAL     | `.github/workflows/ci.yml` (`go tool templ generate`, `git diff --exit-code views/`, gofmt-clean assertion)                                  | Green since run 45809437610; the red runs it ended are in CHANGELOG 2026-11-26                                                                                        |
| CI: secrets scan (gitleaks over the full history)        | FULLY_FUNCTIONAL     | `.github/workflows/ci.yml` (`secrets` job); green on every master run                                                                        | Pinned `gitleaks` v8.30.1; scans the whole history, not the diff                                                                                                      |
| CI: golangci-lint (v2 via `go install`)                  | FULLY_FUNCTIONAL     | `.github/workflows/ci.yml` (`lint`); green on every master run                                                                               | `golangci-lint-action` v6 cannot run a v2 binary, hence `go install`                                                                                                  |
| CI: `nix-image` (image, structure check, boot)           | FULLY_FUNCTIONAL     | `.github/workflows/ci.yml` (`nix-image`); boots the image on the runner's docker through `scripts/image-smoke.sh`                            | The image must build from the flake on every change                                                                                                                   |
| CI: `nix-eval-all-systems`                               | FULLY_FUNCTIONAL     | `.github/workflows/ci.yml`; green on every master run                                                                                        | Evaluates every output for every system on Linux, darwin included; builds stay Linux-only                                                                             |
| Dependabot (gomod + github-actions)                      | FULLY_FUNCTIONAL     | `.github/dependabot.yml`; update runs observed 2026-11-28                                                                                    | The open grouped PR that bumps templ, appkit and cqrs together has a red CI run ([TODO_LIST.md](TODO_LIST.md) row 22)                                                 |
| docs-gates battery                                       | FULLY_FUNCTIONAL     | `docs-gates run .` → PASS (freshness, audit-all, annotate, routing, cadence)                                                                 | The ritual that keeps this doc set honest                                                                                                                             |
| golangci-lint fleet config                               | FULLY_FUNCTIONAL     | `.golangci.yml`; `golangci-lint run ./...` → `0 issues`                                                                                      | Copied from the appkit fleet standard                                                                                                                                 |
| templ generator pin                                      | FULLY_FUNCTIONAL     | `go.mod` (`tool github.com/a-h/templ/cmd/templ`); `flake.nix` treefmt excludes `*_templ.go`                                                  | `go tool templ` runs the module's own templ version; no formatter touches generated files                                                                             |
| Route tests                                              | FULLY_FUNCTIONAL     | `internal/api/routes_test.go` (2 tests, race-clean)                                                                                          | 100% statement coverage in `internal/api`                                                                                                                             |
| Scaffold tests                                           | FULLY_FUNCTIONAL     | `cmd/app/main_test.go`, `internal/app/{load,service}_test.go`, `views/views_test.go` (race-clean, 2026-12-03)                                | Statement coverage: `cmd/app` 64.3%, `internal/app` 89.5%, `views` 82.1%; the root is assembled without binding a port (`newService`), tests drive `svc.Mux` directly |
| Dogfood probe script                                     | FULLY_FUNCTIONAL     | `scripts/probe.sh`: endpoint matrix, stamp gate, drain phases, bind-failure and drain-under-load edge cases                                  | `probe: clean` in 16 s with no python3 on PATH; documented in CONTRIBUTING                                                                                            |
| docs-command smoke                                       | FULLY_FUNCTIONAL     | `scripts/docs-command-smoke.sh`; `checks.<system>.docs-command-smoke` (flake)                                                                | Fails when a documented command disappears from the living docs                                                                                                       |
| Library audit series gate | FULLY_FUNCTIONAL | `scripts/audit-series.py`; `checks.<system>.audit-series` (flake, built 2026-12-03: clean over 21 reports); a tampered score, a typo and a missing header each turn it red (tested) | Reports are snapshots: a red gate asks for an errata note, not a rewrite; stale line citations are notes only |
| Optional pre-commit hook (`buildflow precommit install`) | PARTIALLY_FUNCTIONAL | mapped 2026-12-03 on buildflow `67b7f5d`: refuses Go that does not compile (12-16 s per commit); not installed in the main checkout          | No gofmt step in the lane; the stash restore conflicts when an auto-fixed staged file meets an unstaged or untracked change (recovery in AGENTS.md)                   |
| BuildFlow policy (patch-pinned Go floor)                 | FULLY_FUNCTIONAL     | `.buildflow.yml` (`respect_patch_floor: true`, `GOTOOLCHAIN`)                                                                                | `go 1.27.4` is policy: the rewriters of the go line leave it alone                                                                                                    |
| No-Dockerfile policy gate                                | FULLY_FUNCTIONAL     | `.buildflow.yml` (`error_rules: no-dockerfile: [prefer-nix-docker-image]`); planted Dockerfile fails the gate, exit 69 (verified 2026-12-03) | The OCI-from-Nix posture is enforced, not merely un-generated                                                                                                         |
| Full quality gate (`buildflow --build-mode full`)        | FULLY_FUNCTIONAL     | 0 failed, 62 steps (2026-11-22)                                                                                                              | The real gate; dev mode is a subset. Advisory findings are env/tool noise, not failures                                                                               |

**Row count:** 45 rows — 38 `FULLY_FUNCTIONAL`, 3 `PARTIALLY_FUNCTIONAL`,
0 `BROKEN`, 4 `DISABLED`, 0 `PLANNED`.

## Deliberately not here

- **Framework code.** Lifecycle, middleware, health, error pages, security,
  otel, realtime, cqrs, config: all in
  `github.com/larsartmann/go-appkit`. This repo must stay a thin consumer.
- **Dockerfiles.** OCI images come from the flake (nix2container). A
  Dockerfile would be a posture regression, not a feature.
- **Business domain.** The archetype ships no entities, storage, or auth flows
  — adopters bring those.
