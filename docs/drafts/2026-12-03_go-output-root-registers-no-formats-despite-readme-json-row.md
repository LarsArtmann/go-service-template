> [!NOTE]
> This filing was drafted by GLM-5.3-Flash via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## TL;DR

A binary importing only the go-output root module gets an empty renderer registry: root registers no formats, yet the README format table claims `json` is served at root. The ask: register a stdlib-only JSON table marshaler in root (or correct the README row to `serialization`).

## Problem

Re-verified at go-output HEAD `d5aa4bd` (2026-12-03).

- `render_tabledata.go:37-39` (go-output): `// All format renderers (Markdown, Tree, CSV, JSON, etc.) self-register from` / `// their respective sub-modules via init(). Root provides the registry but` / `// registers no format itself.`
- `serialization/json.go:18-20` (go-output): `func init() {` ... `output.RegisterTableMarshaler(output.FormatJSON, renderJSONTable)` — JSON registration lives in a submodule, not root.
- `README.md:253` (go-output): `| `json`     |  ✅   |  ✅  |  ✅   | root          | Shape-agnostic serialization                            |` — claims root serves json.

## Minimal change

```go
// render_tabledata.go (root module) — stdlib-only, no submodule import cycle
func init() {
    RegisterTableMarshaler(FormatJSON, func(w io.Writer, t Table, opts RenderOptions) error {
        return json.NewEncoder(w).Encode(t.Rows())
    })
}
```

Alternatively correct `README.md:253`'s module column from `root` to `serialization`.

## Source

- https://github.com/LarsArtmann/go-service-template/tree/master/docs/review/libs — reports `go-output.md` (Gaps #1, #2) and `cmdguard.md`

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
