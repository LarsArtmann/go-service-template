> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## TL;DR

When a debounce timer has already fired, `Debounce`, `Flush` and `Stop` still call `done()` after `timer.Stop()` returned `false`, so the running callback decrements a second time and the process dies with `panic: sync: negative WaitGroup counter`. **Ask: call `done()` only when `timer.Stop()` returned `true`.**

## Problem

Verified at `3c074ad`: `debouncer.go` is the same blob (`c8fe6b99`) as in the tagged `v2.4.3` and `v2.5.0`. A daemon built on `v2.4.3` died with this (journal, 2026-12-04 22:20:46):

```
panic: sync: negative WaitGroup counter
goroutine 512445 [running]:
sync.(*WaitGroup).Add(0x61b451eee58, 0xffffffffffffffff)
        sync/waitgroup.go:118 +0x23a
sync.(*WaitGroup).Done(...)
        sync/waitgroup.go:156
github.com/larsartmann/go-filewatcher/v2.(*baseDebouncer).done(...)
        github.com/larsartmann/go-filewatcher/v2@v2.4.3/debouncer.go:77
github.com/larsartmann/go-filewatcher/v2.(*Debouncer).Debounce.func1.1()
        github.com/larsartmann/go-filewatcher/v2@v2.4.3/debouncer.go:154 +0x10a
created by time.goFunc
        time/sleep.go:182 +0x2d
```

The frame is the deferred `done()` of the timer callback. Each timer gets one `add()` (`debouncer.go:135`) and must get exactly one `done()`: from its callback, or from the code that cancels it before it fires. The cancelling code cannot tell which case it is in:

```go
// debouncer.go:82-87
func (b *baseDebouncer) stopTimer(timer *time.Timer) {
	if timer != nil {
		timer.Stop()
		b.done()
	}
}
```

`timer.Stop()` returns `false` once the timer fired. Its callback goroutine has started or is about to start, and it calls its own `done()`. The return value is dropped here and at `debouncer.go:166` (`Flush`), `:182` (`Stop`) and `:263` (`GlobalDebouncer.Flush`).

The interleaving, for one key:

1. The timer for key K fires. Its callback goroutine has started but has not taken `base.mu`. The entry for K is still in `entries`, because the callback removes it only after it gets the mutex (`debouncer.go:144-145`).
2. `Debounce(K, ...)` takes `mu`, finds the old entry (`:131`) and `stopTimer` calls `done()` although `Stop()` returned `false`: counter 1 to 0. Then `add()`: 0 to 1, and the new entry is stored (`:155`).
3. The callback takes `mu`, `delete(d.entries, key)` removes the new entry, `fn` runs, and the deferred `done()` (`:142`) brings the counter to 0.
4. The new timer, no longer in `entries`, fires and its deferred `done()` hits 0: the panic above. With other keys pending the counter is only off by one and a later `done()` panics.

`Stop()` reaches it the same way: the library's own loop goroutine calls `Debounce` (`watcher_internal.go:183`) and `Close()` calls `Stop()` from the caller's goroutine (`watcher.go:835` at `v2.4.3`). The journal does not show which of the two raced in the daemon; both are reproduced below.

Reproducer (Go 1.27.4, linux/amd64, `v2.4.3`; the daemon runs a 60s delay, 1µs only compresses time):

```go
package main

import (
	"time"

	filewatcher "github.com/larsartmann/go-filewatcher/v2"
)

func main() {
	d := filewatcher.NewDebouncer(time.Microsecond)
	key := filewatcher.NewDebounceKey("k")
	events := make(chan struct{})

	go func() { // one event at a time, like the watch loop's select
		for {
			events <- struct{}{}
		}
	}()

	go func() {
		for range events {
			d.Debounce(key, func() {})
		}
	}()

	time.Sleep(10 * time.Second)
}
```

`go run .` with this file panicked in 3 of 3 runs; prebuilt, 10 of 10 runs within 25ms and at most 11,000 `Debounce` calls (counted in a variant of it). Also verified:

- Through the only API the daemon uses, `filewatcher.New` + `WithPerPathDebounce` + `Watch` fed by file writes: 10 of 10 runs within 2,000 writes, 9 with the stack above down to the PC offsets.
- Built with `-race`: 5 of 5 runs panicked, no data race reported. With a 5ms delay: 3 of 3 runs, within about 42,000 calls.
- One `Debounce`, then `Stop()` or `Flush()`: 3 of 3 runs each, on a copy that logs the `false` from `Stop()` right before the panic.

## Why existing alternatives do not cover it

- It is not a data race: `-race` is clean. One `Add` gets two `Done`.
- A caller cannot avoid it. The daemon only sets `WithPerPathDebounce` (`projects-management-automation` `pma-daemon/watcher/watcher.go:110-112`) and reads events. The racing `Debounce` is issued inside the library.
- `debouncer_test.go` has 13 test functions and starts no goroutine, so no test meets a timer that fired before its entry was reset, flushed or stopped.

## Minimal change

```go
// debouncer.go:82-87
func (b *baseDebouncer) stopTimer(timer *time.Timer) {
	if timer != nil && timer.Stop() { // false: the callback goroutine is running and decrements itself
		b.done()
	}
}
```

```go
// debouncer.go:165-171, Debouncer.Flush
	for key, entry := range d.entries {
		if entry.timer.Stop() { // false: the callback goroutine already owns fn and the decrement
			callbacks = append(callbacks, entry.fn)

			d.base.done()
		}

		delete(d.entries, key)
	}
```

```go
// debouncer.go:181-187, Debouncer.Stop
		for key, entry := range d.entries {
			stopped := entry.timer.Stop() // false: the callback goroutine is in flight, wait() below joins it
			delete(d.entries, key)

			if stopped {
				d.base.done()
			}
		}
```

`GlobalDebouncer.Flush` (`debouncer.go:263-264`) takes the same guard and then must not run `callback` itself, because the in-flight callback runs it. Same root cause, one more line: the callback should remove only its own entry (`if d.entries[key] == entry` around `debouncer.go:145`), otherwise it deletes the entry that replaced it and the new timer leaves `entries` untracked.

On a copy of `debouncer.go` with these edits and the matching own-timer check in `GlobalDebouncer`: 5 runs of 15s (18 to 23 million `Debounce` calls each) and 6 runs of 10s `Stop`/`Flush` rounds (1.0 to 1.5 million rounds each) without a panic. The unchanged copy panicked within 5,000 calls.

## Source

Journal of `projects-management-automation.service`, the only `negative WaitGroup counter` line since 2026-12-02 (1 hit in 109,190 lines). Consumer at `8e196062`: `debounce_duration: 60s`, one watch root, so one `Debouncer`.

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
