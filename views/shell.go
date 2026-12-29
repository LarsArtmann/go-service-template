package views

import (
	"encoding/json/v2"
	"net/http"

	"github.com/LarsArtmann/stargazer-log/internal/brand"
	"github.com/a-h/templ"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/security"
	"github.com/larsartmann/httputil"
	"github.com/larsartmann/templ-components/layout"
)

// NewShell builds the browser UI: the shell's frame around the dashboard
// page, the service's census at GET /{$}. name and version suffix every
// document title, and the brand fills the sidebar and the document's head:
// the mark beside the name, the service's own tab icon and the theme color
// the mark was drawn with. Build is the one error gate: an invalid
// declaration comes back as one Rejection that lists every problem.
func NewShell(name, version string, census StarsProvider) (*appshell.Shell, error) {
	manifest := brand.Manifest()

	// The policy axes keep their defaults: no runtime script, plain
	// navigation, the script theme and a per-request nonce.
	config := appshell.Config{ //nolint:exhaustruct_v5 // the defaults are the policy here
		Title:       name + " " + version,
		Runtimes:    appshell.RuntimesNone,
		Nonce:       nonce,
		CSRFHeaders: csrfHeaders,
		Brand:       brandLockup(name),
		HeadExtra:   brandHeadLink,
		PageProps:   pageProps(manifest.ThemeColor),
		NavSurfaces: appshell.NavSurfaces{ //nolint:exhaustruct_v5 // the other knobs keep the shell's built-ins
			MobileBrand: brandLockup(name),
		},
	}

	// The page is public and unparametrized: no icon, description, gate or
	// carried parameter, and its navigation row keeps the defaults too.
	page := appshell.Page{ //nolint:exhaustruct_v5 // the zero values are the page's policy
		ID:      "home",
		Pattern: "GET /{$}",
		Title:   "Dashboard",
		Nav:     &appshell.NavEntry{}, //nolint:exhaustruct_v5 // an empty row lists the page under its own title
		Render: func(_ http.ResponseWriter, r *http.Request) (templ.Component, error) {
			return renderDashboard(r, census, version)
		},
	}

	builder := appshell.New(config)
	builder.Page(page)

	return builder.Build() //nolint:wrapcheck // the shell's Rejection already lists every problem
}

// pageProps is the shell's PageProps hook: the tab icon is the service's
// own, and the theme colors are the manifest's, the ones the mark was drawn
// with, so the browser's chrome matches the mark in light and in dark mode.
func pageProps(themeColor string) func(*http.Request, layout.PageProps) layout.PageProps {
	return func(_ *http.Request, props layout.PageProps) layout.PageProps {
		props.Favicon = brand.FaviconRoute
		props.ThemeColor = themeColor
		props.DarkThemeColor = themeColor

		return props
	}
}

// brandHeadLink is the shell's HeadExtra hook: the brand links the library's
// document leaves out (brand.templ lists them).
func brandHeadLink(*http.Request) templ.Component { //nolint:ireturn // the hook's type is appshell.Config.HeadExtra's
	return brandHead()
}

// nonce is the shell's Nonce hook: the nonce of the request, read from the
// context the security package's nonce middleware fills. Without that
// middleware it answers "", and the shell emits no nonce attribute.
func nonce(r *http.Request) string {
	return security.NonceFromContext(r.Context())
}

// csrfHeaders is the shell's CSRFHeaders hook: the JSON of the body's
// hx-headers attribute, naming the header that carries the CSRF token. It is
// the JSON alone; httputil.CSRFTokenHXHeaders returns the whole attribute,
// which the shell would set as the attribute's value.
func csrfHeaders(r *http.Request) string {
	token := httputil.CSRFTokenFromRequest(r)
	if token == "" {
		return ""
	}

	value, err := json.Marshal(map[string]string{httputil.DefaultCSRFHeaderName: token})
	if err != nil {
		return ""
	}

	return string(value)
}
