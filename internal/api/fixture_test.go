package api_test

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LarsArtmann/stargazer-log/internal/api"
	"github.com/LarsArtmann/stargazer-log/internal/routing/routingtest"
	"github.com/LarsArtmann/stargazer-log/internal/stars"
)

const testVersion = "test-1.2.3"

// fixtureCensus is the sweep provider the route tests run against: the
// canned census, an optional sweep error, and the refresh count.
type fixtureCensus struct {
	snapshot *stars.Snapshot
	err      error

	refreshes atomic.Int32
}

func (f *fixtureCensus) Snapshot(_ context.Context) (*stars.Snapshot, error) {
	return f.snapshot, f.err
}

func (f *fixtureCensus) Refresh(_ context.Context) (*stars.Snapshot, error) {
	f.refreshes.Add(1)

	return f.snapshot, f.err
}

// testSnapshot is the census the route tests serve.
func testSnapshot() *stars.Snapshot {
	swept := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

	return &stars.Snapshot{
		Owner:     "larsartmann",
		FetchedAt: swept,
		Repos: []stars.Repo{
			{Name: "larsartmann/loved", URL: "https://github.com/larsartmann/loved", Stars: 2, Archived: true},
		},
		Stars: []stars.Star{
			{Repo: "larsartmann/loved", Login: "ada", At: swept.Add(-time.Hour)},
		},
	}
}

// newServeMux registers the routes the way the composition root does: through
// the routing seam, whose test double serves from a plain mux.
func newServeMux(t *testing.T, version string, census *fixtureCensus) *http.ServeMux {
	t.Helper()

	registrar := routingtest.New()
	deps := api.Deps{Version: version, Stars: census}
	if err := api.Register(registrar, deps); err != nil {
		t.Fatalf("api.Register() error = %v", err)
	}

	return registrar.Mux
}

func serve(mux *http.ServeMux, request *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, request)

	return rec
}

func statusRequest(t *testing.T, ifNoneMatch string) *http.Request {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/status", nil)
	if ifNoneMatch != "" {
		request.Header.Set("If-None-Match", ifNoneMatch)
	}

	return request
}

func starsRequest(t *testing.T, ifNoneMatch string) *http.Request {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/stars", nil)
	if ifNoneMatch != "" {
		request.Header.Set("If-None-Match", ifNoneMatch)
	}

	return request
}

func sweepRequest(t *testing.T, body string) *http.Request {
	t.Helper()

	return httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/sweeps", strings.NewReader(body))
}

func decodeErrorBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()

	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode error response: %v", err)
	}

	return got
}
