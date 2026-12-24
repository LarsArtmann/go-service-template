// Package brand owns the service's face outside its text: the mark, its
// icons and the lockup that scripts/logo.py generates. The files live in
// assets/, are embedded here and served by Mount at well-known root paths.
//
// Assets is the one list of served files. The shell's document links
// (package views), the tests and the probe all read it, so a brand file
// cannot be linked without being served. The files are generated: change
// scripts/logo.py and run `nix run .#logo`. A hand edit fails the flake's
// logo-drift check.
package brand

import (
	"bytes"
	"embed"
	"encoding/json/v2"
	"net/http"
	"path"
	"time"

	"github.com/example/go-service-template/internal/routing"
	errorfamily "github.com/larsartmann/go-error-family"
)

// AssetsDir is the directory of generated files inside this package: the
// output of scripts/logo.py and the input of the flake's brandAssets
// passthru.
const AssetsDir = "assets/"

// The routes the service's own pages link. The raster icons are reached
// through the manifest only.
const (
	MarkRoute      = "/mark.svg"
	FaviconRoute   = "/favicon.svg"
	TouchIconRoute = "/apple-touch-icon.png"
	ManifestRoute  = "/manifest.webmanifest"
)

// The media types of the three formats the generator writes.
const (
	svgContentType      = "image/svg+xml"
	pngContentType      = "image/png"
	manifestContentType = "application/manifest+json"
)

// cacheControl lets a browser reuse a brand file for a day. The routes
// carry no content hash, so a longer lifetime would outlive a changed mark.
const cacheControl = "public, max-age=86400"

// files holds every served brand file. The directives name them one by one
// on purpose: a listed file that is missing fails the build here, not the
// first request. logo-light.svg is the one lockup that stays out of the
// binary: it is for light surfaces in docs, not for a route.
//
//go:embed assets/mark.svg assets/favicon.svg assets/icon-192.png assets/icon-512.png
//go:embed assets/icon-maskable-192.png assets/icon-maskable-512.png assets/apple-touch-icon.png
//go:embed assets/logo.svg assets/manifest.webmanifest
var files embed.FS

// Asset is one brand file: the route it answers at, its media type, the
// line the endpoint listing shows, and its bytes. A file is served under its
// own name: the route's last segment is the file under assets/.
type Asset struct {
	Route       string
	ContentType string
	Summary     string

	data []byte
}

// Bytes is the file's content, as embedded.
func (a Asset) Bytes() []byte {
	return a.data
}

// ServeHTTP answers with the file: its media type, a day of browser cache
// and the range requests http.ServeContent handles.
func (a Asset) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", a.ContentType)
	w.Header().Set("Cache-Control", cacheControl)

	http.ServeContent(w, r, a.Route, time.Time{}, bytes.NewReader(a.data))
}

// Assets lists every brand file the service serves. A listed file that is
// not embedded is a bug in this package (the table and the embed directive
// disagree), so Assets panics with that error instead of returning one that
// only such a bug could produce.
func Assets() []Asset {
	return []Asset{
		newAsset(MarkRoute, svgContentType, "Brand: the mark on its ink tile"),
		newAsset(FaviconRoute, svgContentType, "Brand: the tab icon"),
		newAsset("/icon-192.png", pngContentType, "Brand: app icon, 192 px"),
		newAsset("/icon-512.png", pngContentType, "Brand: app icon, 512 px"),
		newAsset("/icon-maskable-192.png", pngContentType, "Brand: maskable app icon, 192 px"),
		newAsset("/icon-maskable-512.png", pngContentType, "Brand: maskable app icon, 512 px"),
		newAsset(TouchIconRoute, pngContentType, "Brand: the iOS home-screen icon"),
		newAsset("/logo.svg", svgContentType, "Brand: the lockup for dark surfaces"),
		newAsset(ManifestRoute, manifestContentType, "Brand: the web app manifest"),
	}
}

// Mount registers every brand file on svc, each as a GET pattern. The
// preset's health dashboard registers /favicon.svg without a method and
// answers it with its own mark; a pattern with a method is the more specific
// one, so the service's tab icon answers GET and HEAD on every page, the
// dashboard's included, which links that same path.
func Mount(svc routing.Registrar) {
	for _, asset := range Assets() {
		if err := svc.Handle("GET "+asset.Route, asset, asset.Summary); err != nil {
			panic(err)
		}
	}
}

// AppManifest is the web app manifest: what a browser reads when the page is
// installed. The generator derives its icon list and its colors from the
// same geometry as the icons, which is why the shell takes its theme color
// from here instead of repeating it. Its keys are the W3C spec's, snake_case.
type AppManifest struct {
	Name       string            `json:"name"`
	ShortName  string            `json:"short_name"` //nolint:tagliatelle // the spec's key, not this repo's camelCase
	StartURL   string            `json:"start_url"`  //nolint:tagliatelle // the spec's key, not this repo's camelCase
	Display    string            `json:"display"`
	ThemeColor string            `json:"theme_color"` //nolint:tagliatelle // the spec's key, not this repo's camelCase
	Icons      []AppManifestIcon `json:"icons"`
}

// AppManifestIcon is one entry of the manifest's icon list. Purpose is
// "maskable" for the icons a launcher may crop into its own shape, and ""
// for the rest.
type AppManifestIcon struct {
	Source  string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose"`
}

// Manifest decodes the embedded web app manifest. Like Assets, it panics on
// a file that does not decode: the generator wrote it, and no running
// service can recover from a broken one.
func Manifest() AppManifest {
	data, err := files.ReadFile(AssetsDir + path.Base(ManifestRoute))
	if err != nil {
		panic(errorfamily.WrapOrchestrationf(err, "brand.manifest_read", "brand: read the manifest"))
	}

	var manifest AppManifest
	if err = json.Unmarshal(data, &manifest); err != nil {
		panic(errorfamily.WrapCorruptionf(err, "brand.manifest_decode", "brand: decode the manifest"))
	}

	return manifest
}

// newAsset reads the file a route serves. The route's last segment is the
// file's name under assets/.
func newAsset(route, contentType, summary string) Asset {
	data, err := files.ReadFile(AssetsDir + path.Base(route))
	if err != nil {
		panic(errorfamily.WrapOrchestrationf(err, "brand.asset_read", "brand: read %s", route))
	}

	return Asset{Route: route, ContentType: contentType, Summary: summary, data: data}
}
