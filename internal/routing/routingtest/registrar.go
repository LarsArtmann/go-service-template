// Package routingtest provides the test double for routing.Registrar: a
// plain mux behind the seam, so route-package tests exercise what the
// composition root passes them without booting a service, plus the one
// assertion every Mount's refusal test makes.
package routingtest

import (
	"errors"
	"net/http"
	"testing"

	"github.com/example/go-service-template/internal/routing"
	errorfamily "github.com/larsartmann/go-error-family"
)

// Registrar stands in for the preset's Service. Every route a package
// registers is served from Mux, exactly as the service serves it, and what
// was asked for (pattern, summary) is recorded for assertions.
type Registrar struct {
	Mux       *http.ServeMux
	summaries map[string]string
	err       error
}

// New returns an empty Registrar.
func New() *Registrar {
	return &Registrar{Mux: http.NewServeMux(), summaries: map[string]string{}, err: nil}
}

// Fail makes every following Handle return err without mounting anything —
// the seam's error path, which the service exercises with a bad pattern.
func (r *Registrar) Fail(err error) {
	r.err = err
}

// AssertStopsOnRefusal runs mount with a Registrar that refuses every
// pattern, and fails the test unless mount panics carrying that refusal. A
// Mount returns no error, so a panic is the only way it can stop before it
// serves a half-registered UI.
func AssertStopsOnRefusal(t *testing.T, mount func(routing.Registrar)) {
	t.Helper()

	refused := errorfamily.NewOrchestration("route.refused", "register route: rejected")

	registrar := New()
	registrar.Fail(refused)

	defer func() {
		value, ok := recover().(error)
		if !ok {
			t.Fatalf("the mount went on past the registrar's refusal; recover() = %v", value)
		}

		if !errors.Is(value, refused) {
			t.Fatalf("the mount panicked with %v, want one that carries the registrar's refusal %v", value, refused)
		}
	}()

	mount(registrar)
}

// Handle implements routing.Registrar.
func (r *Registrar) Handle(pattern string, handler http.Handler, summary string) error {
	if r.err != nil {
		return r.err
	}

	r.Mux.Handle(pattern, handler)
	r.summaries[pattern] = summary

	return nil
}

// Summary is the one-line summary a route was registered with, or "" for a
// pattern that was never registered.
func (r *Registrar) Summary(pattern string) string {
	return r.summaries[pattern]
}
