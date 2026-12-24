// Package routingtest provides the test double for routing.Registrar: a
// plain mux behind the seam, so route-package tests exercise what the
// composition root passes them without booting a service.
package routingtest

import (
	"errors"
	"net/http"
	"testing"
)

// ErrRefused is the refusal a test arms a Registrar with, and the one
// AssertPanicsWith then expects back.
var ErrRefused = errors.New("register route: rejected")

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

// AssertPanicsWith runs fn and fails the test unless fn panics with an
// error that carries refusal. A Mount returns no error, so a panic is the
// only way it can stop on a refused pattern before it serves a
// half-registered UI; this is the assertion every route package's refusal
// test makes.
func AssertPanicsWith(t *testing.T, refusal error, fn func()) {
	t.Helper()

	defer func() {
		value, ok := recover().(error)
		if !ok {
			t.Fatalf("the call went on past the registrar's refusal; recover() = %v", value)
		}

		if !errors.Is(value, refusal) {
			t.Fatalf("the call panicked with %v, want one that carries the registrar's refusal %v", value, refusal)
		}
	}()

	fn()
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
