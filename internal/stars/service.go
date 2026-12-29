package stars

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// refreshBudget bounds one sweep. The kernel's rate-limit gate can wait on
// the window reset, and a dashboard request must not hang on it: the sweep
// gives up, serves the last good census, and names the cause.
const refreshBudget = 3 * time.Minute

// sweeper is the sweep seam Service serves: *Fetcher in production, a fake
// in tests.
type sweeper interface {
	Fetch(ctx context.Context) (*Snapshot, error)
	Authenticated() bool
}

// Provider is what a census consumer needs: the latest snapshot beside a
// sweep error, the forced refresh, and whether the sweep carries a token.
// *Service is the production implementation; tests hand fixtures.
type Provider interface {
	Snapshot(ctx context.Context) (*Snapshot, error)
	Refresh(ctx context.Context) (*Snapshot, error)
	Authenticated() bool
}

var _ Provider = (*Service)(nil)

// Service owns the latest Snapshot and refreshes it behind its TTL. It is
// safe for concurrent use: concurrent readers coalesce into one refresh,
// because the refresh holds the lock and later readers find fresh data.
type Service struct {
	fetcher sweeper
	ttl     time.Duration
	now     func() time.Time
	budget  time.Duration

	mu   sync.Mutex
	snap *Snapshot
}

// NewService serves the sweeper's sweeps, re-sweeping when the latest
// snapshot is older than ttl. Production passes a *Fetcher; tests pass a
// fake sweeper.
func NewService(fetcher sweeper, ttl time.Duration) *Service {
	return &Service{
		fetcher: fetcher,
		ttl:     ttl,
		now:     time.Now,
		budget:  refreshBudget,
	}
}

// Authenticated reports whether the fetcher sweeps with a token.
func (s *Service) Authenticated() bool {
	return s.fetcher.Authenticated()
}

// Snapshot serves the latest census, sweeping GitHub again when the served
// one is older than the TTL. A non-nil error reports a failed sweep: the
// snapshot beside it, when non-nil, is the last good data, possibly past
// its TTL.
func (s *Service) Snapshot(ctx context.Context) (*Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.fresh() {
		return s.snap, nil
	}

	return s.refreshLocked(ctx)
}

// Refresh sweeps GitHub again regardless of the TTL, so the dashboard's
// refresh affordance answers with data no older than this call.
func (s *Service) Refresh(ctx context.Context) (*Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.refreshLocked(ctx)
}

// fresh reports whether the served snapshot is still inside its TTL.
func (s *Service) fresh() bool {
	return s.snap != nil && s.now().Sub(s.snap.FetchedAt) < s.ttl
}

// refreshLocked sweeps GitHub under the caller's held lock, bounded by the
// refresh budget. A failed sweep keeps the last good snapshot.
func (s *Service) refreshLocked(ctx context.Context) (*Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, s.budget)
	defer cancel()

	snap, err := s.fetcher.Fetch(ctx)
	if err != nil {
		return s.snap, fmt.Errorf("fetch stars: %w", err)
	}

	s.snap = snap

	return s.snap, nil
}
