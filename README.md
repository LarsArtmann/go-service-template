# go-service-template

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="internal/brand/assets/logo.svg">
  <img src="internal/brand/assets/logo-light.svg" alt="go-service-template" width="300">
</picture>

The fleet's service archetype: clone, rename, ship. Scaffolds everything
AROUND the code so a new service's first hour is one clone — the go-appkit
preset spine (graceful drain, health + dashboard, error pages, sd_notify,
env-switched otel/security/realtime legs) pre-wired into a cmdguard CLI,
with the fleet's nix/BuildFlow/CI/systemd posture included — OCI images
build straight from the flake, no Dockerfile.

## Start (one command)

```bash
git clone --origin archetype git@github.com:LarsArtmann/go-service-template.git <your-service> && cd <your-service> && git remote set-url --push archetype no_push
```

`origin` is reserved for your own repository. The clone names the
template's remote `archetype` and makes it push-dead (`no_push` is not a
repository: a push to it fails with exit 128), so nothing can reach the
template from this clone — not a bare `git push`, not `git sync`. Fetching
still works: `git fetch archetype` pulls later template updates. Give the
service its own home before anything else, and push once so the branch
tracks YOUR master:

```bash
gh repo create <owner>/<your-service> --private   # or --public
git remote add origin git@github.com:<owner>/<your-service>.git
git push -u origin master
git remote -v   # proof: origin is the new repository, archetype has no push URL
```

Cloned the old way, with `origin` naming the template? Run `git remote
rename origin archetype && git remote set-url --push archetype no_push`
first, then the four lines above.

Then rename (the only mechanical step). Every place the template identity
lives — `<owner>` and `<your-service>` below are yours:

1. **Module path** — `go.mod` plus every import:

   ```bash
   grep -rl 'github.com/example/go-service-template' --exclude-dir=.git --exclude-dir=result . \
     | xargs perl -pi -e 's|github.com/example/go-service-template|github.com/you/your-service|g'
   ```

   That set is `go.mod`, every Go file that imports a sibling package,
   `flake.nix` (the `ldflags -X` path), the docs and this README.
2. **Names** — the `internal/app` `Name`/`Short` consts, the `cmd/app`
   doc comment (it carries a `<name>` placeholder too), the
   `systemd/*.service` `Description` lines, the `flake.nix` `description`
   fields, and the `<name>` placeholders in `flake.nix` and `systemd/`.
   Keep `Name` a single token (`your-service`, not `Your Service`):
   cmdguard derives the CLI root verb from its first word and the brand
   generator takes its initial, while the display surfaces use it verbatim,
   so a multi-word `Name` renames the wrong surface — the binary answers to
   the first word alone. `TestName_IsASingleToken` fails the rename flow's
   own `go test` with that explanation; display wording belongs in `Short`.
3. **Repository identity** — the places the docs speak as the template: the
   advisory URL a vulnerability report goes to, the contributor title, and
   the image repository. Each is one rewrite:

   ```bash
   perl -pi -e 's{github\.com/LarsArtmann/go-service-template/}{github.com/<owner>/your-service/}g' SECURITY.md
   perl -pi -e 's{^# Contributing to go-service-template$}{# Contributing to your-service}' CONTRIBUTING.md
   perl -pi -e 's{ghcr\.io/larsartmann/app\b}{ghcr.io/<owner>/your-service}g' CONTRIBUTING.md README.md AGENTS.md TODO_LIST.md
   ```

   A report about your service must not land in the archetype's inbox, and
   your `CONTRIBUTING.md` must not title itself as the template.
4. **Package name** — `pname` (one `let` binding at the top of `flake.nix`)
   names the Nix outputs (`packages.app`, `packages.app-image`, the
   `apps.app-image-load` / `-push` pair) and the image repository:
   `container.registry` (`ghcr.io/larsartmann` by default) + the package
   name; set `container.registry` when the project's remote is not GitHub.
   The flake's own references follow that one edit. Every other mention —
   docs, scripts, workflows — is one rewrite, proved like step 1:

   ```bash
   grep -rlE '\.#app\b|packages\.app\b|apps\.app\b' --exclude-dir=.git --exclude-dir=result . \
     | xargs perl -pi -e 's{(\.#|packages\.|apps\.)app\b}{${1}your-service}g'
   ```

5. **Command name** — the binary is named by its directory under `cmd/`
   (`cmd/app` builds `bin/app`; the image entry point is `/bin/app`). Move
   the directory, set `command` next to `pname` at the top of `flake.nix`
   (it feeds `subPackages`, `meta.mainProgram` and the entry-point
   assertion), then rewrite every path. The `.gitignore` line goes with it:
   the structure linter wants a binary named after the module ignored.

   ```bash
   git mv cmd/app cmd/your-service
   grep -rlE '(cmd/|bin/|-o |\./|REPO_ROOT/|Command )app\b|^/app$' --exclude-dir=.git --exclude-dir=result . \
     | xargs perl -pi -e 's{(cmd/|bin/|-o |\./|REPO_ROOT/|Command )app\b}{${1}your-service}g; s{^/app$}{/your-service}'
   ```

   To keep the generic `app` binary, skip this step and add
   `/your-service` to `.gitignore` by hand (the same linter rule).
