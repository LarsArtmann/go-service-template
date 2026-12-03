# Upstream intake: what the 21 library audits found outside this repo

Grouped from the `[LIB-UPSTREAM]` and `[PRESET-UPSTREAM]` findings of the
21 reports under `docs/review/libs/` (2026-12-03). State column: `filed`
number), `fixed` (already resolved at the owning repo's HEAD), `open`
(not filed yet; needs a verify-before-filing pass at the owning repo's HEAD
first). TODO_LIST row 30 tracks the `open` rows.

Every `filed` and `fixed` state was re-verified at the owning repo's HEAD
on 2026-12-03 (go-appkit `16f23b5`); `open` rows carry the evidence the
report cited at the audited HEAD and are not re-verified.

## go-appkit (preset, httpx, health, cqrs)

| Finding                                                                                                                                 | Report                              | Sev    | State                                                                                                         |
| --------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- | ------ | ------------------------------------------------------------------------------------------------------------- |
| No option passthrough for the health probe (`WithCriticalServices` unreachable) and the dashboard (`WithEmbeddedDatastarSDK`, CSS path) | go-health, go-health-dashboard      | high   | filed [#108](https://github.com/LarsArtmann/go-appkit/issues/108)                                             |
| The SSE streams the preset mounts (`/health/sse`, `/events`) are cut by the default 30s `WriteTimeout`                                  | go-appkit, go-sse, go-health        | high   | filed [#109](https://github.com/LarsArtmann/go-appkit/issues/109)                                             |
| `APPKIT_SECURITY=strict` via env silently boots the standard profile                                                                    | go-appkit                           | high   | closed upstream [#84](https://github.com/LarsArtmann/go-appkit/issues/84)                                     |
| `NoDashboard=true` panics at boot (probe never stamped)                                                                                 | go-health                           | high   | closed upstream [#85](https://github.com/LarsArtmann/go-appkit/issues/85); fix seen at `preset/preset.go:113` |
| go-idempotency frozen at v0.3.2 via `go-appkit/cqrs`                                                                                    | go-idempotency                      | high   | fixed (`cqrs/go.mod:64` pins v0.6.0)                                                                          |
| cmdguard-flags to `config.WithValues` bridge missing                                                                                    | cmdguard                            | high   | open                                                                                                          |
| Realtime hub options: `realtime.MountOption` is passed through; hub-level options are not                                               | go-sse                              | medium | open (narrowed 2026-12-03: `Realtime.Options` exists)                                                         |
| No response-compression preset leg                                                                                                      | httputil                            | medium | open                                                                                                          |
| No `ExtraMiddlewares` / `ServerTiming` switch on `preset.Config`                                                                        | httputil                            | medium | open                                                                                                          |
| `/endpoints` listing not routed through the preset                                                                                      | httputil                            | medium | open                                                                                                          |
| `LogError` re-exported but never called; request errors unclassified in logs                                                            | go-error-family                     | medium | open                                                                                                          |
| Code-level message templates (`TemplateForCode`) unused in the httpx chain                                                              | go-error-family                     | medium | open                                                                                                          |
| Atomic-file-write battery (D4) unwired                                                                                                  | go-atomic-write                     | medium | open                                                                                                          |
| sd_notify counters not registered as metrics                                                                                            | go-daemon                           | medium | open                                                                                                          |
| 404 served as unstyled fragment, not a document (errorpages)                                                                            | templ-components                    | medium | open                                                                                                          |
| No same-origin datastar loop in `preset/example/main.go`                                                                                | go-datastar                         | medium | open                                                                                                          |
| Hub health not wired as a probe check; probe teardown not in `ShutdownHooks`                                                            | go-sse, go-health                   | low    | open                                                                                                          |
| httputil / go-etag error classifications not registered in the chain                                                                    | httputil, go-etag                   | low    | open                                                                                                          |
| No negotiated (JSON/CBOR) result handler; conditional GET not a preset leg                                                              | go-codec, go-etag                   | low    | open                                                                                                          |
| CSP nonce extractor not auto-wired to the dashboard; stale version comment in `preset/security.go`                                      | templ-components, go-appkit         | low    | open                                                                                                          |
| Docs pack: realtime demo in the preset example, NoTimeout/CORS posture lines, UI adoption recipe                                        | go-sse, cqrs-htmx, templ-components | low    | open                                                                                                          |

## go-health

No finding is owned by go-health: every gap in `go-health.md` is preset-side
(`[PRESET-UPSTREAM]`).

## Other owning repositories (all `open`, none re-verified at HEAD)

| Repo                 | Finding                                                                                                         | Report                           | Sev    |
| -------------------- | --------------------------------------------------------------------------------------------------------------- | -------------------------------- | ------ |
| go-health-dashboard  | Zero-config default is the Tailwind Play CDN (no embedded baseline stylesheet)                                  | go-health-dashboard              | high   |
| go-health-dashboard  | `embeddedSDKHandler` serves an unversioned URL under `max-age=86400`, no ETag/304                               | go-health-dashboard, go-datastar | medium |
| go-error-family      | `(*Error).ExitCode()` returns 0 when unset, so family BSD codes never reach `os.Exit`                           | go-error-family                  | high   |
| templ-components     | Standalone error documents ship no CSS; the lib should embed `errorpage.css`                                    | templ-components                 | high   |
| go-daemon            | sd_notify engine duplicated against appkit `systemd`; Accept-negotiation engine duplicated against appkit httpx | go-daemon                        | high   |
| go-business-rules    | Nested modules (`adapters/cqrslite`, `listeners/otel`) unpublished                                              | go-business-rules                | high   |
| cmdguard             | Root-only binaries hit an empty renderer registry                                                               | go-output                        | high   |
| go-sse               | `Replay` returns `(int, error)`, forcing mediators to reimplement the loop                                      | go-sse                           | medium |
| go-output            | Root module registers no formats although the README matrix claims json at root                                 | go-output                        | medium |
| go-retry             | Unreleased HEAD `go.mod` drift violates its own guard test                                                      | go-retry                         | medium |
| go-cqrs-lite         | No per-module CHANGELOGs; mid-train tag-scheme change                                                           | go-cqrs-lite                     | low    |
| cmdguard             | `schema/README.md` still shows the `v4` import path                                                             | cmdguard                         | low    |
| go-sse               | No "server requirements" note naming write deadlines as the caller's job                                        | go-sse                           | low    |
| go-business-rules    | `doc.go` Version const stale; v2.2.1 has no CHANGELOG section                                                   | go-business-rules                | low    |
| go-credentials-store | CHANGELOG `[Unreleased]` lists shipped work                                                                     | go-credentials-store             | low    |
| go-filewatcher       | README `GOEXPERIMENT=jsonv2` requirement unsourced                                                              | go-filewatcher                   | low    |
