package brand

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/example/go-service-template/internal/routing/routingtest"
)

// pngSignature is the eight bytes every PNG starts with.
const pngSignature = "\x89PNG\r\n\x1a\n"

func TestAssets_MatchTheirMediaType(t *testing.T) {
	t.Parallel()

	seen := map[string]bool{}

	for _, asset := range Assets() {
		if seen[asset.Route] {
			t.Errorf("route %s is listed twice", asset.Route)
		}
		seen[asset.Route] = true

		if !strings.HasPrefix(asset.Route, "/") || strings.Contains(asset.Route[1:], "/") {
			t.Errorf("route %q is not a root-level path", asset.Route)
		}
		if asset.Summary == "" {
			t.Errorf("route %s has no summary; the endpoint listing would show it blank", asset.Route)
		}

		data := asset.Bytes()
		if len(data) == 0 {
			t.Errorf("%s is empty", asset.Route)
		}

		switch asset.ContentType {
		case svgContentType:
			if !bytes.HasPrefix(data, []byte("<svg")) {
				t.Errorf("%s is served as %s but does not start with <svg", asset.Route, asset.ContentType)
			}
		case pngContentType:
			if !bytes.HasPrefix(data, []byte(pngSignature)) {
				t.Errorf("%s is served as %s but has no PNG signature", asset.Route, asset.ContentType)
			}
		case manifestContentType:
			if !bytes.HasPrefix(data, []byte("{")) {
				t.Errorf("%s is served as %s but does not start with {{", asset.Route, asset.ContentType)
			}
		default:
			t.Errorf("%s is served with an unknown media type %q", asset.Route, asset.ContentType)
		}
	}
}

// TestAssets_RastersHaveTheSizeTheirNamePromises pins every PNG to the
// pixel size its route (or the platform, for the touch icon) promises: the
// manifest tells a launcher "192x192", and a raster of another size would
// be scaled behind that claim.
func TestAssets_RastersHaveTheSizeTheirNamePromises(t *testing.T) {
	t.Parallel()

	wantSize := map[string]int{
		"/icon-192.png":          192,
		"/icon-512.png":          512,
		"/icon-maskable-192.png": 192,
		"/icon-maskable-512.png": 512,
		TouchIconRoute:           180, // iOS home-screen size, the one the platform asks for
	}
	checks := 0

	for _, asset := range Assets() {
		if asset.ContentType != pngContentType {
			continue
		}

		checks++

		size, listed := wantSize[asset.Route]
		if !listed {
			t.Errorf("%s is a raster without a pinned size; add it to wantSize", asset.Route)

			continue
		}

		config, err := png.DecodeConfig(bytes.NewReader(asset.Bytes()))
		if err != nil {
			t.Errorf("%s does not decode as PNG: %v", asset.Route, err)

			continue
		}

		if config.Width != size || config.Height != size {
			t.Errorf("%s is %dx%d px, want %dx%d", asset.Route, config.Width, config.Height, size, size)
		}
	}

	if checks != len(wantSize) {
		t.Errorf("%d rasters are served, %d sizes are pinned; the two lists must move together", checks, len(wantSize))
	}
}

func TestMount_ServesEveryFileUnderItsRoute(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	Mount(registrar)

	for _, asset := range Assets() {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, asset.Route, nil)
		registrar.Mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("GET %s status = %d, want %d", asset.Route, rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("Content-Type"); got != asset.ContentType {
			t.Errorf("GET %s Content-Type = %q, want %q", asset.Route, got, asset.ContentType)
		}
		if got := rec.Header().Get("Cache-Control"); got != cacheControl {
			t.Errorf("GET %s Cache-Control = %q, want %q", asset.Route, got, cacheControl)
		}
		if !bytes.Equal(rec.Body.Bytes(), asset.Bytes()) {
			t.Errorf("GET %s does not answer the embedded bytes (%d served, %d embedded)",
				asset.Route, rec.Body.Len(), len(asset.Bytes()))
		}
		if summary := registrar.Summary("GET " + asset.Route); summary == "" {
			t.Errorf("GET %s was registered without a summary; the endpoint listing would show it blank", asset.Route)
		}
	}
}

