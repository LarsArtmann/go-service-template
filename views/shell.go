package views

import (
	"encoding/json"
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
	builder := appshell.New(appshell.Config{ //nolint:exhaustruct_v5 // the policy axes keep their defaults: no runtime script, plain navigation, the script theme, a per-request nonce
		Title:       name + " " + version,
		Runtimes:    appshell.RuntimesNone,
		Nonce:       nonce,
		CSRFHeaders: csrfHeaders,
	})

	builder.Page(appshell.Page{ //nolint:exhaustruct_v5 // the page is public and unparametrized: no icon, description, gate or carried parameter
		ID:      "home",
		Pattern: "GET /{$}",
		Title:   "Home",
		Nav:     &appshell.NavEntry{},
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) { //nolint:ireturn // appshell's page contract returns a templ.Component
			return home(version), nil
		},
	})

	return builder.Build() //nolint:wrapcheck // the shell's own Rejection already lists every problem; a prefix would name none of them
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

	value, _ := json.Marshal(map[string]string{httputil.DefaultCSRFHeaderName: token})

	return string(value)
}
