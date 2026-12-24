<!--
repo: LarsArtmann/go-structure-linter
title: agent-config: v0.11.5 counts a newline-terminated AGENTS.md one line too many; the fix (57737fb6) is in no tag
filed: LarsArtmann/go-structure-linter#22 (https://github.com/LarsArtmann/go-structure-linter/issues/22)
-->

> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; I picked it from the candidate list on 2026-12-24 and have not read the body yet. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**: at v0.11.5 the agent-config rule counts lines with `len(strings.Split(content, "\n"))`, so a file that ends with a newline reads one line over: an `AGENTS.md` with exactly 220 lines reports `221 lines (maximum: 220, excess: 1)`. Master fixed this in `57737fb6` (2026-11-23), but no tag contains that commit and BuildFlow pins v0.11.5 twice, so every consumer sitting exactly at its budget fails the step. **Ask: cut a tag that contains `57737fb6`.**

## Symptom

LarsArtmann/go-service-template at `0546c14`: `AGENTS.md` has 220 lines (`awk 'END {print NR}'` prints 220, `wc -l` prints 220, the last byte is a newline).

```
$ buildflow -s go-structure-linter --format finding     # embeds v0.11.5
"message": "AGENTS.md has 221 lines (maximum: 220, excess: 1). AGENTS.md must be SHORT ..."
exit 69

$ go-structure-linter /home/lars/projects/go-service-template   # 80eddf72, master
Summary: total=0 critical=0 high=0 medium=0 low=0
```

Same file, two binaries, two verdicts (both run 2026-12-24 13:20 CET).

## Root cause (source)

Tag `v0.11.5` (`3c9cace4`), `internal/rules/agent_config_rule.go:103`:

```go
lineCount := len(strings.Split(string(content), "\n"))
```

A trailing newline yields one empty final element. Master has the fix in `modules/checks/core.go:84` (`CountLines`, `57737fb6`): `strings.Count(content, "\n")`, plus one only when the content does not end with a newline, with a comment that names this exact false positive.

`git tag --contains 57737fb6` prints nothing; the newest tags are the `v0.11.5` module tags.

BuildFlow pins the old code twice, at `4f3b719e3`: `flake.nix:126` (`?ref=refs/tags/v0.11.5`) and `go.mod:72-76` (`go-structure-linter v0.11.5 // indirect`, the SDK the step imports).

## Fix

- [ ] Cut the next tag from master (`57737fb6` is 32 commits past `v0.11.5`; master is 48).
- [ ] BuildFlow moves `flake.nix:126` and the four `go.mod` lines to that tag; the consumer's excess line disappears without an edit to its `AGENTS.md`.

## To verify

- `go-structure-linter --output json <repo>` on a repo whose `AGENTS.md` has exactly `MaxLines` newline-terminated lines: no line-count finding for `AGENTS.md`.
- The same file with one more line still reports, excess 1.

💘 Generated with Crush
