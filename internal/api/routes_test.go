package api_test

import (
	"encoding/json/v2"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/example/go-service-template/internal/api"
	"github.com/example/go-service-template/internal/routing/routingtest"
	"github.com/larsartmann/go-appkit/httpx"
	errorfamily "github.com/larsartmann/go-error-family"
)

const testVersion = "test-1.2.3"

// newServeMux registers the routes the way the composition root does: through
// the routing seam, whose test double serves from a plain mux.
func newServeMux(t *testing.T, version string) *http.ServeMux {
	t.Helper()

	registrar := routingtest.New()
	if err := api.Register(registrar, api.Deps{Version: version}); err != nil {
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

func exampleRequest(t *testing.T, body string) *http.Request {
	t.Helper()

	return httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/examples", strings.NewReader(body))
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

	rec := serve(newServeMux(t, testVersion), statusRequest(t, ""))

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

	mux := newServeMux(t, testVersion)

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
	rebuilt := serve(newServeMux(t, "test-2.0.0"), statusRequest(t, etag))
	if rebuilt.Code != http.StatusOK || rebuilt.Body.String() == first.Body.String() {
		t.Errorf("changed body with the old validator: status = %d, body = %q, want 200 with the new body",
			rebuilt.Code, rebuilt.Body.String())
	}
}

func TestRegister_ExampleRouteBindsValidRequest(t *testing.T) {
	t.Parallel()

	rec := serve(newServeMux(t, testVersion), exampleRequest(t, `{"name":"demo"}`))

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d Created (a create route answers like one); body: %s",
			rec.Code, http.StatusCreated, rec.Body.String())
	}

	var got struct {
		Name string `json:"name"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if got.Name != "demo" {
		t.Errorf("payload = %+v, want the bound name demo", got)
	}
}

// The rendered-error-shape pin: every invalid request answers 400 with the
// exact JSON the pinned httpx renders for a Rejection. The validator's
// message carries the [family:code] prefix because httpx forwards the
// reference error type's Error() text. Neither the rejected input nor the
// Go type name of the request adapter may reach the client.
func TestRegister_ExampleRouteRendersRejections(t *testing.T) {
	t.Parallel()

	const (
		clientSecret = "client-secret-value"
		rejectionFix = "Check your input and try again."
	)

	rejection := func(code, message string) map[string]string {
		return map[string]string{
			"family":  "rejection",
			"code":    code,
			"message": message,
			"fix":     rejectionFix,
		}
	}

	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{
			name: "empty name fails the validator",
			body: `{"name":""}`,
			want: rejection("example.name_required", "[rejection:example.name_required] name is required"),
		},
		{
			name: "malformed JSON fails the bind",
			body: `{"name":"` + clientSecret + `",`,
			want: rejection("bind.invalid_body", "request body is not valid JSON for this type"),
		},
		{
			name: "wrong field type fails the bind",
			body: `{"name":["` + clientSecret + `"]}`,
			want: rejection("bind.invalid_body", "request body is not valid JSON for this type"),
		},
		{
			name: "empty body fails the bind",
			body: ``,
			want: rejection("bind.empty_body", "request body is empty: expected JSON"),
		},
		{
			name: "body over the 1 MiB bind limit",
			body: `{"name":"` + strings.Repeat("x", 1<<20) + `"}`,
			want: rejection("bind.body_too_large", "request body exceeds the 1 MiB bind limit"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := serve(newServeMux(t, testVersion), exampleRequest(t, tt.body))

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body: %s", rec.Code, rec.Body.String())
			}

			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}

			if got := decodeErrorBody(t, rec); !maps.Equal(got, tt.want) {
				t.Errorf("error payload = %v, want exactly %v; body: %s", got, tt.want, rec.Body.String())
			}

			for _, internal := range []string{clientSecret, "createExampleRequest"} {
				if strings.Contains(rec.Body.String(), internal) {
					t.Errorf("error response leaks %q: %s", internal, rec.Body.String())
				}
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

	rec := serve(newServeMux(t, ""), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/nope", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("unmatched path status = %d, want 404 (pretty rendering is the errorpages spine)", rec.Code)
	}
}

// The registry seam: what the package registers carries a one-line summary,
// and a registrar that refuses surfaces as a wrapped error instead of a
// panic — the service's Handle turns a bad pattern into appkit.route_rejected.
func TestRegister_RecordsEachRouteWithItsSummary(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	if err := api.Register(registrar, api.Deps{Version: testVersion}); err != nil {
		t.Fatalf("api.Register() error = %v", err)
	}

	registered := []string{"GET /api/status", "POST /api/examples"}

	for _, pattern := range registered {
		if summary := registrar.Summary(pattern); summary == "" {
			t.Errorf("%s was registered without a summary; the endpoint listing would show it blank", pattern)
		}
	}

	if first := registrar.Summary("GET /api/status"); first == registrar.Summary("POST /api/examples") {
		t.Errorf("both routes carry the same summary %q; the listing could not tell them apart", first)
	}
}

func TestRegister_WrapsARefusingRegistrar(t *testing.T) {
	t.Parallel()

	refused := errors.New("register route: rejected")

	registrar := routingtest.New()
	registrar.Fail(refused)

	err := api.Register(registrar, api.Deps{Version: testVersion})
	if err == nil {
		t.Fatal("api.Register() error = nil, want the registrar's refusal wrapped")
	}

	if !errors.Is(err, refused) {
		t.Fatalf("api.Register() error = %v, want it to wrap %v", err, refused)
	}
}
