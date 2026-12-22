# go-service-template

The fleet's service archetype: clone, rename, ship. Scaffolds everything
AROUND the code so a new service's first hour is one clone — the go-appkit
preset spine (graceful drain, health + dashboard, error pages, sd_notify,
env-switched otel/security/realtime legs) pre-wired into a cmdguard CLI,
with the fleet's nix/BuildFlow/CI/systemd posture included — OCI images
build straight from the flake, no Dockerfile.

## Start (one command)

```bash
git clone git@github.com:LarsArtmann/go-service-template.git <your-service> && cd <your-service>
```

Then rename (the only mechanical step). Every place the template name lives:

1. **Module path** — `go.mod` plus every import:

   ```bash
   grep -rl 'github.com/example/go-service-template' --exclude-dir=.git --exclude-dir=result . \
     | xargs perl -pi -e 's|github.com/example/go-service-template|github.com/you/your-service|g'
   ```

   That set is `go.mod`, `cmd/app/main.go`, `internal/app/service.go`,
   `internal/api/routes_test.go`, `flake.nix` (the `ldflags -X` path) and
   this README.
2. **Names** — the `internal/app` `Name`/`Short` consts, the `cmd/app`
   doc comment (it carries a `<name>` placeholder too), the
   `systemd/*.service` `Description` and `ExecStart` (both the system and
   the user unit), the `flake.nix` `pname` and `description` fields, and
   the `<name>` placeholders in `flake.nix` and `systemd/`.
3. **Image name** — the OCI image is `container.registry` (`ghcr.io/larsartmann`
   by default) + the package name, so `pname` renames the repository too. Set
   `container.registry` when the project's remote is not GitHub.
4. `go mod tidy && go build ./...` — green by construction.
5. **Prove it:** re-run the `grep -rl` from step 1 — it must print nothing —
   then `go build ./... && go test ./... -race -count=1`. Verified on a copy
   of this commit: the rewrite leaves zero old-path matches and the suite
   passes under the new module path.

## Install

Prerequisites: Go ≥ 1.27.4 (or Nix with flakes — the devShell carries the
exact toolchain). BuildFlow comes from a checkout of its repo (fleet-private,
Nix-first — see its README):

```bash
nix develop                 # toolchain + golangci-lint/gopls/govulncheck, no local installs (`nix fmt` is treefmt; the templ generator is `go tool templ`)
buildflow --build-mode dev  # the full gate: build, race tests, lint, nix, docs
```

**Pre-commit hook (optional).** `buildflow precommit install` adds a hook that
builds and vets the touched Go packages, checks the docs and runs the fast
BuildFlow lane on the staged files, refusing a commit that breaks them. It
costs 12-16 s per commit. Install it in a clean clone or worktree; it is not
installed in the main checkout, where the auto-commit daemon would hit its
known stash-conflict on every tick (details in [AGENTS.md](AGENTS.md)). The
merge bar is CI plus the dev gate either way.

## What's inside

