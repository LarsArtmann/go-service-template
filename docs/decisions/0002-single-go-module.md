# ADR 0002: One Go module, no sub-modules

- Status: accepted 2026-12-31
- Scope: this archetype's Go module layout; adopters inherit it and re-run
  the gate on their own domain before splitting

## Context

`go-service-template` ships one `go.mod` at the root: one `cmd/app` binary,
five production packages under `internal/` (`app`, `api`, `brand`,
`routing`, and `events` behind the `events` build tag), the `routingtest`
test double, and `views`, all inside the
`github.com/example/go-service-template` module. There is no `go.work`, no
second module, and no private Go dependency (`go.mod` pulls only public
GitHub modules through the proxy; the flake uses `go-standard`'s default
`vendorHash` path, not `mkPreparedSource`).

The go-modularize Unix gates were applied to every candidate boundary:

| Gate       | Finding on this repo                                                                                                     |
| ---------- | ------------------------------------------------------------------------------------------------------------------------ |
| Purpose    | Each package has one verb, but each is also a layer of one binary, not a standalone domain module                        |
| Payoff     | No pipe payoff (no external consumer; the only consumer is the binary itself). No committed policy ceiling on root size  |
| Direction  | Dependencies already run one way: `cmd` → `app` → `api`/`brand`/`views`/`routing`; `internal/` enforces visibility       |
| Surface    | `routing.Registrar` is the only exported seam; everything else is `internal/`                                            |
| Solo build | `GOWORK=off go build ./...` and `go test ./... -race` are green; there is only one module to build                       |

Gate 2 fails in both currencies: there is no named consumer outside the
binary, and there is no committed size or ownership policy the split would
advance. Splitting would add `go.mod` upkeep, cross-module version pins and
`replace` wiring for a repo whose entire point is to be cloned and renamed
by an adopter.

## Decision

Keep a single Go module. Packages stay on responsibility boundaries
(`internal/app`, `internal/api`, `internal/brand`, `internal/routing`,
`internal/events`, `views`) and rely on Go's package/`internal` visibility
instead of module edges.

The two build-tag legs (`internal/events` and the `events_off.go` pair)
remain the only optional compilation units; they are not module candidates
because both compile into the same binary's graph.

## Consequences

- Zero `go.mod` / `go.work` coordination burden for adopters; the README
  rename flow touches one module path.
- `internal/` is an import wall, not an accountability wall: sibling
  packages can still import each other freely, which is acceptable at this
  size and is policed by review and the structure linter.
- A future domain surface added by an adopter (e.g. a second binary or a
  public SDK) is the trigger to re-run the gate, not this template.

## Alternatives considered

- **Split `internal/routing` and `internal/brand` into modules.** Rejected:
  the routing interface is a 3-line seam whose lifetime ends when upstream
  go-appkit #142 lands; a module for it would outlive its reason.
- **A `go.work` root plus per-package modules.** Rejected: no independent
  versioning or ownership exists to justify it; CI would need workspace
  plumbing for zero isolation gain.
- **Move `internal/api` to a public package for adopters.** Rejected: an
  adopter renames and rewrites the module path; a public package would
  freeze a contract before the first real domain exists.

## What would reopen it

- A second repository consuming a package from this one (pipe payoff).
- A committed size/ownership/CI policy that the root module demonstrably
  violates (policy payoff).
- A second binary or deployable that must version independently.
- A private dependency added to the module graph (then the
  `nix-private-go-repos` pattern applies, not a module split).

Any of these reopens the decision by superseding this ADR.
