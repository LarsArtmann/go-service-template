// Package views mounts the browser UI: the shell's frame and the pages
// inside it. Pretty 404/405 come from the preset's errorpages spine — this
// package only adds real pages.
package views

import (
	"github.com/example/go-service-template/internal/brand"
	"github.com/example/go-service-template/internal/routing"
)

// Mount builds the shell and registers its pages on svc, the preset's
// Service in the composition root, after the brand files the shell's
// document links. The page table is static code that every test run builds,
// so a shell that does not build, or a pattern svc refuses, is a bug in this
// package: Mount panics with that error rather than return one that only
// such a bug could produce.
func Mount(svc routing.Registrar, name, version string) {
	brand.Mount(svc)

	shell, err := NewShell(name, version)
	if err != nil {
		panic(err)
	}

	if err = shell.Mount(svc); err != nil {
		panic(err)
	}
}
