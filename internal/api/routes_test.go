package api_test

import (
	"encoding/json/v2"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/go-appkit/httpx"
	errorfamily "github.com/larsartmann/go-error-family"
)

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
