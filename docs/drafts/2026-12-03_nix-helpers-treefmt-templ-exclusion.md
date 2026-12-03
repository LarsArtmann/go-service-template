> [!NOTE]
> This filing was drafted by GLM-5.3-Flash via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## TL;DR

The `go-standard` module enables treefmt's goimports/gofumpt for every consumer while also shipping `checks.templ-freshness`, which fails unless every committed `*_templ.go` file is byte-identical to raw `templ generate` output. Because templ's generator emits its imports as two lines and goimports merges them, any repo that lets treefmt touch generated files drifts on every regen and the freshness gate stays red. The module should exclude `*_templ.go` from gofumpt and goimports by default (keeping treefmt-nix's default `vendor/*` exclude, which an explicit list replaces).

## Problem

At HEAD `7309f0df9da1920cd9d60e355c7fb7e562ca53b6` of `LarsArtmann/go-nix-helpers`, `modules/go-standard.nix`:

- The freshness oracle diffs committed vs. regenerated files and fails on any difference:
  - `modules/go-standard.nix:1933` — `if ! cmp -s "$f" "$TMPDIR/committed/$f"; then`
  - `modules/go-standard.nix:1939` — `echo "go-standard templ-freshness: committed *_templ.go differs from templ generate output — regenerate and commit:" >&2`
- The treefmt wiring enables goimports/gofumpt but sets no `excludes` anywhere, so nothing shields generated files:
  - `modules/go-standard.nix:1962` — `goimports.enable = lib.mkDefault cfg.enableGoimports;`
  - `modules/go-standard.nix:1961` — `gofumpt.enable = lib.mkDefault cfg.enableGofumpt;`

A consumer (e.g. `LarsArtmann/go-service-template`) must carry its own `programs.gofumpt.excludes`/`programs.goimports.excludes` lists — `[ "vendor/*" "*_templ.go" ]` — to stay green; without it, goimports merges templ's two import lines, the next `templ generate` un-merges them, and `templ-freshness` fails forever. The default should live in the module, not be re-discovered per repo.

Related but weaker ask: #1 (per-formatter excludes passthrough) gives consumers an escape hatch; this issue asks for the safe default itself.

## Minimal change

In `modules/go-standard.nix`, inside the `treefmt.programs` block:

```nix
gofumpt.enable = lib.mkDefault cfg.enableGofumpt;
# templ's generated output is byte-oracle-governed (templ-freshness);
# no formatter may rewrite it.
gofumpt.excludes = [ "*_templ.go" ];
goimports.enable = lib.mkDefault cfg.enableGoimports;
# treefmt-nix's default `vendor/*` exclude is replaced by any explicit
# list, so it must ride along.
goimports.excludes = [
  "vendor/*"
  "*_templ.go"
];
```

(Plain list options merge with consumer additions, so this stays override-friendly.)

## Source

Template repo where the failure and workaround were observed: https://github.com/LarsArtmann/go-service-template (see its `flake.nix` `treefmt` block, lines 46–64).

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
