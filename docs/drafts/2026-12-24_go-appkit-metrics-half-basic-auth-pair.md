<!--
repo: LarsArtmann/go-appkit
title: metrics: validate accepts a half Basic Auth pair, so the endpoint is guarded by an empty user or password
filed: LarsArtmann/go-appkit#140 (https://github.com/LarsArtmann/go-appkit/issues/140)
-->

> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; I picked it from the candidate list on 2026-12-24 and have not read the body yet. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**: `MetricsConfig.validate` rejects only the fully empty credential pair. With one side set (`BasicAuthUser: "metrics"`, `BasicAuthPass: ""`) the endpoint mounts Basic Auth whose expected secret is `metrics:`, so a client that sends an empty password is authorized. **Ask: reject a half pair the way the empty pair is rejected.**

## Symptom

Root module at `78677d3cf`:

```go
// metrics.go:85
if c.BasicAuthUser == "" && c.BasicAuthPass == "" && !c.AllowUnauthenticated {
	return fmt.Errorf(
		"%w: metrics endpoint %s is unauthenticated — set BasicAuthUser/BasicAuthPass, "+
			"or set AllowUnauthenticated explicitly (a proxy enforces auth, or loopback-only deployment)",
		errInvalidMetricsConfig, c.Path)
}
```

```go
// metrics.go:276
func metricsAuth(cfg *MetricsConfig, next http.Handler) http.Handler {
	if cfg.BasicAuthUser == "" && cfg.BasicAuthPass == "" {
		return next
	}

	return basicAuth(cfg.BasicAuthUser, cfg.BasicAuthPass, "metrics", next)
}
```

`basicAuth` (`:257`) hashes `user + ":" + pass` and compares that with the presented pair, so a half pair is a working credential with one empty factor. A deployment that exports only its metrics user (or only its password) boots with a password-less (or user-less) `/metrics`, and nothing says so.

## Where the gap already bites

LarsArtmann/go-service-template guards it in the consumer, `internal/app/service.go:124` at `0546c14`:

```go
if cfg.MetricsUser == "" || cfg.MetricsPass == "" {
	return nil, errorfamily.NewRejection(
		"app.metrics_credentials_incomplete",
		"APP_METRICS_USER and APP_METRICS_PASS mount /metrics together: set both or neither",
	)
}
```

Every other consumer of `appkit.MetricsConfig` carries the risk unless it repeats that check.

## Fix

- [ ] In `validate`, reject `(BasicAuthUser == "") != (BasicAuthPass == "")` with `errInvalidMetricsConfig`. The fully empty pair keeps its `AllowUnauthenticated` path.
- [ ] Pin it with a table test: empty pair without the allowance (already rejected), half pair either way (new), full pair (ok).

## To verify

The two half-pair rows are red before the change and green after; `go test ./...` in the root module.

💘 Generated with Crush
