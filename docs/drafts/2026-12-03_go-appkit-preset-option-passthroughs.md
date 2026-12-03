> [!NOTE]
> This filing was drafted by GLM-5.3-Flash via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## TL;DR

`preset.Config` exposes `HealthChecks` and `NoDashboard` and nothing else, so the health and dashboard modules' own options are unreachable for a preset service: critical-service classification, embedded datastar SDK, CSS path, any dashboard option. **Ask: two option slices on `preset.Config` (`HealthOptions`, `DashboardOptions`) handed to `NewProbe` and `WithDashboard`.**

## Problem

Verified at go-appkit `16f23b5`:

- `preset/config.go:51-58`: the health-related fields are `HealthChecks map[string]health.CheckFunc` and `NoDashboard bool`.
- `preset/preset.go:113`: `health.NewProbe(cfg.HealthChecks, gohealth.WithVersion(cfg.Version))`, the version stamp is the only option.
- `preset/preset.go:242-248`: `dashboardOpts` returns `health.WithDashboard()` with no arguments, although `health/mount.go:34` is `WithDashboard(opts ...dashboard.Option)`.

Consequences for a preset service:

1. `health.WithCriticalServices` is unreachable, so readiness never flips to 503 for a failing dependency; the checks are warn-only. The health module's own docs and tests use that option (`health/doc.go:25,107`).
2. `dashboard.WithEmbeddedDatastarSDK` is unreachable, so the zero-config dashboard loads datastar from jsdelivr (`go-health-dashboard` `options.go:413-415` documents the CDN default) and breaks under a strict CSP, which `health/doc.go:129-133` states.
3. Every other `dashboard.Option` (CSS path, refresh interval, ...) needs a consumer to bypass the preset.

## Why existing alternatives do not cover it

Dropping to the health module directly means not using the preset's `NoDashboard` switch, probe-route dedup against `/version` (`preset/preset.go:238-248`) and lifecycle wiring; that is the code the preset exists to own.

## Minimal change

```go
// preset/config.go
HealthOptions    []health.Option     // passed to NewProbe after WithVersion
DashboardOptions []dashboard.Option  // passed to WithDashboard
```

```go
// preset/preset.go
opts := append([]health.Option{gohealth.WithVersion(cfg.Version)}, cfg.HealthOptions...)
probe := health.NewProbe(cfg.HealthChecks, opts...)
...
health.WithDashboard(cfg.DashboardOptions...)
```

Env-driven services (the preset's documented grammar) can follow later with env switches; the Go-level passthrough is the unblocking step.

## Source

Fleet utilization audit of `LarsArtmann/go-service-template` (`docs/review/libs/go-health.md` gaps 1-4, `go-health-dashboard.md` gaps 1-4): https://github.com/LarsArtmann/go-service-template/tree/master/docs/review/libs

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
