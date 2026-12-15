// Package views mounts the templ pages. Pretty 404/405 come from the
// preset's errorpages spine — this package only adds real pages.
package views

import (
	"fmt"

	"github.com/a-h/templ"
	"github.com/example/go-service-template/internal/routing"
)

// Mount registers every page on the registrar (the preset's Service in the
// composition root). A rejected pattern comes back as an error.
func Mount(r routing.Registrar, version string) error {
	if err := r.Handle("GET /{$}", templ.Handler(hello(version)), "index page"); err != nil {
		return fmt.Errorf("mount GET /{$}: %w", err)
	}

	return nil
}
