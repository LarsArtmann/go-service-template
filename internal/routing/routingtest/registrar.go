// Package routingtest provides the test double for routing.Registrar: a
// plain mux behind the seam, so route-package tests exercise what the
// composition root passes them without booting a service.
package routingtest

import "net/http"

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