6. **Brand** — `nix run .#logo`. The mark is the initial of the new `Name`
   (the generator reads that constant), so one run regenerates every icon,
   lockup and the manifest. Skipping it fails `nix flake check`
   (`logo-drift`) and `go test` (`TestBrand_CarriesTheServiceName`).
7. `go mod tidy && nix fmt && go build ./...` — green by construction. The
   format run belongs to it: the new module path rarely sorts where the old
   one did, so the rewrite leaves the import blocks for the formatter to
   re-sort.
8. **The archetype's own tooling** — `scripts/adopter-smoke.sh` replays
   this section on a throwaway clone, so the rewrites above also hit that
   script. One command removes it together with its inventory row and
   every doc mention, then proves nothing is left:

   ```bash
   scripts/adopter-smoke.sh --uninstall
   ```

9. **Prove it:** re-run the `grep` calls of steps 1, 4 and 5 — each must print
   nothing — and run the two identity checks behind step 3:

   ```bash
   grep -rnE 'ghcr\.io/larsartmann/app\b' --exclude-dir=.git --exclude-dir=result --exclude-dir=docs --exclude=CHANGELOG.md .
   grep -rlF 'LarsArtmann/go-service-template' --exclude-dir=.git --exclude-dir=result --exclude-dir=docs --exclude=CHANGELOG.md .
   ```

   The first prints nothing; the second lists exactly `AGENTS.md` and this
   README, which keep the template as provenance (`CHANGELOG.md` is history
   and stays). `head -1 CONTRIBUTING.md` names your service, and the advisory
   URL in `SECURITY.md` names your repository. Then `go build
   ./... && go test ./... -race -count=1` and `nix flake check`. Verified on
   a copy of this commit, renamed end to end (steps 0-9 with a fresh
   `Name` and a regenerated brand): zero old-path, old-package,
   old-command and old-identity matches, the race suite passes under the
   new module path, `nix flake check` passes, `scripts/probe.sh` reports
   clean on the flake-built binary (exact stamp, the five drain phases,
   the brand routes), and the OCI image boots with the new entry point.

## Install

Prerequisites: Go ≥ 1.27.5 (or Nix with flakes — the devShell carries the
exact toolchain). BuildFlow comes from a checkout of its repo (fleet-private,
Nix-first — see its README):

```bash
nix develop                 # toolchain + golangci-lint/gopls/govulncheck, no local installs (`nix fmt` is treefmt; the templ generator is `go tool templ`)
buildflow --build-mode dev  # local gate: build, race tests, nix, docs; lint is warn-only — CI's lint job gates
```

**Pre-commit hook (optional).** `buildflow precommit install` adds a hook that
builds and vets the touched Go packages, checks the docs and runs the fast
BuildFlow lane on the staged files, refusing a commit that breaks them. It
costs 12-16 s per commit. Install it in a clean clone or worktree; it is not
installed in the main checkout, where the auto-commit daemon would hit its
known stash-conflict on every tick (details in [AGENTS.md](AGENTS.md)). The
merge bar is CI plus the dev gate either way (CI owns the gating lint,
`-tags events` build and templ regen drift check; see CONTRIBUTING).

## What's inside

| Path                       | What it carries                                                                                                                                                                                                                                            |
| -------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cmd/app/main.go`          | cmdguard v5 CLI: `serve` verb + free `version`/`doctor` (WithBatteries); add verbs here                                                                                                                                                                    |
| `internal/app/`            | Composition root: config.Load → preset.New → routes → Run; `BuildVersion` is the one version string; the legs stay env-driven (`presetOption` is the test/tag seam)                                                                                        |
| `internal/api/`            | httpx routes: a GET JSON example (strong ETag) and a POST with validation (201 Created); classified no-leak errors                                                                                                                                         |
| `internal/routing/`        | The route registry seam: route packages take a `Registrar` (one `Handle` call with a summary, served AND listed); `routingtest` is the test double and the refusal assertion every Mount test makes                                                        |
| `internal/brand/`          | The service's face: the generated mark, icons, lockups and manifest, embedded and served from one table ([Brand](#brand))                                                                                                                                  |
| `internal/events/`         | cqrs EventService skeleton — build-tag gated (`-tags events`) and wired into `app.Serve` by `internal/app/events.go`; delete both if CRUD                                                                                                                  |
| `views/`                   | One templ page and the brand lockup the shell shows (generated `.go` committed — no templ install needed to build)                                                                                                                                         |
| `flake.nix`                | go-nix-helpers go-standard: build + devShell + treefmt + OCI image                                                                                                                                                                                         |
| `.buildflow.yml`           | BuildFlow policy (GOWORK off, GOTOOLCHAIN and the patch floor pinned, no-Dockerfile rule, vulnix in runtime-closure mode)                                                                                                                                  |
| `.github/workflows/`       | `ci.yml` (build/vet/test, golangci-lint, `nix-image`: image build + structure check + boot, `nix-checks`: every flake check) and `image-push.yml` (publish to GHCR)                                                                                        |
| `systemd/`                 | `Type=notify` + `WatchdogSec` units for both systemd managers: `app.service` (system: `DynamicUser` + hardening) and `app-user.service` (user manager: no `User=`/`DynamicUser=`, `WantedBy=default.target`) — both pair with the preset's sd_notify spine |
| `scripts/`                 | `logo.py` (the brand generator), `probe.sh` (dogfood probe), `image-smoke.sh`, `systemd-smoke.sh`, `docs-command-smoke.sh`, `audit-series.py` (library audit gate), `ci-nix-out-links.py` (CI out-link guard)                                              |
| `scripts/adopter-smoke.sh` | The rename flow replayed end to end on a throwaway clone — the archetype's own tool; "Start" step 8 removes it (`--uninstall`)                                                                                                                             |
| `docs/`                    | `docs/DOMAIN_LANGUAGE.md`, timestamped `status/` snapshots, `review/libs/` library audits                                                                                                                                                                  |
| `FEATURES.md`              | Honest inventory: what works, what is partial, what is switched off                                                                                                                                                                                        |
| `TODO_LIST.md`             | Open work only; completed items move to `CHANGELOG.md`                                                                                                                                                                                                     |
| `ROADMAP.md`               | Long-term direction and raw ideas, not tasks                                                                                                                                                                                                               |
| `CONTRIBUTING.md`          | Owner workflow + the dogfood contract every scaffold change must honour                                                                                                                                                                                    |
| `SECURITY.md`              | Private vulnerability reporting path                                                                                                                                                                                                                       |
| `LICENSE`                  | PROPRIETARY (fleet posture)                                                                                                                                                                                                                                |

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
| A mark, an icon, a lockup       | `scripts/logo.py` (the geometry block), then `nix run .#logo`                      | —                                                                            |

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