| Path                 | What it carries                                                                                                                                                                                                                                            |
| -------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cmd/app/main.go`    | cmdguard v5 CLI: `serve` verb + free `version`/`doctor` (WithBatteries); add verbs here                                                                                                                                                                    |
| `internal/app/`      | Composition root: config.Load → preset.New → routes → Run; `BuildVersion` is the one version string; the legs stay env-driven (`presetOption` is the test/tag seam)                                                                                        |
| `internal/api/`      | httpx routes: a GET JSON example (strong ETag) and a POST with validation (201 Created); classified no-leak errors                                                                                                                                         |
| `internal/routing/`  | The route registry seam: route packages take a `Registrar` (one `Handle` call with a summary, served AND listed); `routingtest` is the test double                                                                                                         |
| `internal/events/`   | cqrs EventService skeleton — build-tag gated (`-tags events`) and wired into `app.Serve` by `internal/app/events.go`; delete both if CRUD                                                                                                                  |
| `views/`             | One templ page (generated `.go` committed — no templ install needed to build)                                                                                                                                                                              |
| `flake.nix`          | go-nix-helpers go-standard: build + devShell + treefmt + OCI image                                                                                                                                                                                         |
| `.buildflow.yml`     | BuildFlow policy (GOWORK off, GOTOOLCHAIN and the patch floor pinned, no-Dockerfile rule, vulnix in runtime-closure mode)                                                                                                                                  |
| `.github/workflows/` | `ci.yml` (build/vet/test, golangci-lint, `nix-image`: image build + structure check + boot, `nix-checks`: every flake check) and `image-push.yml` (publish to GHCR)                                                                                        |
| `systemd/`           | `Type=notify` + `WatchdogSec` units for both systemd managers: `app.service` (system: `DynamicUser` + hardening) and `app-user.service` (user manager: no `User=`/`DynamicUser=`, `WantedBy=default.target`) — both pair with the preset's sd_notify spine |
| `scripts/`           | `probe.sh` (dogfood probe), `image-smoke.sh`, `systemd-smoke.sh`, `docs-command-smoke.sh`, `audit-series.py` (library audit gate), `ci-nix-out-links.py` (CI out-link guard)                                                                               |
| `docs/`              | `docs/DOMAIN_LANGUAGE.md`, timestamped `status/` snapshots, `review/libs/` library audits                                                                                                                                                                  |
| `FEATURES.md`        | Honest inventory: what works, what is partial, what is switched off                                                                                                                                                                                        |
| `TODO_LIST.md`       | Open work only; completed items move to `CHANGELOG.md`                                                                                                                                                                                                     |
| `ROADMAP.md`         | Long-term direction and raw ideas, not tasks                                                                                                                                                                                                               |
| `CONTRIBUTING.md`    | Owner workflow + the dogfood contract every scaffold change must honour                                                                                                                                                                                    |
| `SECURITY.md`        | Private vulnerability reporting path                                                                                                                                                                                                                       |
| `LICENSE`            | PROPRIETARY (fleet posture)                                                                                                                                                                                                                                |

### Service or web app? Where each piece goes

| You are adding...               | Goes into                                                                          | Adopt when the template outgrows it                                          |
| ------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| An HTTP endpoint (JSON)         | `internal/api/routes.go` (`httpx.ResultHandler`)                                   | —                                                                            |
| A validated command (POST body) | `internal/api/routes.go` (`ResultHandlerWithValidation`, see `POST /api/examples`) | Idempotent command handling: the go-cqrs-lite idempotency `middleware.HTTP`  |
| A page or partial               | `views/*.templ`, mounted in `internal/app`                                         | Component library: `templ-components`                                        |
| HTMX responses                  | `views/*.templ`, plus HTMX headers from your handlers                              | `go-htmx` for request facts, the response builder, render and error contract |
| A CLI verb or flag              | `cmd/app/main.go`                                                                  | —                                                                            |
| A business rule                 | Next to the type it constrains                                                     | `go-business-rules` when rules multiply or need an audit trail               |
| Event sourcing / projections    | `internal/events` (`-tags events`)                                                 | `go-cqrs-lite` / `cqrs-htmx` for a full CQRS app                             |
| A secret, token or API key      | Env via the config module (`internal/app.Config`)                                  | `go-credentials-store` when secrets outlive a deploy                         |
| A file-watching or daemon loop  | A preset lifecycle hook in `internal/app`                                          | `go-filewatcher`, `go-daemon`                                                |

## The framework surface you inherited

- `GET /healthz /readyz /startupz` — the probes; the real-time dashboard at
  `/health` owns them (preset spine)
- `GET /version` + `appkit_build_info` metric (preset `Version` stamp)
- Pretty classified 404/405 error pages (preset spine, opt-out `APPKIT_ERRORPAGES=off`)
- Legs: `APPKIT_OTEL=on|off`, `APPKIT_REALTIME=on|off` (SSE hub at `/events`),
  `APPKIT_SECURITY=none|standard|strict` (frozen env grammar; explicit code wins)
- `/metrics` behind Basic Auth — mounted only when `APP_METRICS_USER` AND
  `APP_METRICS_PASS` are both set (the template guards the half pair core
  would accept); log format via `APP_LOG_FORMAT=text|json|auto` (default `auto`)
- Routes register through the service, not the bare mux (`internal/routing.Registrar`),
  so they are served AND listed under a one-line summary; `-tags events` wires
  the cqrs skeleton into the same root (`APP_EVENTS_DSN`, default `events.db`)
- Pairings the legs need: SSE wants `Timeouts.WriteTimeout` off or long
  (go-appkit #109); `APPKIT_SECURITY=strict` needs `Config.Security.Origins`
  in code — the shipped systemd units set `standard`
- SIGINT/SIGTERM → full graceful drain with one grep-able log line per phase
- sd_notify READY/STOPPING/watchdog when running under the systemd unit (proven
  by `scripts/systemd-smoke.sh` against a real user manager)

## Verify

```bash
go build ./... && go test ./... -race -count=1   # the suite
go test -tags events ./... -race -count=1        # the tagged event wiring (CI runs it too)
go run ./cmd/app serve &                          # boots on :8080
curl -s localhost:8080/api/status && curl -s localhost:8080/healthz
curl -si -X POST localhost:8080/api/examples -d '{"name":"demo"}' | head -1   # 201 Created
curl -s -X POST localhost:8080/api/examples -d '{}'                      # 400, classified, no internals
APP_METRICS_USER=prom APP_METRICS_PASS=secret go run ./cmd/app serve &   # /metrics appears
scripts/probe.sh result/bin/app                  # the whole matrix + drain phases as one script (see CONTRIBUTING)
scripts/probe.sh --edge result/bin/app            # only the two edge cases: bind failure, drain under load
scripts/systemd-smoke.sh                        # transient systemd unit: READY, watchdog, STOPPING, drain
systemd-analyze --user verify systemd/app-user.service   # unit syntax; passes once the binary sits at %h/.local/bin/app
kill -TERM %1                                     # watch the drain phase lines
```

**User-manager install** (no root; the system unit's `DynamicUser=` is
refused under a user manager, which is why the user variant exists):

```bash
mkdir -p ~/.local/bin && nix build .#app && cp result/bin/app ~/.local/bin/app
cp systemd/app-user.service ~/.config/systemd/user/<name>.service   # after the rename
systemctl --user daemon-reload
# enable/start is the deploy step: `systemctl --user enable --now <name>`
systemd-analyze --user verify systemd/app-user.service   # green with the binary installed
```

The verify on the BARE tree fails on the missing executable (the same way
`systemd-analyze verify systemd/app.service` fails without
`/usr/local/bin/app`); the flake check `checks.<system>.systemd-unit-verify`
verifies both units on every `nix flake check` with ExecStart pointed at the
flake-built binary.

The OCI image (built from the flake, no Dockerfile):

```bash
nix build .#app-image                             # the image (packages shorthand)
nix build .#checks.<system>.container-structure   # posture gate: user, ports, entrypoint
nix build .#checks.<system>.image-smoke-archive   # daemonless: OCI layout at result/layout
bash scripts/image-smoke.sh result/layout         # boot + endpoint matrix + SIGTERM drain (docker or podman)
python3 scripts/audit-series.py                 # library audit series: 21 reports, scores, dashboard (also a flake check)
python3 scripts/ci-nix-out-links.py           # CI guard: no step reads a nix build link that a later build re-points (also a flake check)
skopeo copy oci:result/layout docker-archive:/tmp/app.tar:app:latest   # docker tags only a docker archive
docker load -i /tmp/app.tar                       # manual load
docker run --rm -p 8080:8080 app:latest           # manual boot once loaded
curl -s localhost:8080/version                    # the git rev, stamped via flake ldflags
```

Publishing: `image-push.yml` pushes the image to
`ghcr.io/larsartmann/app` on a `v*` tag or on `gh workflow run image-push.yml`,
under two tags: the content-hash tag and the 12-character commit sha. It
authenticates with the built-in `GITHUB_TOKEN`, so no secret is configured.
The package is public; anyone can pull it with `skopeo copy
docker://ghcr.io/larsartmann/app:<sha> oci:layout`.

`<system>` is your Nix system (`x86_64-linux`, `aarch64-linux`, …). `checks`
is a per-system attrset, so the `.#name` shorthand that works for
`packages`/`apps` does not reach it. Every `nix build` re-points a
workspace link (`result`, or the `--out-link` you name), so build an
artifact that a later command reads with its own `--out-link`; for CI,
`scripts/ci-nix-out-links.py` fails a workflow step that skips this.

Port note: the container's `ExposedPorts` is fixed at `8080/tcp` in
`flake.nix`, while the app's listen address comes from `APP_ADDR`
(default `:8080`). Keep `:8080` inside containers, or update
`container.exposedPorts` alongside any `APP_ADDR` change.

## Docs in this repo

Each doc has one job, and a fact lives in exactly one of them:

| File                      | Owns                                          |
| ------------------------- | --------------------------------------------- |
| `README.md`               | What this is, why, how to start (this file)   |
| `AGENTS.md`               | Non-obvious context for AI sessions           |
| `FEATURES.md`             | What ships + honest status per feature        |
| `TODO_LIST.md`            | Open, bounded, short-term work                |
| `ROADMAP.md`              | Long-term direction, raw ideas                |
| `CHANGELOG.md`            | What changed, per date                        |
| `docs/DOMAIN_LANGUAGE.md` | The archetype's vocabulary                    |
| `docs/status/`            | Point-in-time reports (annotated, not edited) |

Run the docs gates with `docs-gates run .` (freshness, annotate, routing,
cadence).

## Version stamp + refresh ritual (drift control)

`AGENTS.md` carries the stamp block: the appkit pins this template was
generated against, the go floor, and the generated date. Per the fleet
ritual, every preset/core-touching appkit train bumps the stamp and re-runs
the dogfood probe (boot + graceful-stop). Do NOT hand-edit the pinned
versions between stamps — bump via the ritual so drift stays loud.
Posture-only changes (docs, CI, packaging) deliberately do not bump the
stamp, so the `Generated` date tracks the last appkit train, not the last
commit.

## License

PROPRIETARY — same posture as the fleet.
