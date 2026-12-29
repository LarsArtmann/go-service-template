package app

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/LarsArtmann/stargazer-log/internal/brand"
	appkit "github.com/larsartmann/go-appkit"
	appkitpreset "github.com/larsartmann/go-appkit/preset"
	"github.com/larsartmann/go-appkit/testkit"
)

// serveChain boots the composition root the way a client meets it: a real
// listener through the preset's middleware chain, with the production drain
// delay neutralized so a test's cleanup does not wait five seconds.
func serveChain(t *testing.T, cfg *Config, opts ...serviceOption) *testkit.TestServer {
	t.Helper()

	pinned := append([]serviceOption{func(preset *appkitpreset.Config, _ *serviceOverrides) {
		preset.Timeouts.DrainDelay = appkit.NoDrainDelay
	}}, opts...)

	svc, err := newService(cfg, pinned...)
	if err != nil {
		t.Fatalf("newService() error = %v", err)
	}

	return testkit.Serve(t, svc)
}

// chainResponse is the closed-out result of one request through the chain:
// status, headers, and the fully read body. chainDo owns the response body's
// lifecycle, so no caller can leak one.
type chainResponse struct {
	Code   int
	Header http.Header
	Body   string
}

// chainDo sends one request through the full chain, reads and closes the
// body, and returns the closed-out result.
func chainDo(
	t *testing.T,
	ts *testkit.TestServer,
	method, path, body string,
	headers map[string]string,
) chainResponse {
	t.Helper()

	var payload io.Reader
	if body != "" {
		payload = strings.NewReader(body)
	}

	request, err := http.NewRequestWithContext(t.Context(), method, ts.FullChainURL+path, payload)
	if err != nil {
		t.Fatalf("build %s %s: %v", method, path, err)
	}

	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}

	for key, value := range headers {
		request.Header.Set(key, value)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}

	defer func() { _ = response.Body.Close() }()

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read %s %s: %v", method, path, err)
	}

	return chainResponse{Code: response.StatusCode, Header: response.Header, Body: string(responseBody)}
}

// TestChain_ServesEveryRouteThroughTheMiddlewareStack is the full-chain
// proof: every surface the archetype ships is reached through a real
// listener and the preset's middleware stack, so the seams this template
// adds (route registry, config mapping, leg switches) compose at runtime,
// not just at compile time.
func TestChain_ServesEveryRouteThroughTheMiddlewareStack(t *testing.T) {
	pinPresetLegs(t)

	ts := serveChain(t, &Config{Addr: testkit.FreeAddr(t), LogLevel: "info"}, withCensus(&fixtureCensus{snapshot: testSnapshot(), authed: true}))

	status := chainDo(t, ts, http.MethodGet, "/api/status", "", nil)
	if status.Code != http.StatusOK {
		t.Fatalf("GET /api/status status = %d, want 200; body: %s", status.Code, status.Body)
	}

	var version struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	}

	if err := json.Unmarshal([]byte(status.Body), &version); err != nil {
		t.Fatalf("decode GET /api/status: %v", err)
	}

	if version.Status != "ok" || version.Version == "" {
		t.Errorf("GET /api/status payload = %+v, want {ok <stamp>}", version)
	}

	census := chainDo(t, ts, http.MethodGet, "/api/stars", "", nil)
	if census.Code != http.StatusOK {
		t.Fatalf("GET /api/stars status = %d, want 200; body: %s", census.Code, census.Body)
	}

	if !strings.Contains(census.Body, `"owner":"larsartmann"`) || !strings.Contains(census.Body, `"login":"ada"`) {
		t.Errorf("GET /api/stars body = %s, want the fixture census as JSON", census.Body)
	}

	probe := chainDo(t, ts, http.MethodGet, "/healthz", "", nil)
	if probe.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want 200 (the spine serves probes through the chain); body: %s",
			probe.Code, probe.Body)
	}

	page := chainDo(t, ts, http.MethodGet, "/", "", nil)
	if page.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200; body: %s", page.Code, page.Body)
	}

	if !strings.Contains(page.Body, "version") {
		t.Errorf("GET / does not render the stamp; body: %s", page.Body)
	}

	missing := chainDo(t, ts, http.MethodGet, "/nowhere", "", nil)
	if missing.Code != http.StatusNotFound {
		t.Errorf("GET /nowhere status = %d, want 404 (the errorpages spine answers)", missing.Code)
	}

	metrics := chainDo(t, ts, http.MethodGet, "/metrics", "", nil)
	if metrics.Code != http.StatusNotFound {
		t.Errorf("GET /metrics status = %d, want 404 (unmounted without credentials)", metrics.Code)
	}
}

// TestChain_BrandOwnsTheTabIcon is the full-chain proof of the one route
// two owners want: the preset's health dashboard registers /favicon.svg
// without a method and answers its own mark there, while the brand's GET
// pattern is the more specific one. The service's mark therefore answers on
// every page, the dashboard's included, which links that path. A dashboard
// that ever registers the same GET pattern makes newService panic on the
// double registration, and this test fails with it.
func TestChain_BrandOwnsTheTabIcon(t *testing.T) {
	pinPresetLegs(t)

	ts := serveChain(t, &Config{Addr: testkit.FreeAddr(t), LogLevel: "info"})

	for _, asset := range brand.Assets() {
		served := chainDo(t, ts, http.MethodGet, asset.Route, "", nil)
		if served.Code != http.StatusOK {
			t.Errorf("GET %s status = %d, want 200; body: %s", asset.Route, served.Code, served.Body)

			continue
		}

		if served.Body != string(asset.Bytes()) {
			t.Errorf("GET %s does not answer the brand's bytes; another route owner won", asset.Route)
		}
	}

	dashboard := chainDo(t, ts, http.MethodGet, "/health", "", nil)
	if dashboard.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, want 200; body: %s", dashboard.Code, dashboard.Body)
	}

	if !strings.Contains(dashboard.Body, `href="`+brand.FaviconRoute+`"`) {
		t.Errorf("GET /health does not link %s, so its tab would not show the service's mark; body: %s",
			brand.FaviconRoute, dashboard.Body)
	}
}

// TestBrand_CarriesTheServiceName pins the generated files to the identity
// they were generated from: scripts/logo.py reads Name, and a renamed
// service that did not run `nix run .#logo` still shows the old one.
func TestBrand_CarriesTheServiceName(t *testing.T) {
	t.Parallel()

	if manifest := brand.Manifest(); manifest.Name != Name {
		t.Errorf("the brand files were generated for %q, the service is %q; run `nix run .#logo`",
			manifest.Name, Name)
	}
}
