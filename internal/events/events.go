//go:build events

// Package events is the event-sourcing skeleton, wired into the composition
// root behind the same tag: a lifecycle-managed cqrs.EventService with the
// projection DLQ on. internal/app/events.go (tag `events`) calls New, starts
// the projections in a preset StartHook, gates readiness on the service's
// ready check and joins Shutdown to the spine's shutdown hooks — so an
// adopter flips the tag and the service carries the plumbing without any
// code. The default binary compiles internal/app/events_off.go instead and
// carries zero event-sourcing weight until the domain needs it. Delete this
// file and app/events.go if the service stays CRUD.
//
// Extending it (an adopter's first projection):
//
//	es, err := events.New(ctx, dsn)
//	if err != nil {
//		return err
//	}
//	if err := es.Host().Register(myProjection); err != nil {
//		return err
//	}
//	// StartProjections already runs in app's StartHook; Shutdown in its
//	// ShutdownHooks.
//
// Pass the run context that lives as long as the process: a helper-scoped
// context stops every projection worker once the helper returns. Full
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

// New builds the event service with the canonical template posture: a
// caller-supplied SQLite DSN (app wires APP_EVENTS_DSN, default events.db),
// projection host logging into the default logger, DLQ enabled (poison
// events quarantined, not fatal). Swap Driver/DSN per deployment, or set
// ConfigPath to load them from YAML under CQRS_ env overrides.
func New(_ context.Context, dsn string) (*cqrs.EventService, error) {
	service, err := cqrs.NewEventService(cqrs.EventConfig{ //nolint:exhaustruct_v5 // optional fields keep defaults
		DSN: dsn,
		DLQ: &cqrs.DLQConfig{}, //nolint:exhaustruct_v5 // zero values are the DLQ defaults
	})
	if err != nil {
		return nil, fmt.Errorf("event service: %w", err)
	}

	return service, nil
}
