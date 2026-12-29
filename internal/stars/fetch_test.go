package stars

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	githubkit "github.com/LarsArtmann/go-github-kit"
)

// testNow is the pinned instant every fetch test stamps its snapshots with.
var testNow = time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

// newTestFetcher builds a fetcher over a test GitHub server: rate-limit
// gate and retry off, so the fake answers fast and failures stay loud.
func newTestFetcher(t *testing.T, baseURL string) *Fetcher {
	t.Helper()

	kernel, err := githubkit.New(
		githubkit.WithBaseURL(baseURL),
		githubkit.WithPAT("test-token"),
		githubkit.WithoutRateLimit(),
		githubkit.WithoutRetry(),
	)
	if err != nil {
		t.Fatalf("build kernel: %v", err)
	}

	return &Fetcher{kernel: kernel, owner: "larsartmann", now: func() time.Time { return testNow }, authenticated: true}
}

func TestFetcher_FetchSweepsReposAndStargazers(t *testing.T) {
	t.Parallel()

	var stargazerCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case strings.HasPrefix(r.URL.Path, "/users/larsartmann/repos"):
			// One short page: a fork to drop, a zero-star repo to skip,
			// a starred repo to sweep.
			_, _ = w.Write([]byte(`[
				{"full_name":"larsartmann/mirror","fork":true,"stargazers_count":9,"html_url":"https://github.com/larsartmann/mirror"},
				{"full_name":"larsartmann/quiet","stargazers_count":0},
				{"full_name":"larsartmann/loved","stargazers_count":2,"html_url":"https://github.com/larsartmann/loved","archived":true}
			]`))
		case strings.HasSuffix(r.URL.Path, "/stargazers"):
			stargazerCalls.Add(1)
			_, _ = w.Write([]byte(`[
				{"starred_at":"2026-12-01T10:00:00Z","user":{"login":"ada"}},
				{"starred_at":"2026-12-02T11:30:00Z","user":{"login":"grace"}}
			]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	fetcher := newTestFetcher(t, srv.URL)

	snap, err := fetcher.Fetch(t.Context())
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	if calls := stargazerCalls.Load(); calls != 1 {
		t.Errorf("stargazer sweeps = %d, want exactly the one starred repository", calls)
	}

	if len(snap.Repos) != 2 {
		t.Fatalf("Fetch() returned %d repositories, want the fork dropped and the sweep kept", len(snap.Repos))
	}

	loved := snap.Repos[0]
	if loved.Name != "larsartmann/loved" || !loved.Archived || loved.Stars != 2 {
		t.Errorf("Repos[0] = %v, want the archived starred repository", loved)
	}

	if len(snap.Stars) != 2 {
		t.Fatalf("Fetch() returned %d star events, want both stargazers", len(snap.Stars))
	}

	if !snap.FetchedAt.Equal(testNow) {
		t.Errorf("FetchedAt = %v, want the pinned %v", snap.FetchedAt, testNow)
	}
}

func TestFetcher_WithheldTimestampIsNotAStar(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case strings.HasPrefix(r.URL.Path, "/users/larsartmann/repos"):
			_, _ = w.Write([]byte(`[{"full_name":"larsartmann/loved","stargazers_count":2}]`))
		case strings.HasSuffix(r.URL.Path, "/stargazers"):
			_, _ = w.Write([]byte(`[
				{"user":{"login":"ada"}},
				{"starred_at":"2026-12-01T10:00:00Z","user":{"login":"grace"}}
			]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	fetcher := newTestFetcher(t, srv.URL)

	snap, err := fetcher.Fetch(t.Context())
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	if len(snap.Stars) != 1 || snap.Stars[0].Login != "grace" {
		t.Errorf("Stars = %v, want only the timestamped event", snap.Stars)
	}
}

func TestFetcher_FailedSweepNamesTheRepository(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case strings.HasPrefix(r.URL.Path, "/users/larsartmann/repos"):
			_, _ = w.Write([]byte(`[{"full_name":"larsartmann/loved","stargazers_count":1}]`))
		case strings.HasSuffix(r.URL.Path, "/stargazers"):
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"rate limited"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	fetcher := newTestFetcher(t, srv.URL)

	_, err := fetcher.Fetch(context.Background())
	if err == nil {
		t.Fatal("Fetch() of a failing sweep returned no error")
	}

	if !strings.Contains(err.Error(), "larsartmann/loved") {
		t.Errorf("Fetch() error = %v, want it to name the failing repository", err)
	}
}

func TestNewFetcher_DegradesToUnauthenticated(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("GH_TOKEN", "")

	fetcher, err := NewFetcher("larsartmann")
	if err != nil {
		t.Fatalf("NewFetcher() without any token error = %v, want the unauthenticated fallback", err)
	}

	if fetcher.Authenticated() {
		t.Error("Authenticated() = true, want false without a token")
	}
}

func TestNewFetcher_TakesTheTokenFromTheEnvironment(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "test-token")

	fetcher, err := NewFetcher("larsartmann")
	if err != nil {
		t.Fatalf("NewFetcher() error = %v", err)
	}

	if !fetcher.Authenticated() {
		t.Error("Authenticated() = false, want true with GITHUB_TOKEN set")
	}
}
