> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**: `go-mod-normalize` canonicalizes the live `go.mod` (it writes the downgraded `go` directive first), learns only afterwards that a dependency floor forbids the downgrade, and restores the file. `go-generate` and `govalid-generate` run inside that window, read `go 1.27` instead of `go 1.27.4`, and fail with `go: updates to go.mod needed`, which turns `buildflow --fix` into exit 69 on an otherwise clean repo. The ask: decide the downgrade on a copy (`-modfile` or a temp file), or make every Go-reading step wait for the normalizer.

## Symptom

LarsArtmann/go-service-template at 7ff6c8e (`go 1.27.4`; `go mod tidy -diff` empty before and after). `buildflow --fix` on a clean tree, three runs out of three:

```
go-mod-update 1.6s
go-mod-tidy 100ms
go-mod-normalize 256ms
WARN  go directives in .../go.mod kept: downgrade is not dependency-floor-safe (go mod tidy -diff: )
go> go: updates to go.mod needed; to update it:
go>     go mod tidy
go-tool-run 126ms
go-generate: tool go failed during execution: [infrastructure:cmd.stream] wait for go: exit status 1
govalid> govalid: err: exit status 1: stderr: go: updates to go.mod needed; to update it:
govalid-generate: tool govalid failed during execution: [infrastructure:cmd.stream] wait for govalid: exit status 1
BuildFlow failed  ... exit 69
```

Each step passes alone (`buildflow -s go-generate`, `buildflow -s govalid-generate`). A 10 ms md5 watcher on `go.mod` during the run shows what they saw:

```
12:02:54.341 go.mod 90c6bf6aa3bd78e7a9e460b87001c009 lines=200
12:02:57.894 go.mod dc140fab922773b280d5ba7942f3e811 lines=200
12:02:58.035 go.mod 90c6bf6aa3bd78e7a9e460b87001c009 lines=200
12:02:58.168 go.mod dc140fab922773b280d5ba7942f3e811 lines=200
12:02:58.352 go.mod 90c6bf6aa3bd78e7a9e460b87001c009 lines=200
```

The two states differ in one line, `go 1.27.4` versus `go 1.27`. buildflow `ff4aaa4`, Go 1.27.4, 2026-11-26.

## Root cause (source)

`tools/gomod/module_2.go:166` (7aff44cc3, identical at ff4aaa4): `normalizeGoDirectiveFile` hands the live path to the canonicalizer and consults the dependency-floor gate only through its result:

```go
// tools/gomod/module_2.go:178
res, canonErr := gvafix.CanonicalizeGoMod(ctx, goModPath, gvafix.CanonicalizeOptions{
	DryRun:             r.Config.DryRun,
	StripToolchain:     true,
	InstalledToolchain: gvasurface.GoVersion(installed.String()),
	RespectPatchFloor:  r.Config.RespectPatchFloor,
}, nil)
```

```go
// tools/gomod/module_2.go:190
case res.HeldBackByDepFloor:
	r.Logger.Warnf("go directives in %s kept: downgrade is not dependency-floor-safe (go mod tidy -diff: %.200s)", ...)
```

So the file on disk holds the downgraded directive while `go mod tidy -diff` decides, and "kept" means "restored". Nothing orders `go-generate`, `govalid-generate` or `go-tool-run` after that window.

Two more observations from the same repo:

- With `tool_options.go-version-auto-configure.respect_patch_floor: true` the window is still open (one write/restore pair of 124 ms per run instead of two) and the same "kept" line is logged. `model/config.go:116-123` documents the flag as consumed by both rewriters "so a pinned floor survives every pipeline"; for a patch-form directive the installed toolchain satisfies, the probe could be skipped outright.
- `go-mod-update` and `go-mod-tidy` both report `rewrote: go.sum` in every `--fix` run: the update adds about 70 `/go.mod` checksum lines and the tidy removes them again. The end state is consistent; the two steps just undo each other every time.

## Fix

- [ ] Decide the downgrade on a copy: run the canonicalizer and the `go mod tidy -diff` gate against a temp file or through `-modfile`, and write `go.mod` once, only when the downgrade is accepted.
- [ ] Or, as a second layer, declare `go-mod-normalize` as a dependency of every step that loads Go packages (`go-generate`, `govalid-generate`, `go-tool-run`, the lint and test lanes), so none reads `go.mod` while it can change.
- [ ] With `respect_patch_floor: true` and a satisfied patch-form directive, skip the probe.

## To verify

- The watcher above shows a single `go.mod` state for a whole run on a repo whose dependency floor sits above the downgraded directive.
- `buildflow --fix` on that repo ends exit 0, ten runs out of ten.
- A repo whose downgrade is accepted still gets its rewrite (the existing normalize tests).

💘 Generated with Crush
