package app

import (
	"bufio"
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	appkit "github.com/larsartmann/go-appkit"
	appkitotel "github.com/larsartmann/go-appkit/otel"
	appkitpreset "github.com/larsartmann/go-appkit/preset"
	"github.com/larsartmann/go-appkit/realtime"
	"github.com/larsartmann/go-appkit/testkit"
	"github.com/larsartmann/go-sse"
)

// The leg tests boot the composition root with one leg switched on and
// observe what that leg actually does through the full chain — the same
// pairing an adopter's deployment gets. env-first variants prove the frozen
// env grammar; option variants prove the code path an adopter needs when a
// leg must carry configuration the grammar cannot express.

// strictSecurity pins the strict profile in code, with the allowlist the
// grammar cannot carry: APPKIT_SECURITY=strict without Config.Security
// origins is exactly the gap preset v0.1.2 turned into a fail-fast
// Rejection (go-appkit #84).
func strictSecurity() presetOption {
	return func(preset *appkitpreset.Config) {
		preset.Security = &appkitpreset.SecurityConfig{
			Enabled: true,
			Profile: appkitpreset.SecurityStrict,
			Origins: []string{"https://trusted.example"},
		}
	}
}

func TestLeg_SecurityStandardViaEnvAddsProductionHeaders(t *testing.T) {
	pinPresetLegs(t)
	t.Setenv("APPKIT_SECURITY", "standard")

	ts := serveChain(t, &Config{Addr: testkit.FreeAddr(t), LogLevel: "info"})

	status := chainDo(t, ts, http.MethodGet, "/api/status", "", nil)
	if status.Code != http.StatusOK {
		t.Fatalf("GET /api/status status = %d, want 200", status.Code)
	}

	for header, want := range map[string]string{
		"Strict-Transport-Security": "",
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "",
		"Referrer-Policy":           "",
	} {
		if got := status.Header.Get(header); got == "" && want == "" {
			t.Errorf("GET /api/status carries no %q header; the standard profile should ship it", header)
		} else if want != "" && got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}

	oversized := strings.Repeat("x", (1<<20)+1)
	tooBig := chainDo(t, ts, http.MethodPost, "/api/examples", oversized, nil)
	// The limit is enforced on the byte stream (http.MaxBytesReader). Through
	// an httpx bind route it surfaces as 400 bind.unreadable_body — httpx's
	// bind classifies the read failure before the typed 413 mapping can; a
	// non-bind surface would render the MaxBytesError as 413.
	if tooBig.Code != http.StatusBadRequest ||
		!strings.Contains(tooBig.Body, "bind.unreadable_body") {
		t.Errorf("a body over the standard 1 MiB limit: status = %d, want 400 bind.unreadable_body; body: %s",
			tooBig.Code, tooBig.Body)
	}

	if strings.Contains(tooBig.Body, strings.Repeat("x", 64)) {
		t.Errorf("the oversized body leaked into the error response: %s", tooBig.Body[:200])
	}
}

func TestLeg_SecurityStrictViaEnvNeedsOriginsInCode(t *testing.T) {
	pinPresetLegs(t)
	t.Setenv("APPKIT_SECURITY", "strict")

	svc, err := newService(&Config{Addr: unbindableAddr, LogLevel: "info"})
	if err == nil {
		_ = svc.Close()

		t.Fatal("newService() error = nil, want the strict-without-origins rejection")
	}

	if !strings.Contains(err.Error(), "preset.strict_origins_missing") {
		t.Fatalf("newService() error = %v, want the preset.strict_origins_missing rejection", err)
	}
}

func TestLeg_SecurityStrictWithOriginsAllowsListedAndRejectsForeign(t *testing.T) {
	pinPresetLegs(t)

	ts := serveChain(t, &Config{Addr: testkit.FreeAddr(t), LogLevel: "info"}, strictSecurity())

	anonymous := chainDo(t, ts, http.MethodGet, "/api/status", "", nil)
	if anonymous.Code != http.StatusOK {
		t.Errorf("a request with no Origin (curl, machine clients): status = %d, want 200", anonymous.Code)
	}

	trusted := chainDo(t, ts, http.MethodGet, "/api/status", "",
		map[string]string{"Origin": "https://trusted.example"})
	if trusted.Code != http.StatusOK {
		t.Errorf("a request from the allowlisted origin: status = %d, want 200", trusted.Code)
	}

	foreign := chainDo(t, ts, http.MethodGet, "/api/status", "",
		map[string]string{"Origin": "https://evil.example"})
	if foreign.Code != http.StatusForbidden {
		t.Errorf("a request from a foreign origin: status = %d, want 403; body: %s",
			foreign.Code, foreign.Body)
	}

	if !strings.Contains(foreign.Body, "ORIGIN_REJECTED") {
		t.Errorf("the 403 body = %s, want the origin check's machine-readable code", foreign.Body)
	}
}

func TestLeg_OTelOnViaEnvBootsWithoutACollector(t *testing.T) {
	pinPresetLegs(t)
	t.Setenv("APPKIT_OTEL", "on")

	ts := serveChain(t, &Config{Addr: testkit.FreeAddr(t), LogLevel: "info"})

	status := chainDo(t, ts, http.MethodGet, "/api/status", "", nil)
	if status.Code != http.StatusOK {
		t.Fatalf("GET /api/status status = %d, want 200 (the otel leg must not change serving)", status.Code)
	}
}

// TestLeg_OTelEmitsAServerSpanPerRequest pins what the leg buys: with a
// stdout exporter wired through the preset's otel config, one request leaves
// one server span, flushed by the same shutdown hooks production uses.
func TestLeg_OTelEmitsAServerSpanPerRequest(t *testing.T) {
	pinPresetLegs(t)

	var spans strings.Builder

	ts := serveChain(t, &Config{Addr: testkit.FreeAddr(t), LogLevel: "info"},
		func(preset *appkitpreset.Config) {
			preset.OTEL = &appkitpreset.OTELConfig{
				Enabled:     true,
				ServiceName: "chain-test",
				Options:     []appkitotel.SetupOption{appkitotel.WithStdoutExporter(&spans)},
			}
		})

	status := chainDo(t, ts, http.MethodGet, "/api/status", "", nil)
	if status.Code != http.StatusOK {
		t.Fatalf("GET /api/status status = %d, want 200", status.Code)
	}

	shutdownCtx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	if err := ts.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("ts.Shutdown() error = %v (the otel flush hook must not fail)", err)
	}

	if !strings.Contains(spans.String(), "GET /api/status") {
		t.Errorf("the exported spans do not name the served route; spans:\n%s", spans.String())
	}
}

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
