> [!NOTE]
> This filing was drafted by GLM-5.3-Flash via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## TL;DR

The preset mounts two SSE streams itself (`/health/sse` through the dashboard, `/events` through the realtime leg) and serves them under the core's default `WriteTimeout` of 30s, so every stream is cut twice a minute and the browser reconnects. **Ask: the preset exempts the streams it mounts from `WriteTimeout` (the `NoTimeout` handler wrap go-health documents), or makes that a `preset.Config` switch that defaults on.**

## Problem

Verified at go-appkit `16f23b5`:

- `config.go:17`: `defaultWriteTimeout = 30 * time.Second`.
- `preset/preset.go:62`: `WriteTimeout: cfg.Timeouts.WriteTimeout` passed through unchanged.
- `preset/preset.go:115`: `health.Mount(svc.Mux, probe, dashboardOpts(...))`, no timeout handling for `/health/sse`.
- `preset/preset.go:198-218` (`mountRealtime`): `realtime.Mount(mux, pattern, hub, mountOpts...)`, no timeout handling for `/events`.
- `health/doc.go:126-129` documents the cut and hands it to the consumer: "set WriteTimeout to appkit.NoTimeout".

The documented remedy is global: a consumer who sets `WriteTimeout = NoTimeout` removes the write deadline for every route, JSON ones included. A per-stream exemption is what the preset is positioned to do, since it is the component that mounts both streams.

## Why existing alternatives do not cover it

- `NoTimeout` on the whole server: loses the deadline for every non-stream handler.
- Consumer-mounted dashboard/realtime: gives up `NoDashboard` and the preset's lifecycle wiring.

## Minimal change

Either wrap the two SSE handlers in the `NoTimeout` equivalent when `Timeouts.WriteTimeout` is set, or add `Timeouts.StreamWriteTimeout` (default `NoTimeout`) and apply it to the mounted streams only. A test that holds `/health/sse` open past `WriteTimeout` and asserts the connection survives would pin it.

## Source

Fleet utilization audit of `LarsArtmann/go-service-template` (`docs/review/libs/go-appkit.md`, `go-sse.md:51`, `go-health.md:86`, `go-health-dashboard.md:76`): https://github.com/LarsArtmann/go-service-template/tree/master/docs/review/libs

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
