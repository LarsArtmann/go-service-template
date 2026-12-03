> [!NOTE]
> This filing was drafted by GLM-5.3-Flash via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[2026-12-03 23:30 CET]`

## TL;DR

The zero-config dashboard loads Tailwind from the Play CDN (`cdn.tailwindcss.com`) and there is no embedded baseline stylesheet to fall back to, so every default `/health` page carries a third-party, CSP-hostile script dependency; additionally `embeddedSDKHandler` serves the Datastar SDK at an unversioned URL under `max-age=86400` with no ETag, so SDK updates can serve stale for up to a day with no revalidation path. The lib should embed a compiled baseline CSS as the `CSSPath == ""` default and add ETag/304 (and a versioned src) to the SDK handler.

## Problem

Two independent issues, both at HEAD `242f0b3a`:

1. Play CDN default, no embedded CSS. `view.templ:176-192`:

```templ
	if data.CSSPath == "" {
		...
			<script src="https://cdn.tailwindcss.com"></script>
			<script>
				tailwind.config = {
					darkMode: 'class'
				}
			</script>
		...
	}
```

The only non-CDN escape is `WithCSSPath` (`options.go:448`), which requires the consumer to run a Tailwind pipeline. The repo embeds no stylesheet at all — its only `go:embed` is `favicon.go:8`. The Play CDN is a dev tool by Tailwind's own labeling, injects a runtime `<style>` (needs `style-src 'unsafe-inline'` under CSP), and makes the fleet's `/health` page depend on a third party.

2. Unversioned, unvalidated SDK cache. `handlers.go:353-365`:

```go
func (d *Dashboard) embeddedSDKHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		...
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		writeBody(w, dstarstatic.Bytes())
	})
}
```

The URL is unversioned (`routes.go:43`: `DatastarJS: "/health/datastar.js"`), there is no `ETag`/`If-None-Match` handling anywhere in `handlers.go` (grep count: 0), and `max-age=86400` means a browser that loaded the SDK before a release can keep running the old bundle for 24 hours with no revalidation.

## Minimal change

```go
var sdkETag = fmt.Sprintf(`"%x"`, sha256.Sum256(dstarstatic.Bytes()))

// in the handler, before writing the body:
if r.Header.Get("If-None-Match") == sdkETag {
	w.WriteHeader(http.StatusNotModified)
	return
}
w.Header().Set("Etag", sdkETag)
w.Header().Set("Cache-Control", "public, max-age=86400")
```

and for the stylesheet: embed a compiled baseline (`//go:embed static/baseline.css`, built by the repo's Tailwind pipeline scanning the dashboard's own templates) and, when `data.CSSPath == ""`, emit `<link rel="stylesheet" href="{Routes.Health}/baseline.css">` served from an embedded handler — the same shape the SDK embed already uses — instead of the Play CDN `<script>`.

## Source

https://github.com/LarsArtmann/go-service-template/tree/master/docs/review/libs — report: `go-health-dashboard.md` (gaps 2-3, Risks)

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
