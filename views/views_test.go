package views_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LarsArtmann/stargazer-log/internal/brand"
	"github.com/LarsArtmann/stargazer-log/internal/routing"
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

func TestMount_RootPageRendersTheCensus(t *testing.T) {
	t.Parallel()

	page := serveRootWith(t, &fixtureCensus{snapshot: testSnapshot(), authed: true})

	for _, want := range []string{
		"Star history",
		"Recent stars",
		"the newest 2 of 2",
		"larsartmann/loved",
		"ada",
		"grace",
		"https://github.com/larsartmann/loved",
		"https://github.com/ada",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("GET / does not render %q; page:\n%s", want, page)
		}
	}

	if strings.Contains(page, "larsartmann/quiet") {
		t.Error("GET / renders the zero-star repository in the rollup")
	}
}

func TestMount_RootPageEscapesAHostileVersion(t *testing.T) {
	t.Parallel()

	const (
		hostile = `<script>alert("x")</script>`
		escaped = `&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;`
	)

	page := serveRootWith(t, &fixtureCensus{snapshot: testSnapshot(), authed: true}, hostile)

	if !strings.Contains(page, escaped) {
		t.Errorf("GET / does not carry the HTML-escaped version %q; page:\n%s", escaped, page)
	}

	if strings.Contains(page, hostile) {
		t.Errorf("GET / renders the hostile version verbatim; page:\n%s", page)
	}
}

func TestMount_UnauthenticatedCensusWarns(t *testing.T) {
	t.Parallel()

	page := serveRootWith(t, &fixtureCensus{snapshot: testSnapshot()})

	if !strings.Contains(page, "No GitHub token") {
		t.Errorf("GET / does not warn about the missing token; page:\n%s", page)
	}
}

func TestMount_SweepErrorBesideASnapshotWarns(t *testing.T) {
	t.Parallel()

	page := serveRootWith(t, &fixtureCensus{
		snapshot: testSnapshot(),
		err:      errors.New("the sweep timed out"),
		authed:   true,
	})

	if !strings.Contains(page, "The latest sweep failed") {
		t.Errorf("GET / does not warn about the failed sweep; page:\n%s", page)
	}

	if !strings.Contains(page, "larsartmann/loved") {
		t.Errorf("GET / dropped the last good snapshot beside the error; page:\n%s", page)
	}
}

func TestMount_FailedSweepRendersTheFix(t *testing.T) {
	t.Parallel()

	page := serveRootWith(t, &fixtureCensus{err: errors.New("rate limited")})

	if !strings.Contains(page, "The GitHub sweep failed") {
		t.Errorf("GET / does not report the failed sweep; page:\n%s", page)
	}

	for _, want := range []string{"rate limited", "GITHUB_TOKEN"} {
		if !strings.Contains(page, want) {
			t.Errorf("GET / does not carry %q in the fix; page:\n%s", want, page)
		}
	}
}

func TestMount_EmptyCensusRendersTheEmptyState(t *testing.T) {
	t.Parallel()

	empty := &stars.Snapshot{
		Owner:     "larsartmann",
		FetchedAt: time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC),
		Repos:     []stars.Repo{{Name: "larsartmann/quiet", URL: "https://github.com/larsartmann/quiet", Stars: 0}},
	}

	page := serveRootWith(t, &fixtureCensus{snapshot: empty, authed: true})

	if !strings.Contains(page, "No stars yet") {
		t.Errorf("GET / does not render the empty state; page:\n%s", page)
	}
}

func TestMount_RefreshParamSweepsAgain(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	census := &fixtureCensus{snapshot: testSnapshot(), authed: true}
	views.Mount(registrar, serviceName, "test", census)

	rec := httptest.NewRecorder()
	registrar.Mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?refresh=1", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /?refresh=1 status = %d, want %d", rec.Code, http.StatusOK)
	}

	if got := census.refreshes.Load(); got != 1 {
		t.Errorf("GET /?refresh=1 forced %d refreshes, want 1", got)
	}
}

func TestMount_RegistersTheRootPageAndTheBrandFiles(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	views.Mount(registrar, serviceName, "test", &fixtureCensus{snapshot: testSnapshot(), authed: true})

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
	views.Mount(registrar, serviceName, "test", &fixtureCensus{snapshot: testSnapshot(), authed: true})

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
