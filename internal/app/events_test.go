//go:build events

package app

import (
	"context"
	"io"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	appkitpreset "github.com/larsartmann/go-appkit/preset"
	"github.com/larsartmann/go-appkit/testkit"
)

// TestWireEvents_FillsTheLifecycleSeams pins the contract the composition
// root relies on: the configure option starts the projections, gates
// readiness and joins shutdown, and release is callable as the early-failure
// safety net (Shutdown is idempotent, so both may run).
func TestWireEvents_FillsTheLifecycleSeams(t *testing.T) {
	t.Setenv("APP_EVENTS_DSN", filepath.Join(t.TempDir(), "events.db"))

	ctx := t.Context()

	configure, release, err := wireEvents(ctx)
	if err != nil {
		t.Fatalf("wireEvents() error = %v", err)
	}

	if configure == nil {
		t.Fatal("wireEvents() configure = nil, want an option that fills the lifecycle seams")
	}

	var preset appkitpreset.Config //nolint:exhaustruct_v5 // the test fills only what configure touches

	configure(&preset)

	if len(preset.StartHooks) != 1 {
		t.Errorf("StartHooks = %d hooks, want the projection starter", len(preset.StartHooks))
	}

	if len(preset.ShutdownHooks) != 1 {
		t.Errorf("ShutdownHooks = %d hooks, want the event service shutdown", len(preset.ShutdownHooks))
	}

	if preset.ReadyCheck == nil {
		t.Fatal("ReadyCheck = nil, want the event service's ready check gating /readyz")
	}

	if err := release(context.WithoutCancel(ctx)); err != nil {
		t.Errorf("release() error = %v, want a clean early-failure shutdown", err)
	}
}

// TestServe_WiresTheEventServiceEndToEnd boots the tagged binary's real
// path: Serve opens the store, the projections start after the listener
// binds, readiness goes green through the event service's ready check, and a
// cancelled context drains cleanly with the store closed.
func TestServe_WiresTheEventServiceEndToEnd(t *testing.T) {
	pinPresetLegs(t)
	t.Setenv("APP_EVENTS_DSN", filepath.Join(t.TempDir(), "events.db"))

	addr := testkit.FreeAddr(t)

	ctx, cancel := context.WithCancel(t.Context())

	serveErr := make(chan error, 1)

	go func() {
		serveErr <- Serve(ctx, &Config{Addr: addr, LogLevel: "info"})
	}()

	if !waitReady(t, addr, 15*time.Second) {
		cancel()

		t.Fatal("GET /readyz never went 200 in time; the event service's ready check is not wired")
	}

	cancel()

	select {
	case err := <-serveErr:
		if err != nil {
			t.Fatalf("Serve() error = %v, want a clean return after cancel", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("Serve() did not return within 15s of cancel; the drain hangs")
	}
}

// waitReady polls /readyz until it answers 200 (readiness is gated on the
// event service's ready check) or the budget runs out.
func waitReady(t *testing.T, addr string, budget time.Duration) bool {
	t.Helper()

	deadline := time.Now().Add(budget)

	for time.Now().Before(deadline) {
		pollCtx, pollCancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)

		request, err := http.NewRequestWithContext(pollCtx, http.MethodGet, "http://"+addr+"/readyz", nil)
		if err == nil {
			var response *http.Response

			response, err = http.DefaultClient.Do(request)
			if err == nil {
				_, _ = io.Copy(io.Discard, response.Body)
				_ = response.Body.Close()

				if response.StatusCode == http.StatusOK {
					pollCancel()

					return true
				}
			}
		}

		pollCancel()
		time.Sleep(50 * time.Millisecond)
	}

	return false
}
