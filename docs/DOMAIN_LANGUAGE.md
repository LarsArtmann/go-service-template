# Domain Language — go-service-template

> The ubiquitous language of this archetype. This repo has no business domain,
> so its vocabulary is the SCAFFOLD's: the words an adopter, the appkit
> framework, and a future session must mean the same thing by. Terms here are
> verified against the code that uses them — a term with no usage is a
> documented lie.

## Core terms

| Term             | Definition                                                                                                                        | Where used (code or doc)                                           |
| ---------------- | --------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| Archetype        | This repo: the starting point a service is generated from, never a shared dependency                                              | `README.md:1-8`, `.config/metadata.yaml`                           |
| Adopter          | The service that clones this repo and renames it; it re-clones on refresh instead of merging                                      | `AGENTS.md` (refresh ritual), `CONTRIBUTING.md`                    |
| Scaffold         | The mechanical act of turning the archetype into an adopter (clone + rename + tidy)                                               | `internal/app/service.go` (`Short` const), `README.md`             |
| Preset           | `go-appkit/preset`: the one-call composition that boots a service with the spine plus legs                                        | `internal/app/service.go` (`newService`, `appkitpreset.New`)       |
| Spine            | The always-on part of the preset: lifecycle, middleware, health + dashboard, error pages, sd_notify, version stamp                | `README.md` "The framework surface you inherited"; preset README   |
| Leg              | An opt-in preset capability switched by a frozen env var (otel, realtime, security); error pages are spine with an opt-out        | `internal/app/service.go:48` (`//nolint:... legs stay env-driven`) |
| Env grammar      | The frozen set of preset switches and their accepted values; invalid values fail fast at `preset.New`                             | preset README grammar table; `APPKIT_*`                            |
| Composition root | The one function that wires config → preset → routes → Run; must stay small                                                       | `internal/app/service.go` (`Serve`, `newService`)                  |
| Config module    | `go-appkit/config`: struct-tag config with precedence flag > env > file > default, one `Rejection` listing every bad field        | `internal/app/service.go` (`Load` → `config.Load[Config]`)         |
| Rejection        | The error family used for caller-fault boot failures (bad env value, missing origins); distinguishable from infrastructure faults | `internal/app/service.go` (`Load` doc comment)                     |
| Classified error | An error carrying an error-family + code, so logs and exit codes stay machine-readable                                            | `internal/api/routes.go` package comment                           |
| No-leak contract | The handler/error contract that renders a classified error without exposing internals                                             | `internal/api/routes.go` package comment; `httpx.ResultHandler`    |
| Subcommand       | A cmdguard verb (`serve`, `version`, `doctor`)                                                                                    | `cmd/app/main.go` (`run`)                                          |
| Batteries        | cmdguard's `WithBatteries()`: the free `version` + `doctor` verbs and machine-readable error hints                                | `cmd/app/main.go` (`v5.WithBatteries()`)                           |

## Lifecycle terms

| Term           | Definition                                                                                                                     | Where used (code or doc)                                       |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------- |
| Graceful drain | The shutdown sequence that stops new traffic first, then lets in-flight requests finish                                        | `internal/app/service.go` (`Serve` doc comment); preset `Run`  |
| Drain phase    | One logged stage of the drain: `ready_flip` → `drain_hooks` → `drain_wait` → `listener_close` → `shutdown_hooks`               | probe output (`shutdown phase complete phase=…`), appkit core  |
| Probe endpoint | `/healthz` (liveness), `/readyz` (readiness, flips to 503 while draining), `/startupz` (started)                               | preset spine; verified by probe on the built binary            |
| Dashboard      | The real-time health surface mounted at `/health`; it OWNS the probe endpoints                                                 | preset `WithDashboard()`; probed 200                           |
| Error pages    | The preset's pretty 404/405 rendering, opt-out via `APPKIT_ERRORPAGES=off`                                                     | preset spine                                                   |
| sd_notify      | systemd readiness/watchdog protocol; the preset installs it, and it is a no-op outside systemd                                 | `systemd/app.service`, preset `systemd.Install`                |
| Smoke script   | One of the repeatable proofs: `scripts/probe.sh` (binary), `scripts/image-smoke.sh` (image), `scripts/systemd-smoke.sh` (unit) | the three scripts; `CONTRIBUTING.md` "The three smoke rituals" |
| Watchdog       | The systemd liveness contract: `WatchdogSec=30s` in the unit, kept alive at half that interval by the app                      | `systemd/app.service:14`                                       |

