package app

import (
	"bufio"
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	appkit "github.com/larsartmann/go-appkit"
	appkitpreset "github.com/larsartmann/go-appkit/preset"
	"github.com/larsartmann/go-appkit/realtime"
	"github.com/larsartmann/go-appkit/testkit"
	"github.com/larsartmann/go-sse"
)

// TestLeg_RealtimeStreamsAnEventUnderNoWriteTimeout pins the #109 pairing:
// SSE needs WriteTimeout off (or long), because the preset passes it
// verbatim and the default 30 s cuts an idle stream mid-flight. The hub
// arrives through the config's out-field, so the test broadcasts on the same
// hub the service serves.
func TestLeg_RealtimeStreamsAnEventUnderNoWriteTimeout(t *testing.T) {
	pinPresetLegs(t)

	var hub *realtime.Hub

	ts := serveChain(t, &Config{Addr: testkit.FreeAddr(t), LogLevel: "info"},
		func(preset *appkitpreset.Config) {
			preset.Timeouts.WriteTimeout = appkit.NoTimeout
			preset.Realtime = &appkitpreset.RealtimeConfig{Enabled: true, Hub: &hub}
		})

	if hub == nil {
		t.Fatal("the preset did not hand the hub back through RealtimeConfig.Hub")
	}

	requestCtx, cancel := context.WithCancel(t.Context())
	defer cancel()

	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, ts.FullChainURL+"/events", nil)
	if err != nil {
		t.Fatalf("build GET /events: %v", err)
	}

	request.Header.Set("Accept", "text/event-stream")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("GET /events: %v", err)
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK ||
		!strings.HasPrefix(response.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("GET /events = %d %s, want 200 text/event-stream",
			response.StatusCode, response.Header.Get("Content-Type"))
	}

	lines := make(chan string, 64)
	streamDone := make(chan struct{})

	go func() {
		defer close(streamDone)

		scanner := bufio.NewScanner(response.Body)
		for scanner.Scan() {
			lines <- scanner.Text()
		}

		if err := scanner.Err(); err != nil {
			t.Errorf("read /events stream: %v", err)
		}
	}()

	waitSubscriber(t, hub, streamDone)

	hub.Broadcast(sse.Event{Event: "chain", Data: "hello through the realtime leg"})

	stream := readStreamUntil(t, streamDone, lines,
		"event: chain", "hello through the realtime leg")

	if !strings.Contains(stream, "event: chain") || !strings.Contains(stream, "hello through the realtime leg") {
		t.Errorf("the stream does not carry the broadcast event; got:\n%s", stream)
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer shutdownCancel()

	if err := hub.Shutdown(shutdownCtx); err != nil {
		t.Errorf("hub.Shutdown() error = %v", err)
	}
}

// TestLeg_RealtimeOnViaEnvMountsTheStream proves the env side of the leg:
// APPKIT_REALTIME=on mounts the stream without any code, and the hub stays
// internal to the preset (an adopter without the out-field can still be a
// producer through the preset's own surfaces).
func TestLeg_RealtimeOnViaEnvMountsTheStream(t *testing.T) {
	pinPresetLegs(t)
	t.Setenv("APPKIT_REALTIME", "on")

	ts := serveChain(t, &Config{Addr: testkit.FreeAddr(t), LogLevel: "info"})

	requestCtx, cancel := context.WithCancel(t.Context())

	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, ts.FullChainURL+"/events", nil)
	if err != nil {
		cancel()

		t.Fatalf("build GET /events: %v", err)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		cancel()

		t.Fatalf("GET /events: %v", err)
	}

	if response.StatusCode != http.StatusOK ||
		!strings.HasPrefix(response.Header.Get("Content-Type"), "text/event-stream") {
		_ = response.Body.Close()
		cancel()

		t.Fatalf("GET /events = %d %s, want 200 text/event-stream",
			response.StatusCode, response.Header.Get("Content-Type"))
	}

	_ = response.Body.Close()
	cancel()
}

func TestLeg_MetricsAnswerBehindBasicAuth(t *testing.T) {
	pinPresetLegs(t)

	ts := serveChain(t, &Config{
		Addr:        testkit.FreeAddr(t),
		LogLevel:    "info",
		MetricsUser: "prom",
		MetricsPass: "secret",
	})

	unauthorized := chainDo(t, ts, http.MethodGet, "/metrics", "", nil)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Errorf("GET /metrics without credentials: status = %d, want 401", unauthorized.Code)
	}

	authorized := chainDo(t, ts, http.MethodGet, "/metrics", "",
		map[string]string{"Authorization": "Basic cHJvbTpzZWNyZXQ="})
	if authorized.Code != http.StatusOK {
		t.Fatalf("GET /metrics with credentials: status = %d, want 200; body: %s",
			authorized.Code, authorized.Body)
	}

	if !strings.Contains(authorized.Body, "appkit_build_info") {
		t.Errorf("the metrics page does not carry appkit_build_info; body:\n%s", authorized.Body)
	}
}

// TestLeg_LogFormatViaEnvIsRejectedBeforeRun walks the env chain end to end:
// Load passes the raw string through, Serve rejects it before any listener
// binds, and the rejection names the rule.
func TestLeg_LogFormatViaEnvIsRejectedBeforeRun(t *testing.T) {
	pinPresetLegs(t)
	t.Setenv("APP_LOG_FORMAT", "xml")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.LogFormat != "xml" {
		t.Fatalf("Load() LogFormat = %q, want the env value verbatim", cfg.LogFormat)
	}

	if err := Serve(t.Context(), cfg); err == nil {
		t.Fatal("Serve() error = nil, want the log.format_invalid rejection")
	} else if !strings.Contains(err.Error(), "log.format_invalid") {
		t.Fatalf("Serve() error = %v, want the log.format_invalid rejection", err)
	}
}

func TestLeg_LogFormatViaEnvBoots(t *testing.T) {
	pinPresetLegs(t)
	t.Setenv("APP_LOG_FORMAT", "json")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	cfg.Addr = testkit.FreeAddr(t)

	ts := serveChain(t, cfg)

	status := chainDo(t, ts, http.MethodGet, "/healthz", "", nil)
	if status.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want 200 (json log format must not change serving)", status.Code)
	}
}

// waitSubscriber polls the hub until the SSE client registered, without
// sleeping past the stream's own lifetime.
func waitSubscriber(t *testing.T, hub *realtime.Hub, streamDone <-chan struct{}) {
	t.Helper()

	deadline := time.After(15 * time.Second)

	for hub.SubscriberCount() != 1 {
		select {
		case <-streamDone:
			t.Fatal("the SSE stream closed before a subscriber registered")
		case <-deadline:
			t.Fatalf("no subscriber after 15s; SubscriberCount = %d", hub.SubscriberCount())
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// readStreamUntil drains SSE lines until both markers arrived (or the
// window closes), so the broadcast is asserted as soon as it lands.
func readStreamUntil(
	t *testing.T,
	streamDone <-chan struct{},
	lines <-chan string,
	markers ...string,
) string {
	t.Helper()

	var stream strings.Builder

	deadline := time.After(10 * time.Second)

	for {
		select {
		case line, ok := <-lines:
			if !ok {
				return stream.String()
			}

			stream.WriteString(line)
			stream.WriteString("\n")

			complete := true
			for _, marker := range markers {
				if !strings.Contains(stream.String(), marker) {
					complete = false

					break
				}
			}

			if complete {
				return stream.String()
			}
		case <-streamDone:
			return stream.String()
		case <-deadline:
			return stream.String()
		}
	}
}
