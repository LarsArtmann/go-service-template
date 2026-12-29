package app

import (
	"context"
	"time"

	"github.com/LarsArtmann/stargazer-log/internal/stars"
)

// fixtureCensus is the sweep provider the composition-root tests hand
// newService, so a GET of the dashboard or the census route never touches
// GitHub.
type fixtureCensus struct {
	snapshot *stars.Snapshot
	err      error
	authed   bool
}

func (f *fixtureCensus) Snapshot(_ context.Context) (*stars.Snapshot, error) {
	return f.snapshot, f.err
}

func (f *fixtureCensus) Refresh(_ context.Context) (*stars.Snapshot, error) {
	return f.snapshot, f.err
}

func (f *fixtureCensus) Authenticated() bool { return f.authed }

// testSnapshot is the census those tests render: one starred repository
// with two stargazers beside one zero-star repository.
func testSnapshot() *stars.Snapshot {
	swept := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

	return &stars.Snapshot{
		Owner:     "larsartmann",
		FetchedAt: swept,
		Repos: []stars.Repo{
			{Name: "larsartmann/loved", URL: "https://github.com/larsartmann/loved", Stars: 2},
			{Name: "larsartmann/quiet", URL: "https://github.com/larsartmann/quiet", Stars: 0},
		},
		Stars: []stars.Star{
			{Repo: "larsartmann/loved", Login: "ada", At: swept.Add(-time.Hour)},
			{Repo: "larsartmann/loved", Login: "grace", At: swept.Add(-2 * time.Hour)},
		},
	}
}
