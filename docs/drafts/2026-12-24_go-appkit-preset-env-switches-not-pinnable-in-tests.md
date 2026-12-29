<!--
repo: LarsArtmann/go-appkit
title: "preset: tests cannot pin the five APPKIT_* switches without the process env; a leaked APPKIT_UI=on fails an unrelated test"
filed: LarsArtmann/go-appkit#141 (https://github.com/LarsArtmann/go-appkit/issues/141)
-->

> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; I picked it from the candidate list on 2026-12-24 and have not read the body yet. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**: the leg switches are read from the process environment inside `preset.New`, so a test suite is hermetic only if every test that boots a service sets all five variables first. A shell that exports `APPKIT_UI=on` makes an unrelated test fail with a misleading timeout. **Ask: a test-facing helper that pins the five names through `testing.TB.Setenv`, or a way to switch a leg from `Config` alone.**

## Symptom

LarsArtmann/go-service-template, 2026-12-22, before the fix in `57ca293`:

```
$ APPKIT_UI=on go test -tags events ./internal/app -count=1 -run TestServe_WiresTheEventServiceEndToEnd
    events_test.go:76: GET /readyz never went 200 in time; the event service's ready check is not wired
```

The boot had been rejected earlier with `[rejection:preset.ui_no_pages]` (the UI leg was on and no page was configured); the test saw only a listener that never answered. The suite now carries `pinPresetLegs` twice (`internal/app/service_test.go:295`, `cmd/stargazer-log/main_test.go:265`), each setting `APPKIT_OTEL`, `APPKIT_REALTIME`, `APPKIT_ERRORPAGES`, `APPKIT_SECURITY` and `APPKIT_UI`, and the fix for that failure was one forgotten call to it.

## Root cause (source)

Root and preset modules at `78677d3cf`:

```go
// preset/env.go:11
const (
	envOTEL       = "APPKIT_OTEL"
	envRealtime   = "APPKIT_REALTIME"
	envErrorPages = "APPKIT_ERRORPAGES"
	envSecurity   = "APPKIT_SECURITY"
	envUI         = "APPKIT_UI"
)

// preset/env.go:91
if legs.otel, err = triBool(envOTEL, false); err != nil {
	return legs, err
}
```

`preset.Config` carries an options struct per leg (`preset/config.go:102-111`: `OTEL`, `Security`, `Realtime`, `UI`, `ErrorPages`), but whether a leg is mounted comes from `legs` (`preset/preset.go:38`, `:100`, `:135`, `:139`), and only the environment feeds `legs`. The names are unexported, so a consumer's helper is a second copy of the list that breaks silently the day a sixth switch ships.

## Fix

One of:

- [ ] a helper on the preset side for tests, for example `func PinEnvForTest(tb testing.TB)`, which calls `tb.Setenv` for the five names with explicit values and reads the list from one place; or
- [ ] a non-nil `Config.<Leg>` counts as "on" for that leg, with the environment as the fallback (this widens the frozen env grammar, so it is the larger change).

## To verify

`APPKIT_UI=on go test ./... -count=1` passes in a consumer that calls the helper once per booting test; a preset test lists the env names once and the helper reads that list.

💘 Generated with Crush