func TestMount_AnswersOnlyGETAndHEAD(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	Mount(registrar)

	head := httptest.NewRecorder()
	registrar.Mux.ServeHTTP(head, httptest.NewRequestWithContext(t.Context(), http.MethodHead, FaviconRoute, nil))
	if head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Errorf("HEAD %s = %d with %d bytes, want %d with no body",
			FaviconRoute, head.Code, head.Body.Len(), http.StatusOK)
	}

	post := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, MarkRoute, nil)
	registrar.Mux.ServeHTTP(post, req)
	if post.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST %s status = %d, want %d", MarkRoute, post.Code, http.StatusMethodNotAllowed)
	}

	// logo-light.svg is the lockup for light surfaces in docs: it is not a
	// route, and neither is anything else under the brand's names.
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/logo-light.svg", nil)
	if _, pattern := registrar.Mux.Handler(request); pattern != "" {
		t.Error("GET /logo-light.svg resolves to a pattern; only the files in Assets are served")
	}
}

// TestMount_StopsOnARefusingRegistrar pins the one failure Mount has: a
// registrar that refuses a route. Mount returns no error, so the registrar's
// refusal is the panic value.
func TestMount_StopsOnARefusingRegistrar(t *testing.T) {
	t.Parallel()

	refused := errors.New("register route: rejected")

	registrar := routingtest.New()
	registrar.Fail(refused)

	routingtest.AssertPanicsWith(t, refused, func() { Mount(registrar) })
}

// TestManifest_IconsResolveToServedFiles pins the two halves of the brand
// together: every icon the manifest offers is a file Assets serves, with the
// media type and the pixel size the manifest claims, and every raster served
// is offered.
func TestManifest_IconsResolveToServedFiles(t *testing.T) {
	t.Parallel()

	manifest := Manifest()
	if manifest.Name == "" {
		t.Error("the manifest carries no name")
	}
	if len(manifest.Icons) == 0 {
		t.Fatal("the manifest offers no icons")
	}

	for _, icon := range manifest.Icons {
		asset, served := assetServedAt(icon.Source)
		if !served {
			t.Errorf("the manifest offers %s, which Assets does not serve", icon.Source)

			continue
		}

		if asset.ContentType != icon.Type {
			t.Errorf("the manifest offers %s as %s, Assets serves it as %s", icon.Source, icon.Type, asset.ContentType)
		}

		if asset.ContentType != pngContentType {
			continue
		}

		config, err := png.DecodeConfig(bytes.NewReader(asset.Bytes()))
		if err != nil {
			t.Errorf("%s does not decode as PNG: %v", icon.Source, err)

			continue
		}

		if want := fmt.Sprintf("%dx%d", config.Width, config.Height); icon.Sizes != want {
			t.Errorf("the manifest offers %s as %q, the file is %s px", icon.Source, icon.Sizes, want)
		}
	}

	// The touch icon is the one raster the manifest leaves out: iOS reads
	// it from the page's apple-touch-icon link, not from the manifest.
	for _, asset := range Assets() {
		if asset.ContentType == pngContentType && asset.Route != TouchIconRoute && !offersIcon(manifest, asset.Route) {
			t.Errorf("%s is served but the manifest does not offer it", asset.Route)
		}
	}
}

// offersIcon reports whether the manifest lists an icon whose source is
// route.
func offersIcon(manifest AppManifest, route string) bool {
	return slices.ContainsFunc(manifest.Icons, func(icon AppManifestIcon) bool { return icon.Source == route })
}

// assetServedAt returns the asset Assets serves at route.
func assetServedAt(route string) (Asset, bool) {
	for _, asset := range Assets() {
		if asset.Route == route {
			return asset, true
		}
	}

	return Asset{}, false
}
