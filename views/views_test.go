package views_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/LarsArtmann/stargazer-log/internal/brand"
	"github.com/LarsArtmann/stargazer-log/internal/routing"
	"github.com/LarsArtmann/stargazer-log/internal/routing/routingtest"
	"github.com/LarsArtmann/stargazer-log/views"
)

func TestMount_RegistersTheRootPageAndTheBrandFiles(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	views.Mount(registrar, serviceName, "test", &fixtureCensus{snapshot: testSnapshot(), authed: true})

	mux := registrar.Mux
	root := newRootRequest(t, "/")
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
	views.Mount(registrar, serviceName, "test", &fixtureCensus{snapshot: testSnapshot(), authed: true})

	mux := registrar.Mux
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, newRootRequest(t, "/"))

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
		mux.ServeHTTP(served, newRootRequest(t, href[1]))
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

func TestMount_CarriesASummaryForTheListing(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	views.Mount(registrar, serviceName, "test", &fixtureCensus{snapshot: testSnapshot(), authed: true})

	if summary := registrar.Summary("GET /{$}"); summary == "" {
		t.Error("GET /{$} was registered without a summary; the endpoint listing would show it blank")
	}
}

// TestMount_StopsOnARefusingRegistrar pins the one failure Mount has: a
// registrar that refuses a pattern. Mount returns no error, so a refusal
// is the panic value; the brand files are registered first, so theirs is.
func TestMount_StopsOnARefusingRegistrar(t *testing.T) {
	t.Parallel()

	routingtest.AssertStopsOnRefusal(t, func(svc routing.Registrar) {
		views.Mount(svc, serviceName, "test", &fixtureCensus{snapshot: testSnapshot(), authed: true})
	})
}
