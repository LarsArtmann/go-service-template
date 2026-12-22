package views

import (
	"encoding/json/v2"
	"net/http"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/security"
	"github.com/larsartmann/httputil"
)

// NewShell builds the browser UI: the shell's frame around one page, the
// service's status at GET /{$}. name and version suffix every document title.
// Build is the one error gate: an invalid declaration comes back as one
// Rejection that lists every problem.
func NewShell(name, version string) (*appshell.Shell, error) {
	// The policy axes keep their defaults: no runtime script, plain
	// navigation, the script theme and a per-request nonce.
	config := appshell.Config{ //nolint:exhaustruct_v5 // the defaults are the policy here
		Title:       name + " " + version,
		Runtimes:    appshell.RuntimesNone,
		Nonce:       nonce,
		CSRFHeaders: csrfHeaders,
	}

	// The page is public and unparametrized: no icon, description, gate or
	// carried parameter, and its navigation row keeps the defaults too.
	page := appshell.Page{ //nolint:exhaustruct_v5 // the zero values are the page's policy
		ID:      "home",
		Pattern: "GET /{$}",
		Title:   "Home",
		Nav:     &appshell.NavEntry{}, //nolint:exhaustruct_v5 // an empty row lists the page under its own title
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return home(version), nil
		},
	}

	builder := appshell.New(config)
	builder.Page(page)

	return builder.Build() //nolint:wrapcheck // the shell's Rejection already lists every problem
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
