> [!NOTE]
> This filing was drafted by GLM-5.3-Flash via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[2026-12-03 23:40 CET]`

## TL;DR

The nested modules `adapters/cqrslite` and `listeners/otel` (and `examples/sse`) are unresolvable for any consumer: their go.mod files carry local `replace` directives and the remote has no tags for those module paths, so `go get` fails and they are only usable inside this repo. The ask: tag the nested modules so fleet consumers can depend on them directly.

## Problem

Re-verified at HEAD `75a1a8c` (2026-12-03). All nested go.mod files end with a local replace:

- `adapters/cqrslite/go.mod:52`: `replace github.com/LarsArtmann/go-business-rules/v2 => ../..`
- `listeners/otel/go.mod:38`: `replace github.com/LarsArtmann/go-business-rules/v2 => ../..`
- `examples/sse/go.mod:21`: `replace github.com/LarsArtmann/go-business-rules/v2 => ../..`

`git ls-remote --tags origin | grep 'cqrslite\|otel'` returns nothing: no tag exists for `github.com/LarsArtmann/go-business-rules/adapters/cqrslite` or `.../listeners/otel`, so module path resolution fails for any external consumer (the replace directives are ignored outside the main module). This is the lib's own open ROADMAP question, and it blocks exactly the consumer an adopter with an events skeleton would want: the validation-events → go-cqrs-lite bridge.

## Minimal change

```bash
# remove nothing: replaces are ignored downstream; just tag (and add tag-push CI)
git tag adapters/cqrslite/v0.1.0 listeners/otel/v0.1.0
git push origin adapters/cqrslite/v0.1.0 listeners/otel/v0.1.0
```

Then `go get github.com/LarsArtmann/go-business-rules/adapters/cqrslite` resolves without any replace hack.

## Source

- https://github.com/LarsArtmann/go-service-template/tree/master/docs/review/libs — report `go-business-rules.md`

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
