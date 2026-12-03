//go:build events

// Package events is the event-sourcing skeleton: a lifecycle-managed
// cqrs.EventService with the projection DLQ on. Nothing imports it until an
// adopter wires it into app.Serve, so the default binary carries zero
// event-sourcing weight until the domain needs it. It is build-tag-gated
// (enable with `go build -tags events`); delete this file if the service
// stays CRUD.
//
// Wiring it in (inside app.Serve, behind the same tag):
//
//	es, err := events.New(ctx)
//	if err != nil {
//		return err
//	}
//	if err := es.Host().Register(myProjection); err != nil {
//		return err
//	}
//	if err := es.StartProjections(ctx); err != nil {
//		return err
//	}
//
// Pass the run context that lives as long as the process: a helper-scoped
// context stops every projection worker once the helper returns. Compose
// es.ReadyCheck into the preset's ReadyCheck and append es.Shutdown to its
// ShutdownHooks, so projection health and shutdown join the spine. Full
// contracts: the cqrs module README.
//
// Redelivery and retry are the consumer's choice; the wrapper installs
// none. Projection failures are re-attempted by the host (its restart
// budget: EventConfig.HostOptions with projectionhost.WithMaxRestarts and
// WithBackoff) and poison events end in the DLQ. A transient command or
// query failure is not retried: append the cqrs-lite retry middleware
// before constructing the service
// (github.com/larsartmann/go-cqrs-lite/middleware/v4):
//
//	cfg := cqrs.EventConfig{DSN: "events.db", DLQ: &cqrs.DLQConfig{}}
//	retry := middleware.DefaultRetryConfig()
//	cfg.CommandMiddleware = append(cqrs.DefaultCommandMiddleware(logger, nil),
//		middleware.CommandRetry(retry))
//	cfg.QueryMiddleware = append(cfg.QueryMiddleware, middleware.QueryRetry(retry))
//	es, err := cqrs.NewEventService(cfg)
//
// The default retries only Transient errors and, once the attempts are used
// up, returns an Infrastructure error with code middleware.retry_exhausted
// (RetryConfig.OnDeadLetter sees those first). Start from
// DefaultRetryConfig: a partial RetryConfig fails its validation and the
// middleware then fails every dispatch. EventRetry exists too, but the
// wrapper has no field that takes an event.Middleware.
package events

import (
	"context"
	"fmt"

	"github.com/larsartmann/go-appkit/cqrs"
)

// New builds the event service with the canonical template posture: SQLite
// DSN, projection host logging into the default logger, DLQ enabled (poison
// events quarantined, not fatal). Swap Driver/DSN per deployment, or set
// ConfigPath to load them from YAML under CQRS_ env overrides.
func New(_ context.Context) (*cqrs.EventService, error) {
	service, err := cqrs.NewEventService(cqrs.EventConfig{ //nolint:exhaustruct_v5 // optional fields keep defaults
		DSN: "events.db",
		DLQ: &cqrs.DLQConfig{}, //nolint:exhaustruct_v5 // zero values are the DLQ defaults
	})
	if err != nil {
		return nil, fmt.Errorf("event service: %w", err)
	}

	return service, nil
}
