> [!NOTE]
> This filing was drafted by GLM-5.3-Flash via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[2026-12-03 23:40 CET]`

## TL;DR

`Replay` and `ReplayFiltered` return only `(int, error)`, so any mediator that needs the replayed events (e.g. for subscribe-before-replay exactly-once dedup) must reimplement the store-read + send loop itself instead of calling the library's replay helper. The ask: return the replayed events/IDs from `Replay`/`ReplayFiltered`, or accept a per-event callback.

## Problem

Re-verified at HEAD `d155665` (2026-12-03).

- `replay.go:38-40`: `// Returns the number of events replayed, or an error if the store fails or` / `// writing fails.` / `func Replay(stream *Stream, store EventStore, lastID EventID) (int, error) {`
- `replay.go:81-86`: `func ReplayFiltered(` ... `) (int, error) {` — same shape.

The consumer cost is real: go-appkit's realtime handler hand-rolls the loop (`realtime/handler.go:193-247`) because it needs the replayed IDs for exactly-once dedup after subscribing, and every future fleet mediator faces the same fork.

## Minimal change

```go
// replay.go — surface what was replayed so callers don't re-implement the loop
func Replay(stream *Stream, store EventStore, lastID EventID, onEvent func(Event) error) (int, error)
// or a data variant:
func ReplayEvents(store EventStore, lastID EventID) ([]Event, error)
```

## Source

- https://github.com/LarsArtmann/go-service-template/tree/master/docs/review/libs — report `go-sse.md` (Gap #3)

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
