// Package routing names the seam between a service and its routes: the one
// method a route package needs to mount a route. A package written against
// Registrar is testable on a plain mux and, in the composition root, is
// handed the preset's Service — whose Handle both serves the route and
// records it for the endpoint listing, so a listing can never omit a route
// that was registered through it.
package routing

import "net/http"

// Registrar mounts a route. pattern is a ServeMux pattern ("GET
// /users/{id}", "/health"), and summary is the one-line description the
// service's endpoint listing shows next to it. A pattern the mux rejects
// comes back as an error instead of the panic http.ServeMux raises.
type Registrar interface {
	Handle(pattern string, handler http.Handler, summary string) error
}
