//go:build events

package events_test

import (
	"os"
	"testing"

	"github.com/example/go-service-template/internal/events"
)

// The skeleton's wiring comment, executed: New opens the SQLite file named
// by its DSN, the projection host and dead-letter store exist as the
// package doc promises, and StartProjections plus Shutdown run a clean
// lifecycle. The DSN is relative to the working directory, so the test
// works inside a temporary one.
func TestSkeletonWiringRunsItsLifecycle(t *testing.T) {
	t.Chdir(t.TempDir())

	ctx := t.Context()

	service, err := events.New(ctx, "events.db")
	if err != nil {
		t.Fatalf("construct event service: %v", err)
	}

	if _, statErr := os.Stat("events.db"); statErr != nil {
		t.Errorf("event store file missing after New: %v", statErr)
	}

	if service.Host() == nil {
		t.Fatal("projection host is nil: the documented es.Host().Register call would panic")
	}

	if service.DeadLetterStore() == nil {
		t.Fatal("dead-letter store is nil: the skeleton enables the DLQ")
	}

	if err := service.StartProjections(ctx); err != nil {
		t.Fatalf("start projections: %v", err)
	}

	if err := service.Shutdown(ctx); err != nil {
		t.Fatalf("shut down event service: %v", err)
	}
}