## Build & release terms

| Term             | Definition                                                                                                                                        | Where used (code or doc)                                                                                         |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| Version stamp    | The build-time `internal/app.Version` value, injected via `ldflags` and served at `/version`                                                      | `internal/app/service.go:24-27`, `flake.nix` (`go-standard.ldflags`), `internal/app` (`Version`, `BuildVersion`) |
| Drift stamp      | The AGENTS.md table of pinned component versions and the Go floor; bumped only by the refresh ritual                                              | `AGENTS.md` version stamp table                                                                                  |
| Image publish    | `.github/workflows/image-push.yml`: on a `v*` tag or manual dispatch, pushes the image under its content-hash tag and the 12-character commit sha | `image-push.yml`; `CONTRIBUTING.md` "Publishing the image"                                                       |
| Error rule       | A `.buildflow.yml` `error_rules` entry that promotes a tool's warning-severity rule to a gate failure                                             | `.buildflow.yml` (`no-dockerfile: [prefer-nix-docker-image]`)                                                    |
| Worktree         | A per-task checkout on branch `wt/<task>`; committed with a real message, then fast-forwarded into master                                         | `AGENTS.md` Gotchas; `CONTRIBUTING.md` "Worktree workflow"                                                       |
| Refresh ritual   | The required drill after an appkit train: bump the stamp and re-run the dogfood probe                                                             | `AGENTS.md`, `CONTRIBUTING.md`                                                                                   |
| Dogfood probe    | Exercising a scaffolded copy end-to-end: build, boot, probe `/healthz` + `/api/status` + `/version`, SIGTERM drain                                | `CONTRIBUTING.md`; performed by this doc sweep                                                                   |
| vendorHash       | The fixed-output hash of the Go module graph; a wrong value fails the first Nix build, which prints the right one                                 | `vendorHash.nix`, `flake.nix` (`go-standard.vendorHash`), `vendorHash.nix`                                       |
| app-image        | The OCI image built by the flake's `container` option (nix2container) — no Dockerfile involved                                                    | `flake.nix` (`container` block); `.#app-image` outputs                                                           |
| Image posture    | The container facts the structure check asserts: non-root `65532:65532`, `/bin/app serve`, `8080/tcp`, cacert, hash tag                           | `flake.nix` (`container` block); `checks.<system>.container-structure`                                           |
| Content-hash tag | The image tag is the store content hash, so identical inputs produce an identical tag                                                             | `.#app-image`; reproducibility proof in `CHANGELOG.md`                                                           |
| Build-tag gate   | Compiling a package only under an explicit tag (`events`), so the default binary carries no weight for it                                         | `internal/events/events.go:1`                                                                                    |

## Documentation terms

