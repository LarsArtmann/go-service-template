package stars

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// fakeSweeper answers Snapshot's sweeps with scripted results, the last one
// repeating, and counts the calls.
type fakeSweeper struct {
	mu      sync.Mutex
	calls   int
	results []sweepResult
	authed  bool
}

type sweepResult struct {
	snap  *Snapshot
	err   error
	sleep time.Duration
}

func (f *fakeSweeper) Fetch(ctx context.Context) (*Snapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls++
	if f.calls > len(f.results) {
		f.calls = len(f.results)
	}

	result := f.results[f.calls-1]
	if result.sleep > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(result.sleep):
		}
	}

	return result.snap, result.err
}

func (f *fakeSweeper) Authenticated() bool { return f.authed }

func (f *fakeSweeper) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.calls
}

func TestService_SweepsOncePerTTL(t *testing.T) {
	t.Parallel()

	now := testNow
	first := &Snapshot{Owner: "larsartmann", FetchedAt: testNow}
	sweeper := &fakeSweeper{results: []sweepResult{{snap: first}, {snap: first}}}

	service := NewService(sweeper, time.Minute)
	service.now = func() time.Time { return now }

	if _, err := service.Snapshot(t.Context()); err != nil {
		t.Fatalf("first Snapshot() error = %v", err)
	}

	now = testNow.Add(30 * time.Second)
	if _, err := service.Snapshot(t.Context()); err != nil {
		t.Fatalf("Snapshot() inside the TTL error = %v", err)
	}

	if got := sweeper.callCount(); got != 1 {
		t.Fatalf("sweeps inside the TTL = %d, want 1", got)
	}

	now = testNow.Add(2 * time.Minute)
	if _, err := service.Snapshot(t.Context()); err != nil {
		t.Fatalf("Snapshot() past the TTL error = %v", err)
	}

	if got := sweeper.callCount(); got != 2 {
		t.Fatalf("sweeps past the TTL = %d, want 2", got)
	}
}

func TestService_RefreshSweepsRegardlessOfTTL(t *testing.T) {
	t.Parallel()

	first := &Snapshot{Owner: "larsartmann", FetchedAt: testNow}
	second := &Snapshot{Owner: "larsartmann", FetchedAt: testNow.Add(time.Second)}
	sweeper := &fakeSweeper{results: []sweepResult{{snap: first}, {snap: second}}}

	service := NewService(sweeper, time.Hour)

	if got, err := service.Snapshot(t.Context()); err != nil || got != first {
		t.Fatalf("Snapshot() = %v, %v; want the first sweep", got, err)
	}

	got, err := service.Refresh(t.Context())
	if err != nil || got != second {
		t.Fatalf("Refresh() = %v, %v; want a forced second sweep", got, err)
	}
}

func TestService_FailedSweepKeepsTheLastGoodSnapshot(t *testing.T) {
	t.Parallel()

	now := testNow
	good := &Snapshot{Owner: "larsartmann", FetchedAt: testNow}
	cause := errors.New("rate limited")
	sweeper := &fakeSweeper{results: []sweepResult{{snap: good}, {err: cause}}}

	service := NewService(sweeper, time.Minute)
	service.now = func() time.Time { return now }

	if _, err := service.Snapshot(t.Context()); err != nil {
		t.Fatalf("first Snapshot() error = %v", err)
	}

	now = testNow.Add(2 * time.Minute)

	got, err := service.Snapshot(t.Context())
	if !errors.Is(err, cause) {
		t.Fatalf("Snapshot() error = %v, want the sweep's cause", err)
	}

	if got != good {
		t.Errorf("Snapshot() = %v beside the error, want the last good snapshot", got)
	}
}

func TestService_FailedFirstSweepHasNothingToServe(t *testing.T) {
	t.Parallel()

	cause := errors.New("rate limited")
	sweeper := &fakeSweeper{results: []sweepResult{{err: cause}}}

	service := NewService(sweeper, time.Minute)

	got, err := service.Snapshot(t.Context())
	if !errors.Is(err, cause) {
		t.Fatalf("Snapshot() error = %v, want the sweep's cause", err)
	}

	if got != nil {
		t.Errorf("Snapshot() = %v, want nil without any prior sweep", got)
	}
}

func TestService_SweepStopsAtTheBudget(t *testing.T) {
	t.Parallel()

	sweeper := &fakeSweeper{results: []sweepResult{{sleep: 50 * time.Millisecond}}}

	service := NewService(sweeper, time.Hour)
	service.budget = 5 * time.Millisecond

	_, err := service.Snapshot(context.Background())
	if err == nil {
		t.Fatal("Snapshot() of a hung sweep returned no error")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Snapshot() error = %v, want the budget's deadline", err)
	}
}

func TestService_ReportsAuthentication(t *testing.T) {
	t.Parallel()

	sweeper := &fakeSweeper{authed: true}
	service := NewService(sweeper, time.Minute)

	if !service.Authenticated() {
		t.Error("Authenticated() = false, want the sweeper's true")
	}
}
