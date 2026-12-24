package views_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/example/go-service-template/internal/brand"
	"github.com/example/go-service-template/internal/routing/routingtest"
	"github.com/example/go-service-template/views"
)

// serviceName is the name the shell's document titles end with.
const serviceName = "app"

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

func TestMount_RegistersTheRootPageAndTheBrandFiles(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	views.Mount(registrar, serviceName, "test")

	mux := registrar.Mux
	root := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	if _, pattern := mux.Handler(root); pattern != "GET /{$}" {
		t.Errorf("GET / resolves to pattern %q, want %q", pattern, "GET /{$}")
	}

	// Every brand file is a route of its own, under its own name.
	for _, asset := range brand.Assets() {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, asset.Route, nil)
		if _, pattern := mux.Handler(req); pattern != "GET "+asset.Route {
			t.Errorf("GET %s resolves to pattern %q, want %q", asset.Route, pattern, "GET "+asset.Route)
		}
	}

	unmatched := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/index.html"},
		{http.MethodGet, "/elsewhere"},
		{http.MethodGet, "/api/status"},
		{http.MethodGet, "/logo-light.svg"}, // the lockup for light surfaces is for docs, not a route
		{http.MethodPost, "/"},
		{http.MethodPut, "/"},
	}

	for _, request := range unmatched {
		req := httptest.NewRequestWithContext(t.Context(), request.method, request.path, nil)
		if _, pattern := mux.Handler(req); pattern != "" {
			t.Errorf("%s %s resolves to pattern %q, want no pattern (only GET /{$} and the brand files are mounted)",
				request.method, request.path, pattern)
		}
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST / status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

// TestMount_RootPageLinksTheBrandItServes is the render-verify of the brand:
// every brand link in the document resolves to a route that answers with
// the media type the link promises, the theme color is the mark's, and the
// navigation shows the mark beside the service's name.
func TestMount_RootPageLinksTheBrandItServes(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	views.Mount(registrar, serviceName, "test")

	mux := registrar.Mux
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	page := rec.Body.String()
	links := []struct {
		rel  string
		link *regexp.Regexp
	}{
		{"tab icon", regexp.MustCompile(`<link rel="icon" href="([^"]+)">`)},
		{"touch icon", regexp.MustCompile(`<link rel="apple-touch-icon" href="([^"]+)">`)},
		{"manifest", regexp.MustCompile(`<link rel="manifest" href="([^"]+)">`)},
	}

	for _, link := range links {
		href := link.link.FindStringSubmatch(page)
		if href == nil {
			t.Errorf("GET / carries no %s link; head:\n%s", link.rel, documentHead(page))

			continue
		}

		served := httptest.NewRecorder()
		mux.ServeHTTP(served, httptest.NewRequestWithContext(t.Context(), http.MethodGet, href[1], nil))
		if served.Code != http.StatusOK {
			t.Errorf("the %s link points at %s, which answers %d", link.rel, href[1], served.Code)

			continue
		}

		if want := mediaTypeOf(href[1]); served.Header().Get("Content-Type") != want {
			t.Errorf("the %s link points at %s, served as %q instead of %q",
				link.rel, href[1], served.Header().Get("Content-Type"), want)
		}
	}

	if !strings.Contains(page, `src="`+brand.MarkRoute+`"`) {
		t.Errorf("GET / does not show the brand's mark %s in its navigation; page:\n%s", brand.MarkRoute, page)
	}

	if !strings.Contains(page, "<span>"+serviceName+"</span>") {
		t.Errorf("GET / does not show the service's name beside the mark; page:\n%s", page)
	}

	theme := `<meta name="theme-color" content="` + brand.Manifest().ThemeColor + `"`
	if !strings.Contains(page, theme) {
		t.Errorf("GET / does not carry the brand's theme color (%s); head:\n%s", theme, documentHead(page))
	}
}

// documentHead is the document's head, for failure messages that should
// not print the whole page.
func documentHead(page string) string {
	if end := strings.Index(page, "</head>"); end >= 0 {
		return page[:end]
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

// serveRoot mounts the pages on a fresh mux and returns the GET / body.
func serveRoot(t *testing.T, version string) string {
	t.Helper()

	registrar := routingtest.New()
	views.Mount(registrar, serviceName, version)

	mux := registrar.Mux
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	return rec.Body.String()
}

func TestMount_CarriesASummaryForTheListing(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	views.Mount(registrar, serviceName, "test")

	if summary := registrar.Summary("GET /{$}"); summary == "" {
		t.Error("GET /{$} was registered without a summary; the endpoint listing would show it blank")
	}
}

// TestMount_StopsOnARefusingRegistrar pins the one failure Mount has: a
// registrar that refuses the page pattern. Mount returns no error, so the
// shell's rejection for that pattern is the panic value.
func TestMount_StopsOnARefusingRegistrar(t *testing.T) {
	t.Parallel()

	refused := errors.New("register route: rejected")

	registrar := routingtest.New()
	registrar.Fail(refused)

	defer func() {
		value, ok := recover().(error)
		if !ok {
			t.Fatalf("Mount() went on past the registrar's refusal; recover() = %v", value)
		}

		if !errors.Is(value, refused) {
			t.Fatalf(
				"Mount() panicked with %v, want a rejection that carries the registrar's refusal %v",
				value,
				refused,
			)
		}
	}()

	views.Mount(registrar, serviceName, "test")
}
