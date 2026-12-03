package views_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/example/go-service-template/views"
)

func TestMount_RootPageRendersTheVersion(t *testing.T) {
	t.Parallel()

	const version = "v1.2.3-test"

	page := serveRoot(t, version)

	if !strings.Contains(page, "version "+version+".") {
		t.Errorf("GET / does not interpolate the version; page:\n%s", page)
	}
}

func TestMount_RootPageEscapesAHostileVersion(t *testing.T) {
	t.Parallel()

	const (
		hostile = `<script>alert("x")</script>`
		escaped = `&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;`
	)

	page := serveRoot(t, hostile)

	if !strings.Contains(page, escaped) {
		t.Errorf("GET / does not carry the HTML-escaped version %q; page:\n%s", escaped, page)
	}

	if strings.Contains(page, hostile) {
		t.Errorf("GET / renders the hostile version verbatim; page:\n%s", page)
	}
}

func TestMount_RegistersExactlyTheRootGETPattern(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	if err := views.Mount(mux, "test"); err != nil {
		t.Fatalf("Mount() error = %v", err)
	}

	root := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	if _, pattern := mux.Handler(root); pattern != "GET /{$}" {
		t.Errorf("GET / resolves to pattern %q, want %q", pattern, "GET /{$}")
	}

	unmatched := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/index.html"},
		{http.MethodGet, "/elsewhere"},
		{http.MethodGet, "/api/status"},
		{http.MethodPost, "/"},
		{http.MethodPut, "/"},
	}

	for _, request := range unmatched {
		req := httptest.NewRequestWithContext(t.Context(), request.method, request.path, nil)
		if _, pattern := mux.Handler(req); pattern != "" {
			t.Errorf("%s %s resolves to pattern %q, want no pattern (only GET /{$} is mounted)",
				request.method, request.path, pattern)
		}
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST / status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

// serveRoot mounts the pages on a fresh mux and returns the GET / body.
func serveRoot(t *testing.T, version string) string {
	t.Helper()

	mux := http.NewServeMux()
	if err := views.Mount(mux, version); err != nil {
		t.Fatalf("Mount() error = %v", err)
	}

	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	return rec.Body.String()
}