## Brand

Every service shows a face: the tab icon, the icons a launcher draws, the
mark beside its name. The archetype ships the whole set, generated from one
definition and wired end to end, so a scaffolded service has it on its first
boot and an adopter replaces it in one place.

| File                                | What it is                                            | Used by                                    |
| ----------------------------------- | ----------------------------------------------------- | ------------------------------------------ |
| `mark.svg`                          | The mark: the service's initial on an ink tile        | The navigation, a dashboard tile elsewhere |
| `favicon.svg`                       | The tab icon: the same initial, larger                | Every page's tab, the dashboard's included |
| `icon-192.png`, `icon-512.png`      | The mark as PNG on the rounded tile                   | The web app manifest                       |
| `icon-maskable-192.png`, `-512.png` | Full-bleed, the initial inside the launcher safe zone | The manifest (`purpose: maskable`)         |
| `apple-touch-icon.png`              | 180 px full-bleed (iOS masks square icons itself)     | `<link rel="apple-touch-icon">`            |
| `logo.svg`, `logo-light.svg`        | Lockups: the mark beside the outlined name            | Dark and light surfaces (this README)      |
| `manifest.webmanifest`              | The web app manifest, its icon list included          | `<link rel="manifest">`                    |

All of them live in `internal/brand/assets/`, are **generated** by
[`scripts/logo.py`](scripts/logo.py) and committed. Never edit one by hand:

```bash
nix run .#logo              # regenerate the committed files
nix run .#logo -- --check   # exit 1 when a committed file differs
```

- **The name is `internal/app.Name`.** The generator reads that constant: the
  initial stands on the tile, the name is the wordmark and the manifest's
  `name`. Forgetting the run after a rename fails the flake check
  `logo-drift` (the same comparison, hermetic).
- **The mark is a geometry block.** The tile's ink, the letter's gradient and
  its two heights sit at the top of `scripts/logo.py`; a different letterform
  is a different `brandFont` in `flake.nix` (Space Grotesk 2.0.0, OFL-1.1,
  outlined so no lockup needs the webfont).
- **One table serves them.** [`internal/brand`](internal/brand/brand.go)
  embeds the files, and `Assets()` is the one list behind the routes, the
  shell's links and the tests: a brand file cannot be linked without being
  served. `views.Mount` registers them before the shell's pages.
- **`/favicon.svg` has two owners.** The preset's health dashboard registers
  that path without a method and answers its own mark there; the brand's
  `GET` pattern is the more specific one, so the service's icon answers on
  every page, the dashboard's included. `TestChain_BrandOwnsTheTabIcon` pins
  it through the real middleware chain.
- **Outside the binary** a deployment reads the mark from the package:
  `app.brandAssets + "/mark.svg"` (the flake's `passthru`: a flat store path
  with `mark.svg`, `logo.svg` and `logo-light.svg`), which rides the same
  revision as the binary it belongs to.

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
scripts/adopter-smoke.sh                       # clone, rename, build, boot, probe: the README's "Start" section end to end (see CONTRIBUTING)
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
The same push app runs by hand: `nix run .#app-image-push` (skopeo to GHCR).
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

Run `docs-gates run .` before publishing docs changes. Freshness checks
whether report follow-ups still have an owner; cadence flags when the
number or age of live reports calls for archive triage. The command inventory also runs as a
flake check (see [FEATURES.md](FEATURES.md)).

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
