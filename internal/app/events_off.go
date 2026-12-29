//go:build !events

package app

import "context"

// wireEvents is the no-event half of the tagged seam: the default binary
// carries zero event-sourcing weight, and Serve gets a no-op configure (nil
// options are skipped) and a no-op release.
func wireEvents(context.Context)  (serviceOption, func(context.Context) error, error) {
	return nil, func(context.Context) error { return nil }, nil
}
