package views_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LarsArtmann/stargazer-log/internal/brand"
	"github.com/LarsArtmann/stargazer-log/internal/routing/routingtest"
	"github.com/LarsArtmann/stargazer-log/internal/stars"
	"github.com/LarsArtmann/stargazer-log/views"
)

// serviceName is the name the shell's document titles end with.
const serviceName = "stargazer-log"

// fixtureCensus serves a canned census to the shell: the snapshot, an
// optional sweep error beside it, and the refresh count.
type fixtureCensus struct {
	snapshot *stars.Snapshot
	err      error
	authed   bool

	refreshes atomic.Int32
}

func (f *fixtureCensus) Snapshot(_ context.Context) (*stars.Snapshot, error) {
	return f.snapshot, f.err
}

func (f *fixtureCensus) Refresh(_ context.Context) (*stars.Snapshot, error) {
	f.refreshes.Add(1)

	return f.snapshot, f.err
}

func (f *fixtureCensus) Authenticated() bool { return f.authed }

// testSnapshot is the census the page tests render: one starred repository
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

// serveRootWith mounts the pages on a fresh mux and returns the GET / body.
func serveRootWith(t *testing.T, census *fixtureCensus, version ...string) string {
	t.Helper()

	stamp := "test"
	if len(version) > 0 {
		stamp = version[0]
	}

	registrar := routingtest.New()
	views.Mount(registrar, serviceName, stamp, census)

	mux := registrar.Mux
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	return rec.Body.String()
}

// newRecorder wraps httptest.NewRecorder for the page tests.
func newRecorder() *httptest.ResponseRecorder { return httptest.NewRecorder() }

// newRootRequest builds a GET against the shell's mux.
func newRootRequest(t *testing.T, target string) *http.Request {
	t.Helper()

	return httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
}

// documentHead is the document's head, for failure messages that should
// not print the whole page.
func documentHead(page string) string {
	if head, _, found := strings.Cut(page, "</head>"); found {
		return head
	}

	return page
}

// mediaTypeOf is the media type the brand serves a route with, or "" for a
// route that is not one of its files.
func mediaTypeOf(route string) string {
	for _, asset := range brand.Assets() {
		if asset.Route == route {
			return asset.ContentType
		}
	}

	return ""
}
