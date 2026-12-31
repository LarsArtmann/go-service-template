// Package api owns the service's JSON routes. Both example routes are the
// httpx return-(T, error) shape: nil error → JSON 200, classified error →
// the no-leak error contract (same taxonomy as the preset's error pages).
package api

import (
	"net/http"

	"github.com/example/go-service-template/internal/routing"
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

// Register mounts every route on the registrar. Pattern strings are
// ServeMux patterns — method + path; unmatched paths fall through to the
// preset's pretty 404. The composition root passes the preset's Service, so
// each route is served AND listed under its summary; a pattern the mux
// rejects comes back as an error (appkit.route_rejected) instead of the
// panic the bare mux raises.
func Register(r routing.Registrar, deps Deps) error {
	// The status body is byte-stable for one build, so Conditional can hash
	// it into a strong ETag: a poller that sends If-None-Match gets a 304
	// instead of the body, and a plain GET is unchanged.
	if err := r.Handle("GET /api/status", httpx.Conditional(httpx.ResultHandler(
		func(_ *httpx.Context) (*statusResponse, error) {
			return &statusResponse{Status: "ok", Version: deps.Version}, nil
		},
	)), "service status and build version, ETag-cached"); err != nil {
		return errorfamily.Wrapf(err, errorfamily.Classify(err), "api.register_status",
			"register GET /api/status")
	}

	// The body decodes into createExampleRequest and its Validate runs
	// before the handler; a decode or validation failure renders as a 400
	// Rejection whose code names the failing rule. A success is 201 Created:
	// the route creates the resource, so it answers like one
	// (httpx.WithStatus carries the non-default 2xx beside the payload).
	if err := r.Handle("POST /api/examples", httpx.ResultHandlerWithValidation(
		func(_ *httpx.Context, in createExampleRequest) (httpx.Status[exampleResponse], error) {
			return httpx.WithStatus(http.StatusCreated, exampleResponse(in)), nil
		},
	), "create an example"); err != nil {
		return errorfamily.Wrapf(err, errorfamily.Classify(err), "api.register_examples",
			"register POST /api/examples")
	}

	return nil
}
