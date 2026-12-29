package api_test

import (
	"encoding/json/v2"
	"maps"
	"net/http"
	"strings"
	"testing"
	"time"
)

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
