> [!NOTE]
> This filing was drafted by GLM-5.3-Flash via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[2026-12-03 23:30 CET]`

## TL;DR

Standalone error documents rendered by `renderDocumentShell` emit a `<head>` with no stylesheet at all, while every errorpage component is styled exclusively with Tailwind utility classes — so every standalone 404/5xx document (and appkit's fragment 404, which shares the classes with no shell CSS either) renders as unstyled HTML in every consumer without its own Tailwind pipeline. The lib should embed a compiled `errorpage.css` and wire it into the document shell so standalone error documents are styled by construction.

## Problem

`errorpage/handler.go:318-321` (HEAD `d20c9aab`):

```go
func renderDocumentShell(ctx context.Context, title, lang string, content templ.Component) ([]byte, error) {
	shell := templ.ComponentFunc(func(_ context.Context, bw io.Writer) error {
		prologue := fmt.Sprintf(
			`<!DOCTYPE html><html lang="%s"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0"><meta name="robots" content="noindex"><title>%s</title></head><body>`,
```

No `<link>`/`<style>` anywhere in the shell (`grep '<style\|<link\|stylesheet' errorpage/handler.go` → empty); the errorpage package has no `go:embed` at all (only `layout/embed.go:13` htmx.min.js and `layout/embed.go:23` `styles/*.css`, which the errorpage package does not consume) and no `errorpage/static/` directory. The markup it wraps is Tailwind-only, e.g. `errorpage/notfound404.templ:38` (`utils.Class(...)` with `text-…`/`bg-…` utilities), so without compiled CSS the document is semantically correct but visually bare. Downstream, appkit compounds this by serving the fragment form: `errorpages/errorpages.go:175` calls `errorpage.WriteNotFound404` (not the `...Document` variant), so the default preset 404 ships the same class-laden markup with neither shell nor CSS.

## Minimal change

```go
// errorpage/embed.go
package errorpage

// Compiled once per release via the repo's Tailwind pipeline (nix run .#css),
// scanning errorpage/*.templ plus its layout/utils imports.
//
//go:embed static/errorpage.css
var errorpageCSS string
```

Then in `renderDocumentShell`, inject it nonce-aware into the prologue:

```go
`<style%s>` + errorpageCSS + `</style>` // %s = ` nonce="..."` when a nonce is on the ctx
```

(or a `<link rel="stylesheet" href="/_errorpage/errorpage.css">` served from a tiny mounted route). One lib-side change styles standalone 404/5xx documents for every consumer, appkit or not.

## Source

https://github.com/LarsArtmann/go-service-template/tree/master/docs/review/libs — report: `templ-components.md` (gap 1)

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
