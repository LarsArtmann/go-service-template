// Package views mounts the browser UI: the shell's frame and the pages
// inside it. Pretty 404/405 come from the preset's errorpages spine — this
// package only adds real pages.
package views

import (
	"context"

	"github.com/LarsArtmann/stargazer-log/internal/brand"
	"github.com/LarsArtmann/stargazer-log/internal/routing"
	"github.com/LarsArtmann/stargazer-log/internal/stars"
)

// StarsProvider serves the dashboard's star census. *stars.Service is the
// production implementation; the interface keeps the shell testable on a
// fixture.
type StarsProvider interface {
	Snapshot(ctx context.Context) (*stars.Snapshot, error)
	Refresh(ctx context.Context) (*stars.Snapshot, error)
	Authenticated() bool
}

// Mount builds the shell and registers its pages on svc, the preset's
// Service in the composition root, after the brand files the shell's
// document links. The page table is static code that every test run builds,
// so a shell that does not build, or a pattern svc refuses, is a bug in this
// package: Mount panics with that error rather than return one that only
// such a bug could produce.
func Mount(svc routing.Registrar, name, version string, census StarsProvider) {
	brand.Mount(svc)

	shell, err := NewShell(name, version, census)
	if err != nil {
		panic(err)
	}

	if err = shell.Mount(svc); err != nil {
		panic(err)
	}
}
