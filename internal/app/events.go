//go:build events

package app

import (
	"context"
	"fmt"

	"github.com/LarsArtmann/stargazer-log/internal/events"
	"github.com/larsartmann/go-appkit/config"
	appkitpreset "github.com/larsartmann/go-appkit/preset"
)

// eventConfig is the tagged build's own settings. The default binary never
// compiles this file, so the key exists only when the service is built with
// -tags events.
type eventConfig struct {
	DSN string `default:"events.db" env:"APP_EVENTS_DSN"`
}

// wireEvents builds the event service the tagged binary wires into the
// composition root: projections start in a preset StartHook (after the
// listener binds, before serving), readiness is gated on the service's ready
// check, and Shutdown joins the spine's shutdown hooks (after the HTTP
// service is fully down, last thing before exit). The returned release is
// the early-failure safety net: when newService fails after the event
// service was opened, it closes what the hooks would have closed.
func wireEvents(ctx context.Context) (serviceOption, func(context.Context) error, error) {
	eventCfg, err := config.Load[eventConfig]()
	if err != nil {
		return nil, nil, fmt.Errorf("load event config: %w", err)
	}

	eventService, err := events.New(ctx, eventCfg.DSN)
	if err != nil {
		return nil, nil, fmt.Errorf("open event service: %w", err)
	}

	configure := func(preset *appkitpreset.Config, _ *serviceOverrides) {
		preset.StartHooks = append(preset.StartHooks, func(hookCtx context.Context) error {
			return eventService.StartProjections(hookCtx)
		})
		preset.ReadyCheck = eventService.ReadyCheck
		preset.ShutdownHooks = append(preset.ShutdownHooks, func(context.Context) error {
			return eventService.Shutdown(context.WithoutCancel(ctx))
		})
	}

	release := func(context.Context) error {
		return eventService.Shutdown(context.WithoutCancel(ctx))
	}

	return configure, release, nil
}
