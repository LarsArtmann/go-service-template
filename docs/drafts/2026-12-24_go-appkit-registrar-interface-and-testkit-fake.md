<!--
repo: LarsArtmann/go-appkit
title: "core: export one Registrar interface; appshell.Router and every consumer re-declare Handle(pattern, handler, summary)"
filed: LarsArtmann/go-appkit#142 (https://github.com/LarsArtmann/go-appkit/issues/142)
-->

> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; I picked it from the candidate list on 2026-12-24 and have not read the body yet. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**: `(*appkit.Service).Handle(pattern, handler, summary) error` is the one registration seam, but its interface type lives nowhere shared: `appshell` declares `Router`, and a consumer that wants a unit-testable route package declares the same method again. **Ask: export `appkit.Registrar` in the root module, make `appshell.Router` an alias of it, and ship the fake in `testkit`.**

## What repeats

Root module at `78677d3cf`:

```go
// appshell/appshell.go:130
// Router is how the shell registers a page. The lifecycle module's *appkit.Service has
// had this exact method since v0.14.0 (routes.go); MuxRouter adapts a plain *http.ServeMux.
type Router interface {
	Handle(pattern string, handler http.Handler, summary string) error
}
```

The method is `routes.go:19`.

LarsArtmann/go-service-template at `0546c14` declares it a third time: `internal/routing/routing.go:15` (a 17-line package) and `internal/routing/routingtest/registrar.go` (44 lines), a fake so `internal/api` tests mount routes without a service. `testkit` exports `NewService`, `Serve`, `TestServer`, `Mux` and `DrainWindowProbe` (`testkit/testkit.go:102-211`) and no registrar fake.

Three declarations of one method across two repos. Every new service with a route package writes the fourth.

## Fix

- [ ] `package appkit`: `type Registrar interface { Handle(pattern string, handler http.Handler, summary string) error }`, with `var _ Registrar = (*Service)(nil)`.
- [ ] `appshell`: `type Router = appkit.Registrar` (an alias, so `var _ Router = ...` in consumers keeps compiling).
- [ ] `testkit`: a recording fake whose `Handle` appends the pattern and returns a configured error.

## To verify

The template deletes `internal/routing` and `internal/routingtest` and builds against the two exports; `go vet ./...` in go-appkit with the alias in place.

💘 Generated with Crush