| Term                                                    | Definition                                                                                                                                                                                | Where used (code or doc)                                                                     |
| ------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| Living doc                                              | A doc rewritten in place as reality changes (README, AGENTS, FEATURES, TODO_LIST, ROADMAP, DOMAIN_LANGUAGE, CHANGELOG)                                                                    | this file, `docs-health` skill                                                               |
| Snapshot                                                | A point-in-time report under `docs/status/`; annotated, never rewritten                                                                                                                   | `docs/status/2026-11-22_19-43_…md`                                                           |
| Harvest                                                 | Pulling forward-looking items from a snapshot into TODO_LIST / ROADMAP so they do not die with the report                                                                                 | `docs-gates freshness`; this sweep                                                           |
| Audit-series gate                                       | `scripts/audit-series.py` (flake check `checks.<system>.audit-series`): the mechanical consistency checks over the 21 library audit reports                                               | `flake.nix` (`auditSeries`); AGENTS.md "Fleet library audits"                                |
| Battery                                                 | The five docs gates run as one command: freshness, audit-all, annotate, routing, cadence                                                                                                  | `docs-gates run .`                                                                           |
| Routed item                                             | An open snapshot item represented in the living docs by an arrow naming the TODO_LIST / ROADMAP row, left unstruck                                                                        | `docs-gates routing` (strict)                                                                |
| Feature status                                          | The FEATURES vocabulary: `FULLY_FUNCTIONAL`, `PARTIALLY_FUNCTIONAL`, `BROKEN`, `DISABLED`, `PLANNED`                                                                                      | `FEATURES.md` legend                                                                         |
| Utilization audit                                       | A snapshot report on how far this archetype leverages one library: an inventory table of the library's capabilities, each scored, plus gaps                                               | `docs/review/libs/<lib>.md`                                                                  |
| Adoption score                                          | `round(100 x sum / applicable)`: Fully leveraged 1, Partially used 0.5, everything else 0; N/A rows leave the denominator. A low score on an absent library usually means correct posture | report header "Adoption score"; `scripts/audit-series.py`                                    |
| Routing tag                                             | Where a gap is owned: TEMPLATE (this repo), LIB-UPSTREAM / PRESET-UPSTREAM (the library or the preset), NOT-NOW                                                                           | report gap sections; `docs/review/UPSTREAM_INTAKE.md`                                        |
| TEMPLATE-DIRECT / PRESET-MEDIATED / GRAPH-ONLY / ABSENT | How a library reaches the archetype: imported directly; reached only through the preset; in the module graph but never imported; not in the graph at all                                  | report "Template pin" rows                                                                   |
| Refresh train                                           | The appkit release sequence (core, httpx, cqrs, preset) that this repo takes in one stamped ritual, never piecemeal                                                                       | `SECURITY.md` ("appkit train ritual"); `docs/review/libs/index.html` ("refresh-train cells") |
| Work status                                             | The TODO_LIST vocabulary: `TODO`, `IN_PROGRESS`, `BLOCKED`; completed work leaves the file for CHANGELOG                                                                                  | `TODO_LIST.md` legend                                                                        |

## Bounded contexts

Terms that mean different things depending on where you stand:

| Term     | Context A                                                         | Context B                                                            |
| -------- | ----------------------------------------------------------------- | -------------------------------------------------------------------- |
| stamp    | **Version stamp** — the ldflags-injected rev served at `/version` | **Drift stamp** — the AGENTS.md table of pinned versions             |
| probe    | **Health probe** — `/healthz` / `/readyz` / `/startupz`           | **Dogfood probe** — exercising a whole scaffolded service end-to-end |
| gate     | **Quality gate** — `buildflow` (build, tests, lint, nix, format)  | **Docs gate** — `docs-gates` (freshness, annotate, routing, cadence) |
| template | **The archetype** — this repo                                     | **An adopter's service** — scaffolded FROM this repo                 |
| serve    | **CLI verb** — `app serve`                                        | **Composition root** — `app.Serve(ctx, cfg)` in `internal/app`       |
| status   | **Feature status** — does working code exist (FEATURES)           | **Work status** — is the task open (TODO_LIST)                       |

## Deprecated terms

| Old term                                            | Current term                        | Why changed                                                                                     |
| --------------------------------------------------- | ----------------------------------- | ----------------------------------------------------------------------------------------------- |
| Dockerfile / Docker build arg                       | flake `container` option, `ldflags` | OCI images must come from Nix (2026-11-22); a Dockerfile is a posture regression                |
| `.dockerignore`                                     | (none)                              | Dockerfile-era leftover; BuildFlow only writes one when a Dockerfile exists; removed 2026-12-03 |
| "ROADMAP.md: none — this template keeps no roadmap" | `ROADMAP.md`                        | Long-term fuel was rotting inside a timestamped report; the file now exists                     |
| "Generate a service"                                | Scaffold a service / adopter        | The verb is the mechanical rename flow, not codegen                                             |
