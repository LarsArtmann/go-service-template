package api_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LarsArtmann/stargazer-log/internal/api"
	"github.com/LarsArtmann/stargazer-log/internal/routing/routingtest"
	"github.com/LarsArtmann/stargazer-log/internal/stars"
	"github.com/larsartmann/go-appkit/httpx"
	errorfamily "github.com/larsartmann/go-error-family"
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

func TestRegister_StatusRouteServesJSON(t *testing.T) {
	t.Parallel()

	rec := serve(newServeMux(t, testVersion, &fixtureCensus{snapshot: testSnapshot()}), statusRequest(t, ""))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}

	var got struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if got.Status != "ok" || got.Version != testVersion {
		t.Errorf("payload = %+v, want {ok %s}", got, testVersion)
	}
}

// Conditional on the status route: the body is stable for one build, so a
// client holding its validator gets a 304 instead of the body, and anything
// that does not match the validator gets the full response.
func TestRegister_StatusRouteAnswersIfNoneMatch(t *testing.T) {
	t.Parallel()

	mux := newServeMux(t, testVersion, &fixtureCensus{snapshot: testSnapshot()})

	first := serve(mux, statusRequest(t, ""))

	etag := first.Header().Get("ETag")
	if first.Code != http.StatusOK || etag == "" || strings.HasPrefix(etag, "W/") {
		t.Fatalf("plain GET: status = %d, ETag = %q, want 200 with a strong validator; body: %s",
			first.Code, etag, first.Body.String())
	}

	notModified := serve(mux, statusRequest(t, etag))

	if notModified.Code != http.StatusNotModified {
		t.Errorf("If-None-Match with the current validator: status = %d, want 304; body: %s",
			notModified.Code, notModified.Body.String())
	}

	if notModified.Body.Len() != 0 {
		t.Errorf("304 body = %q, want empty", notModified.Body.String())
	}

	if got := notModified.Header().Get("ETag"); got != etag {
		t.Errorf("304 ETag = %q, want the validator %q kept for the next revalidation", got, etag)
	}

	if anyRep := serve(mux, statusRequest(t, "*")); anyRep.Code != http.StatusNotModified {
		t.Errorf("If-None-Match *: status = %d, want 304", anyRep.Code)
	}

	stale := serve(mux, statusRequest(t, `"stale-validator"`))
	if stale.Code != http.StatusOK || stale.Body.String() != first.Body.String() {
		t.Errorf("If-None-Match with a stale validator: status = %d, body = %q, want 200 with the current body %q",
			stale.Code, stale.Body.String(), first.Body.String())
	}

	// Another build serves another body, so the validator it was given no longer matches.
	rebuilt := serve(newServeMux(t, "test-2.0.0", &fixtureCensus{snapshot: testSnapshot()}), statusRequest(t, etag))
	if rebuilt.Code != http.StatusOK || rebuilt.Body.String() == first.Body.String() {
		t.Errorf("changed body with the old validator: status = %d, body = %q, want 200 with the new body",
			rebuilt.Code, rebuilt.Body.String())
	}
}

