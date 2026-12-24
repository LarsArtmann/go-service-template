<!--
repo: Artmann-Technologies/docs-gates
title: "freshness: substring token matches let a longer word count (BLOCKED for block), and one new living line can flip old items to UNHARVESTED"
filed: Artmann-Technologies/docs-gates#21 (https://github.com/Artmann-Technologies/docs-gates/issues/21)
-->

> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; I picked it from the candidate list on 2026-12-24 and have not read the body yet. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**: `tokenDFOver` and `lineMatchesKey` test `strings.Contains(line, token)`, so a longer word satisfies a token: a TODO row with the status `BLOCKED` counts for `block`, a header that quotes `--state open` counts for `state`. When such a line is the eighth, the token turns generic and every older item that leaned on it goes UNHARVESTED. **Ask: match tokens at word boundaries, then re-measure `GenericDF`.**

## Symptom

LarsArtmann/go-service-template, binary `0893fc4`, 2026-12-22. One TODO row and one header line were added; three old report items changed verdict:

| Tree   | New living line                                  | `docs-gates freshness . --explain-item`                                                |
| ------ | ------------------------------------------------ | -------------------------------------------------------------------------------------- |
| before | none (`4a851b6`)                                 | `block DF=7 DISTINCTIVE`, `edge DF=1`: item 26 of the 2026-12-16 report is `harvested` |
| after  | TODO row 42, status `BLOCKED`                    | `block DF=8 generic`: the same item is `UNHARVESTED`                                   |
| before | none (`4a851b6`)                                 | `state DF=7 DISTINCTIVE`: two "state DB" items are `harvested`                         |
| after  | TODO header quoting `gh issue list --state open` | `state DF=8 generic`: both items are `UNHARVESTED`                                     |

`docs-gates run .` went from 3 to 6 unharvested items, and back to 3 after the header stopped quoting the flag and item 26 got a real fix. The `block` case happened to be a true positive (item 26 was never routed); the two `state` cases were false (TODO row 21 covers them).

## Root cause (source)

`0893fc4`:

```go
// internal/docsfreshness/corpus.go:207
func tokenDFOver(lines []string) func(string) int {
	return func(token string) int {
		n := 0

		for _, line := range lines {
			if strings.Contains(line, token) {
				n++
			}
		}

		return n
	}
}
```

```go
// internal/docsfreshness/tokens.go:80
func lineMatchesKey(token, key, rawLine, squashedLine string) bool {
	if strings.Contains(rawLine, token) {
		return true
	}

	return len(key) >= MinTokenLen && strings.Contains(squashedLine, key)
}
```

The comment above `tokenDFOver` records that genericity stays on raw substring counts because `GenericDF = 8` was tuned against them on 2026-09-22. That is a reason to re-measure after a change, not a reason for `BLOCKED` to count as `block`.

## Fix

- [ ] Count and match a token in the raw line only at token boundaries (the tokenizer's `[a-z0-9][a-z0-9._-]*` already defines a token); keep the squash arm for hyphen and space variants.
- [ ] Re-measure `GenericDF` on the fleet corpora before and after (the audit-all count per repo).
- [ ] Pin with a test: a living line `| 42 | ... | BLOCKED |` does not raise `df("block")`.

## To verify

In a copy of LarsArtmann/go-service-template at `c58140b`, `docs-gates freshness . --explain-item "edge"` prints `block DF=7 DISTINCTIVE`; a living line that quotes `--state open` leaves `state` below the generic threshold and the two "state DB" items `harvested`.

💘 Generated with Crush
