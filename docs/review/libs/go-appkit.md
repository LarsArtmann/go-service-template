# go-appkit: utilization review (go-service-template)

| Reviewed        | 2026-12-15                                                                                                                                                                                                                                                                                                                                                                          |
| --------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Library         | github.com/larsartmann/go-appkit (+ submodules)                                                                                                                                                                                                                                                                                                                                     |
| Version audited | preset v0.1.2, core v0.14.0, httpx v0.3.0, cqrs v0.11.0, config v0.1.2 (the template's pins), read at go-appkit HEAD `24cafa72b` (2026-12-11)                                                                                                                                                                                                                                       |
| Template pin    | core v0.14.0, preset v0.1.2, httpx v0.3.0, cqrs v0.11.0, config v0.1.2, otel v0.4.0, realtime v0.2.0, go-sse v0.7.0 (direct — the leg tests import otel, realtime and go-sse); errorpages v0.1.3, health v0.3.2, security v0.3.0, systemd v0.2.0 (indirect)                                                                                                                         |
| Latest tag      | current for the pinned preset train — every pin resolves to a 2026-12-07 origin tag; the same wave tagged newer submodule minors (errorpages v0.1.4, health v0.4.0, otel v0.4.1, realtime v0.2.1, security v0.3.1, systemd v0.2.1) that await the next preset tag, deliberately not pinned; go-appkit HEAD carries unreleased preset work (`Config.Endpoints`, the `APPKIT_UI` leg) |
| Adoption score  | 100/100 — 19 of 19 applicable capabilities fully leveraged (Sum 19, Denominator 19)                                                                                                                                                                                                                                                                                                 |
| Verdict         | Maximal honest utilization at this snapshot: every capability the pinned preset exposes and the archetype can use is wired and proven by a test that boots the composition root; the remaining headroom is upstream passthrough or deployer policy                                                                                                                                  |
| Consumer HEAD   | go-service-template at `a17e290` (pre-audit HEAD of 2026-12-15; the audit commit follows it)                                                                                                                                                                                                                                                                                        |
| Auditor         | one auditor session of 2026-12-15 (this document's author, plan `docs/planning/2026-12-15_03-51_SUPERB-appkit-utilization-100.md`); QC: a read-only subagent read the draft and its corrections are the errata at the end                                                                                                                                                           |

Supersedes the 2026-11-23 snapshot (score 53/100 at `d6475c8`), which stays
retrievable at `git show 92c1c4f:docs/review/libs/go-appkit.md`. Its
still-open upstream items are carried in `docs/review/UPSTREAM_INTAKE.md`;
two of them (#84 strict-origins fail-fast, #108/#109 filings) have landed or
are paired by this template's tests.

## Verdict

The 2026-11-23 snapshot's verdict — "canonical in shape, drifted in pins,
thin in test/doc posture" — is now wrong in every clause. The pins are
current (one stamped tuple), the test posture boots the composition root
(`internal/app/chain_test.go:90` walks every route through the real
middleware stack; `internal/app/legs_test.go` boots each env leg), and the
docs carry the pairings. The composition root
(`internal/app/service.go:140`) is the canonical preset pattern with two
template-owned additions, both pinned by tests: the `presetOption` seam
(`internal/app/service.go:112`) that lets tests and the tagged event wiring
reach the preset through the same root an adopter runs, and the metrics
credentials guard (`internal/app/service.go:119`) that closes the gap core's
own validation leaves open.

What separates this 100 from a round number reached by generosity: every
"Fully leveraged" row below is proven by a command in How to verify, and
every "Not applicable" row names the command that checked the reason and the
trigger that flips it.

## What the template uses today

- **Preset spine** (`preset.New`): address, log level AND log format
  (`APP_LOG_FORMAT`), version stamp, timeouts (the chain test overrides
  `DrainDelay` with `appkit.NoDrainDelay`, the realtime leg test pins
  `WriteTimeout = appkit.NoTimeout` — the #109 pairing), metrics
  passthrough behind the both-or-neither guard, hook and ready-check
  passthrough (the tagged event wiring is the consumer).
- **Core service**: `Run`/`Close` lifecycle with the five drain phases, the
  route registry (`svc.Handle` — the composition root passes the service to
  `internal/routing.Registrar`, so the JSON routes and the templ page are
  served AND listed with summaries), health probes + dashboard, error pages,
  sd_notify install, the `appkit_build_info` metric.
- **httpx**: all four return-shapes this archetype can honestly use —
  `ResultHandler` (status JSON), `ResultHandlerWithValidation` (create route,
  answers 201 Created via `WithStatus`), `Conditional` (strong ETag, 304),
  `WithStatus`. The bind error surface is pinned: an oversized body through a
  bind route answers 400 `bind.unreadable_body` (the typed 413 mapping
  belongs to non-bind surfaces).
- **Legs, exercised**: security (standard via env ships the production
  header set and the 1 MiB body limit, and the shipped systemd units turn it
  ON; strict via env fails fast without origins — the #84 guard — and strict
  in code answers 403 `ORIGIN_REJECTED` to a foreign origin), otel (env-on
  boots without a collector; one request leaves one server span through the
  stdout exporter, flushed by the production shutdown hooks), realtime (a
  broadcast event arrives on `GET /events` with `WriteTimeout` off, and
  `APPKIT_REALTIME=on` mounts the stream with no code).
- **cqrs behind `-tags events`**: `internal/app/events.go:28` executes the
  skeleton's old comment — projections start in a StartHook, readiness is
  gated on the event service's ready check, shutdown joins the spine's
  hooks, the store lives at `APP_EVENTS_DSN`; CI runs the tagged tests.
- **testkit**: `Serve`/`FullChainURL`/`FreeAddr`/`NoDrainDelay` are the
  template's proof layer for the chain and every leg.

## Capability inventory

| Capability                                        | Status          | Evidence                                                                                                                       |
| ------------------------------------------------- | --------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| Preset composition root + timeouts                | Fully leveraged | `internal/app/service.go:140`; `internal/app/chain_test.go:18` (`NoDrainDelay`), `internal/app/legs_test.go:175` (`NoTimeout`) |
| Core lifecycle (Run/Close, five drain phases)     | Fully leveraged | `internal/app/service.go:86`; probe + chain test boot and drain                                                                |
| Hook + ReadyCheck passthrough                     | Fully leveraged | `internal/app/events.go:28`; `internal/app/events_test.go:21`                                                                  |
| Config module (Load, Keys, Rejection)             | Fully leveraged | `internal/app/service.go:77`; `internal/app/load_test.go` (defaults, overrides, the exact sorted key list)                     |
| httpx ResultHandler                               | Fully leveraged | `internal/api/routes.go:59`                                                                                                    |
| httpx ResultHandlerWithValidation + bind          | Fully leveraged | `internal/api/routes.go:73`; rejection + no-leak tests                                                                         |
| httpx Conditional (strong ETag, 304)              | Fully leveraged | `internal/api/routes.go:59`                                                                                                    |
| httpx WithStatus (201 Created)                    | Fully leveraged | `internal/api/routes.go:74`                                                                                                    |
| Route registry (`Service.Handle`, summaries)      | Fully leveraged | `internal/routing/routing.go:15`; summaries asserted in both route packages via `internal/routing/routingtest`                 |
| Health probes + dashboard                         | Fully leveraged | preset spine; the chain test reaches `/healthz` through the full chain                                                         |
| Error pages                                       | Fully leveraged | preset spine; 404 asserted in the chain and api tests                                                                          |
| sd_notify + systemd units                         | Fully leveraged | `systemd/app.service`; `scripts/systemd-smoke.sh`                                                                              |
| Security leg (standard, strict, body limit)       | Fully leveraged | `internal/app/legs_test.go:39` to `:122`; `systemd/app.service:14` ships `standard`                                            |
| OTel leg                                          | Fully leveraged | `internal/app/legs_test.go:124` to `:168` (env boot; one server span via the stdout exporter)                                  |
| Realtime leg                                      | Fully leveraged | `internal/app/legs_test.go:175` to `:281` (broadcast under `NoTimeout`; env mount)                                             |
| Metrics (passthrough + the both-or-neither guard) | Fully leveraged | `internal/app/service.go:119`; `internal/app/legs_test.go:283` (401 anonymous, 200 + `appkit_build_info` authenticated)        |
| LogFormat passthrough                             | Fully leveraged | `internal/app/legs_test.go:313` (env rejection) and `:333` (json boots)                                                        |
| cqrs EventService wiring behind `-tags events`    | Fully leveraged | `internal/app/events.go:28`; `internal/events/events.go:64`; CI `Test (events tag)` (`.github/workflows/ci.yml:42`)            |
| testkit chain testing                             | Fully leveraged | `internal/app/chain_test.go:18` and `:90` (Serve, FullChainURL, FreeAddr, NoDrainDelay)                                        |
| httpx Negotiate                                   | Not applicable  | one representation per route; flips at the first content-negotiated route                                                      |
| httpx WriteDeadline                               | Not applicable  | no slow route in the archetype; flips with the first one (SSE already uses `NoTimeout`, not a per-route deadline)              |
| httpxtest (AssertForwardsInterfaces)              | Not applicable  | the template owns no writer-wrapping middleware; flips with the first one                                                      |
| core Listener injection                           | Not applicable  | no `preset.Config` passthrough at v0.1.2 (open upstream); flips when it ships                                                  |
| core LogHandler injection                         | Not applicable  | same passthrough gap; flips with it                                                                                            |
| core `/endpoints` listing                         | Not applicable  | no preset passthrough (open); the route registry seam already feeds it; flips with `Config.Endpoints`                          |
| cqrs audit trail                                  | Not applicable  | the skeleton registers no commands or queries; flips at the first dispatch                                                     |
| metrics `AggregatesOnly`                          | Not applicable  | deployer policy, not a template posture                                                                                        |
| flightrecorder                                    | Not applicable  | diagnostic opt-in per deployment; the template ships no recorder                                                               |
| appkit/docs module                                | Not applicable  | absent from the module graph (`go list -m all` names no `go-appkit/docs`)                                                      |

## Gaps and opportunities

Everything actionable in this repo is done; what remains is upstream or
policy. The `/endpoints` row lives in `docs/review/UPSTREAM_INTAKE.md`; the
`Listener`, `LogHandler` and metrics-validate gaps are recorded there too
(intake rows added with this re-audit), pending filing:

- `preset.Config` has no passthrough for `Listener`, `LogHandler` or the
  `/endpoints` listing (three open rows; the unreleased preset HEAD already
  adds `Config.Endpoints` — the next stamp adopts it).
- Core's `MetricsConfig.validate` accepts a half Basic Auth pair; the
  template guards it (`internal/app/service.go:119`) but core rejecting it
  outright would retire the template-side code.
- The preset `[Unreleased]` work (`Config.Endpoints`, the `APPKIT_UI`
  appshell leg, the dependency sweep) rides the next refresh stamp — this
  template re-clones rather than merges.

## Should the archetype adopt or wire more?

No. Each unused capability is either unreachable through the pinned preset
(the three passthrough rows), policy rather than posture (`AggregatesOnly`,
flightrecorder), or waiting for the domain that justifies it (Negotiate,
WriteDeadline, httpxtest, the cqrs audit trail). Wiring any of them now
would be adoption theater — the 2026-11-23 snapshot's real gaps (thin tests,
unwired skeleton, mute route registration, silent metrics pair) are closed.

## Version currency

Current for the pinned preset train. Every pin resolves to an origin tag
stamped in the 2026-12-07 thirteen-tag wave; the AGENTS.md drift stamp carries
the same tuple. The same wave tagged newer submodule minors (errorpages v0.1.4,
health v0.4.0, otel v0.4.1, realtime v0.2.1, security v0.3.1, systemd v0.2.1)
that await the next preset tag — deliberately not pinned: preset tags top out
at v0.1.2, and hand-pinning submodule minors between stamps breaks the
refresh ritual. go-appkit HEAD `24cafa72b` (2026-12-11) carries unreleased
preset work that this template also does not pin. Re-review trigger: the
next appkit preset train (which will carry `Config.Endpoints` and the
`APPKIT_UI` leg, and will sweep the submodule minors).

## Risks

- **The #109 pairing is documented, not fixed upstream**: SSE needs
  `WriteTimeout` off or long; the leg test pins the working pairing, and the
  README names the trap for adopters.
- **The metrics guard is template-side**: until core rejects a half pair
  (open upstream), an adopter who bypasses `Config` re-opens the hole.
- **The tagged build changes behavior**: `-tags events` adds the event
  service to the composition root; the untagged binary stays lean, and CI
  runs both trees so neither can rot.
- **The docs cadence gate** is red at the fleet level (TODO row 41) — a
  docs-state risk outside this audit.

## How to verify

Replayed at the pre-audit HEAD `a17e290` (2026-12-15):

```bash
go build ./... && go vet ./... && go test ./... -race -count=1   # default tree green
go test -tags events ./... -race -count=1                        # tagged tree green (CI runs it too)
go test ./internal/app/ -run 'TestChain|TestLeg' -v              # the chain + leg proof battery (11 tests)
go test ./internal/app/ -run TestNewService -v                   # seam contract, log-format + metrics-pair rejections
go list -m all | grep go-appkit                                  # the pinned tuple, nothing newer
grep -n 'APPKIT_SECURITY' systemd/app.service                    # the shipped posture
python3 scripts/audit-series.py                                  # this report's score arithmetic, gated
```

The inventory's "Fully leveraged" rows are the union of the chain test (the
spine, the registry, httpx shapes, error pages), the leg tests (security,
otel, realtime, metrics, log format), the tagged event tests (hooks, ready
check, shutdown) and the route-package tests (summaries, Conditional,
rejections). Each "Not applicable" row was checked against
`go list -m all` and the pinned `preset.Config` field list at
go-appkit `24cafa72b`.

## Submodule matrix

| Submodule                      | Pin              | Reach into the archetype       | Utilization                                                              |
| ------------------------------ | ---------------- | ------------------------------ | ------------------------------------------------------------------------ |
| core                           | v0.14.0          | DIRECT                         | maximal (lifecycle, registry, probes, metrics, error pages)              |
| preset                         | v0.1.2           | DIRECT                         | maximal (composition root, legs, grammar, passthroughs)                  |
| httpx                          | v0.3.0           | DIRECT                         | maximal for a two-route archetype (4 of 7 batteries; 3 N/A with reasons) |
| config                         | v0.1.2           | DIRECT                         | maximal (Load, Keys, Rejection surface)                                  |
| cqrs                           | v0.11.0          | DIRECT (behind `-tags events`) | maximal for a skeleton (lifecycle wired; audit trail N/A)                |
| security                       | v0.3.0           | GRAPH (preset-applied)         | maximal (both profiles exercised; the units ship standard)               |
| otel                           | v0.4.0           | DIRECT (leg tests)             | maximal (span-per-request proven)                                        |
| realtime                       | v0.2.0           | DIRECT (leg tests)             | maximal (broadcast proven; #109 pairing pinned)                          |
| health                         | v0.3.2           | GRAPH (preset-applied)         | maximal (probes + dashboard)                                             |
| errorpages                     | v0.1.3           | GRAPH (preset-applied)         | maximal (404/405 spine)                                                  |
| systemd                        | v0.2.0           | GRAPH (preset-applied)         | maximal (notify contract smoked)                                         |
| go-sse                         | v0.7.0           | DIRECT (leg-test event type)   | minimal-and-honest (the `Event` type only; the hub is preset-owned)      |
| error-family                   | fleet            | DIRECT                         | maximal (rejections + classifications)                                   |
| flightrecorder, docs, appshell | absent or policy | —                              | N/A rows above                                                           |

## Errata

QC pass 2026-12-15 (a read-only subagent re-derived the score, checked every
citation against the code and tests, and swept UPSTREAM_INTAKE and the
dashboard). Three corrections, all applied:

1. The Gaps preamble claimed every item "lives in UPSTREAM_INTAKE", but the
   three rows added with this re-audit had not been written (only
   `/endpoints` predated it). The rows are now in UPSTREAM_INTAKE.md and the
   preamble says so.
2. "Latest tag: current" overstated currency: the 2026-12-07 wave also
   tagged six newer submodule minors (errorpages v0.1.4, health v0.4.0,
   otel v0.4.1, realtime v0.2.1, security v0.3.1, systemd v0.2.1). The row
   and Version currency now say "current for the pinned preset train" and
   name them.
3. Two leg-test region bounds were off by a line (`:121` → `:122` for the
   security leg; `:173` → `:168` for the otel leg).

Noted without change: the dashboard's rank-1 row sits in table order rather
than physically first (rank cell and score are correct); the Auditor header
row's QC clause is satisfied by this section.
