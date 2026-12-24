<!--
repo: LarsArtmann/SKILLS
title: "docs-health annotate: prose puts the verdict after the first physical line of a multi-line item"
filed: LarsArtmann/SKILLS#13 (https://github.com/LarsArtmann/SKILLS/issues/13)
-->

> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; I picked it from the candidate list on 2026-12-24 and have not read the body yet. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**: `annotate.go prose` strikes the item's first physical line and prints the verdict right there, then strikes the continuation lines one by one. On an item that wraps over four lines the reader meets `done — ...` in the middle of its first sentence and the rest of the sentence after it. **Ask: strike the whole span and print the verdict once, after its last line.**

## Symptom

`go run ./assets/annotate.go prose --dry-run <report> "## c)" '2:v:Answered ...'` on a four-line item (`b45e8a3`, 2026-12-22):

```
DRY ... item 2 (lines 142-145):
  - 2. Whether go-appkit #107 ("httpx: writeResult sets Content-Type after
  + 2. ~~Whether go-appkit #107 ("httpx: writeResult sets Content-Type after~~ done — Answered 2026-12-22 17:11 CET, ...
  -    WriteHeader, so success responses lose the JSON type") reaches this
  +    ~~WriteHeader, so success responses lose the JSON type") reaches this~~
  -    template's `GET /api/status` at httpx v0.3.0. Noticed in the issue list;
  +    ~~template's `GET /api/status` at httpx v0.3.0. Noticed in the issue list;~~
  -    a `curl -sI` on a booted binary settles it (f10).
  +    ~~a `curl -sI` on a booted binary settles it (f10).~~
```

The landed form is in `docs/status/2026-12-22_15-18_upstream-candidates-survey-appkit-ui-leg-pin-fix-self-review-status.md` of LarsArtmann/go-service-template (lines 142 to 145 at `e6d8a86`): a struck line, the verdict, then three struck fragments of the same sentence.

## Root cause (source)

`docs-health/assets/annotate.go:501` (`proseRun`, `b45e8a3`). The head line is rebuilt as `~~<rest of line>~~ <marker>`:

```go
// :575
new = m[1] + m[2] + "~~" + m[3] + "~~ " + marker
```

and the span that follows (`spanEnd`, `:558-565`) is walked afterwards, each line struck on its own:

```go
// :582
for j := i + 1; j < spanEnd; j++ {
	...
	struck := cm[1] + "~~" + cm[2] + "~~"
```

The marker is never moved past the span.

## Fix

- [ ] For an item with continuation lines: open the strike on the head line, close it on the last line, print the marker after that line.
- [ ] Keep the single-line form as it is.
- [ ] Pin both shapes in `self-test`.

## To verify

`annotate.go self-test` is green; a dry run on a wrapped item shows one strike and the verdict once, after it; `docs-gates annotate` reads the item as resolved.

💘 Generated with Crush
