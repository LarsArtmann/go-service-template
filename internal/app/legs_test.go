package app

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	appkitotel "github.com/larsartmann/go-appkit/otel"
	appkitpreset "github.com/larsartmann/go-appkit/preset"
	"github.com/larsartmann/go-appkit/testkit"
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
	//art-dupl:accept env-leg tests share the boot/200 scaffold; each leg's observable effect is asserted after it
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
	//art-dupl:accept same env-leg boot scaffold; the otel span assertions follow in the same file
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
