<!--
repo: LarsArtmann/SKILLS
title: "docs-health annotate: no mode for bullets and list sub-bullets, so those annotations get hand-rolled"
filed: LarsArtmann/SKILLS#12 (https://github.com/LarsArtmann/SKILLS/issues/12)
-->

> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; I picked it from the candidate list on 2026-12-24 and have not read the body yet. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**: `rows` handles table rows, `prose` numbered items, `status-items` numbered, table and checkbox lines. Nothing matches a `-` bullet or a sub-bullet under a numbered item, which is where a status report puts its findings. Those lines get annotated by hand, against the skill's own "do not hand-roll" rule, and one of my hand annotations failed the gate on 2026-12-22. **Ask: a bullet mode with the same spec grammar, or a documented hand form.**

## Symptom

Two status reports in LarsArtmann/go-service-template, 2026-12-22: six inline corrections on the 15:18 report, five of them hand-written because the lines were a blockquote bullet and two sub-bullets. One hand annotation was refused by the gate:

```
A/evidence: docs/status/2026-12-22_15-18_...status.md:99: struck item with no verdict marker
```

The strike was right; the verdict phrase was not the canonical one (`done — <evidence>`). The two annotations that went through the tool (`prose`, item c2 of that report and item 26 of the 2026-12-16 report) needed no such repair.

## Root cause (source)

`docs-health/assets/annotate.go` at `b45e8a3`. `prose` recognizes numbered item heads only:

```go
// :239
reProseItemHead    = regexp.MustCompile(`^(\s*)(?:\d+\.|\*\*\d+\.\*\*)\s`)
```

and the dispatch (`:70-76`) offers `rows`, `prose`, `status-items` and `emit-keys`. `docs-health/SKILL.md:298` says "Tooling (do not hand-roll)" and does not name the shape a hand annotation must have.

## Fix

- [ ] Accept `-` and `*` bullets, with or without a `>` quote prefix, as items in `prose`: keyed by number in list order plus a `@substring` when a list restarts; strike the bullet's span and print the marker after its last line.
- [ ] Until then, document the hand form in `SKILL.md`: `~~<original>~~ done — <evidence>`, strike and verdict on the same line.

## To verify

`self-test` gains a bullet fixture and a quoted-bullet fixture; `docs-gates annotate` accepts the output on a real report.

💘 Generated with Crush