func TestRegister_StarsRouteServesTheCensus(t *testing.T) {
	t.Parallel()

	rec := serve(newServeMux(t, testVersion, &fixtureCensus{snapshot: testSnapshot()}), starsRequest(t, ""))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}

	var got struct {
		Owner     string    `json:"owner"`
		FetchedAt time.Time `json:"fetched_at"`
		RepoCount int       `json:"repo_count"`
		StarCount int       `json:"star_count"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := testSnapshot()
	if got.Owner != want.Owner || got.RepoCount != 1 || got.StarCount != 1 || !got.FetchedAt.Equal(want.FetchedAt) {
		t.Errorf("payload = %+v, want the fixture census", got)
	}
}

// Conditional on the census route: identical sweeps answer 304, so a poller
// revalidates for free between sweeps.
func TestRegister_StarsRouteAnswersIfNoneMatch(t *testing.T) {
	t.Parallel()

	mux := newServeMux(t, testVersion, &fixtureCensus{snapshot: testSnapshot()})

	first := serve(mux, starsRequest(t, ""))
	etag := first.Header().Get("ETag")
	if first.Code != http.StatusOK || etag == "" || strings.HasPrefix(etag, "W/") {
		t.Fatalf("plain GET: status = %d, ETag = %q, want 200 with a strong validator", first.Code, etag)
	}

	if got := serve(mux, starsRequest(t, etag)); got.Code != http.StatusNotModified {
		t.Errorf("If-None-Match with the current validator: status = %d, want 304", got.Code)
	}
}

func TestRegister_SweepRouteForcesARefresh(t *testing.T) {
	t.Parallel()

	census := &fixtureCensus{snapshot: testSnapshot()}
	rec := serve(newServeMux(t, testVersion, census), sweepRequest(t, `{}`))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}

	if got := census.refreshes.Load(); got != 1 {
		t.Errorf("POST /api/sweeps forced %d refreshes, want 1", got)
	}

	if !strings.Contains(rec.Body.String(), `"owner":"larsartmann"`) {
		t.Errorf("POST /api/sweeps body = %s, want the fresh census", rec.Body.String())
	}
}

func TestRegister_SweepRouteRejectsBadBodies(t *testing.T) {
	t.Parallel()

	rec := serve(newServeMux(t, testVersion, &fixtureCensus{snapshot: testSnapshot()}), sweepRequest(t, ``))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 for an empty body; body: %s", rec.Code, rec.Body.String())
	}

	if got := decodeErrorBody(t, rec)["code"]; got != "bind.empty_body" {
		t.Errorf("error code = %q, want bind.empty_body", got)
	}
}

func TestRegister_FailedSweepLeavesTheCauseOut(t *testing.T) {
	t.Parallel()

	rec := serve(newServeMux(t, testVersion, &fixtureCensus{
		err: errors.New("rate limited: budget spent"),
	}), starsRequest(t, ""))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (the sweep failure classifies as transient); body: %s",
			rec.Code, rec.Body.String())
	}

	if strings.Contains(rec.Body.String(), "budget spent") {
		t.Errorf("error response leaks the sweep's cause: %s", rec.Body.String())
	}
}

// The rendered-error-shape pin: every invalid request answers 400 with the
// exact JSON the pinned httpx renders for a Rejection. Neither the rejected
// input nor the Go type name of the request adapter may reach the client.
func TestRegister_SweepRouteRendersRejections(t *testing.T) {
	t.Parallel()

	const clientSecret = "client-secret-value"

	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{
			name: "malformed JSON fails the bind",
			body: `{"force":"` + clientSecret + `",`,
			want: map[string]string{
				"family":  "rejection",
				"code":    "bind.invalid_body",
				"message": "request body is not valid JSON for this type",
				"fix":     "Check your input and try again.",
			},
		},
		{
			name: "body over the 1 MiB bind limit",
			body: `{"pad":"` + strings.Repeat("x", 1<<20) + `"}`,
			want: map[string]string{
				"family":  "rejection",
				"code":    "bind.body_too_large",
				"message": "request body exceeds the 1 MiB bind limit",
				"fix":     "Check your input and try again.",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := serve(newServeMux(t, testVersion, &fixtureCensus{snapshot: testSnapshot()}), sweepRequest(t, tt.body))

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body: %s", rec.Code, rec.Body.String())
			}

			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}

			if got := decodeErrorBody(t, rec); !maps.Equal(got, tt.want) {
				t.Errorf("error payload = %v, want exactly %v; body: %s", got, tt.want, rec.Body.String())
			}

			if strings.Contains(rec.Body.String(), clientSecret) {
				t.Errorf("error response leaks %q: %s", clientSecret, rec.Body.String())
			}
		})
	}
}

// The other half of the no-leak contract: the status comes from the error
// family, and a server-side family never forwards its own error text. None
// of the package's routes fails that way today, so each case mounts a
// throwaway route to pin the rendering the package doc promises.
func TestHTTPXErrorResponsesDoNotLeakInternals(t *testing.T) {
	t.Parallel()

	const secret = "/home/lars/private/key.pem SELECT password FROM credentials"

	tests := []struct {
		name string
		err  error
		want map[string]string
	}{
		{
			name: "unclassified error reads as Transient",
			err:  errors.New("storage failed: " + secret),
			want: map[string]string{
				"family":  "transient",
				"message": "A temporary error occurred. Please try again in a few moments.",
			},
		},
		{
			name: "classified Infrastructure error keeps its code",
			err:  errorfamily.NewInfrastructure("example.storage_unavailable", "storage failed: "+secret),
			want: map[string]string{
				"family":  "infrastructure",
				"code":    "example.storage_unavailable",
				"message": "The service is currently unavailable. Please try again later.",
				"why":     "This is a system issue, not something you caused.",
				"fix":     "The service may be temporarily unavailable. Try again later.",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := http.NewServeMux()
			mux.Handle("GET /boom", httpx.ResultHandler(func(_ *httpx.Context) (map[string]string, error) {
				return nil, tt.err
			}))

			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/boom", nil)
			rec := serve(mux, request)

			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want 503; body: %s", rec.Code, rec.Body.String())
			}

			if got := decodeErrorBody(t, rec); !maps.Equal(got, tt.want) {
				t.Errorf("error payload = %v, want exactly %v; body: %s", got, tt.want, rec.Body.String())
			}

			if strings.Contains(rec.Body.String(), "key.pem") || strings.Contains(rec.Body.String(), "credentials") {
				t.Errorf("error response leaks internals: %s", rec.Body.String())
			}
		})
	}
}

func TestRegister_UnmatchedPathFallsThrough(t *testing.T) {
	t.Parallel()

	rec := serve(newServeMux(t, "", &fixtureCensus{snapshot: testSnapshot()}),
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/nope", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("unmatched path status = %d, want 404 (pretty rendering is the errorpages spine)", rec.Code)
	}
}
