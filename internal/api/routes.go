// Package api owns the service's JSON routes. Both example routes are the
// httpx return-(T, error) shape: nil error → JSON 200, classified error →
// the no-leak error contract (same taxonomy as the preset's error pages).
package api

import (
	"net/http"

	"github.com/larsartmann/go-appkit/httpx"
	errorfamily "github.com/larsartmann/go-error-family"
)

// Deps carries what handlers need. Keep it explicit — no package globals.
type Deps struct {
	Version string
}

type statusResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// createExampleRequest is the wire adapter for POST /api/examples: every
// field carries a json tag, and an untagged domain struct is never bound.
type createExampleRequest struct {
	Name string `json:"name"`
}

// Validate is the hook httpx.ResultHandlerWithValidation runs after the
// decode and before the handler. A field failure is a classified Rejection
// so the client gets 400 with this code; a plain error would classify as
// Transient and answer 503 with the family default message.
func (r createExampleRequest) Validate() error {
	if r.Name == "" {
		return errorfamily.NewRejection("example.name_required", "name is required")
	}

	return nil
}

// exampleResponse echoes the bound request; a real command would return
// the resource it created.
type exampleResponse struct {
	Name string `json:"name"`
}

// Register mounts every route. Pattern strings are ServeMux patterns —
// method + path; unmatched paths fall through to the preset's pretty 404.
func Register(mux *http.ServeMux, deps Deps) {
	// The status body is byte-stable for one build, so Conditional can hash
	// it into a strong ETag: a poller that sends If-None-Match gets a 304
	// instead of the body, and a plain GET is unchanged.
	mux.Handle("GET /api/status", httpx.Conditional(httpx.ResultHandler(
		func(_ *httpx.Context) (*statusResponse, error) {
			return &statusResponse{Status: "ok", Version: deps.Version}, nil
		},
	)))

	// The body decodes into createExampleRequest and its Validate runs
	// before the handler; a decode or validation failure renders as a 400
	// Rejection whose code names the failing rule.
	mux.Handle("POST /api/examples", httpx.ResultHandlerWithValidation(
		func(_ *httpx.Context, in createExampleRequest) (*exampleResponse, error) {
			return &exampleResponse{Name: in.Name}, nil
		},
	))
}
