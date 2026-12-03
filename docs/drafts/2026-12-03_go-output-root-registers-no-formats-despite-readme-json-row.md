> [!NOTE]
> This filing was drafted by GLM-5.3-Flash via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[2026-12-03 23:40 CET]`

## TL;DR

A binary importing only the go-output root module gets an empty renderer registry: root registers no formats, yet the README format table claims `json` is served at root. Real casualty: cmdguard imports only root and defaults to `FormatTable`, so `OutputTable` fails with `ErrUnsupportedFormat` for cmdguard's own default format. The ask: register a stdlib-only JSON table marshaler in root (or correct the README row to `serialization`).

## Problem

Re-verified at go-output HEAD `d5aa4bd` and cmdguard HEAD `3ba72ce` (2026-12-03).

- `render_tabledata.go:37-39` (go-output): `// All format renderers (Markdown, Tree, CSV, JSON, etc.) self-register from` / `// their respective sub-modules via init(). Root provides the registry but` / `// registers no format itself.`
- `serialization/json.go:18-20` (go-output): `func init() {` ... `output.RegisterTableMarshaler(output.FormatJSON, renderJSONTable)` — JSON registration lives in a submodule, not root.
- `README.md:253` (go-output): `| `json`     |  ✅   |  ✅  |  ✅   | root          | Shape-agnostic serialization                            |` — claims root serves json.
- cmdguard: all 7 non-test import sites are root-only (`cli.go:15`, `cli_errors_json.go:12`, `cli_output.go:7`, `config_explain.go:15`, `output.go:10`, `examples/taskctl/commands.go:9`, `examples/taskctl/main.go:42`, each `output "github.com/larsartmann/go-output"`), and `pkg/cmdguard/v5/output.go:26` defaults `Format: output.FormatTable`. No blank submodule import exists anywhere in cmdguard, so its default format hits an empty registry and `--output` help lists zero formats.

Static analysis; runtime behavior not executed in this pass.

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
