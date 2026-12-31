package app

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	cgversion "github.com/larsartmann/cmdguard/v5/pkg/version"
	appkit "github.com/larsartmann/go-appkit"
	appkitpreset "github.com/larsartmann/go-appkit/preset"
)

const (
	// toolchainStamp has the shape cmdguard pkg/version derives from the
	// VCS settings a plain go build embeds.
	toolchainStamp = "abc1234-dirty"

	// ldflagsStamp stands in for the flake's -X stamp.
	ldflagsStamp = "v9.9.9"

	// unbindableAddr fails in net.Listen's port parsing, so no test can ever
	// bind a real port even if the rejection under test disappears.
	unbindableAddr = ":99999"
)

// TestName_IsASingleToken pins the one shape constraint a rename must keep.
// cmdguard derives the CLI root verb from Name's first word and the brand
// generator takes its initial, while every display surface uses Name
// verbatim, so a multi-word Name ("Stargazer Log") renames the wrong
// surface: the binary answers to the first word alone and the pinned
// unknown-verb test breaks only after the rename feels done. Failing here
// puts the error inside the rename flow's own `go test`, naming the fix.
func TestName_IsASingleToken(t *testing.T) {
	if fields := strings.Fields(Name); len(fields) != 1 {
		t.Fatalf(
			"Name = %q spans %d words; keep it a single token such as %q — it feeds the CLI root verb and the brand initial, and the display wording belongs in Short",
			Name,
			len(fields),
			strings.Join(fields, "-"),
		)
	}
}

func TestBuildVersion(t *testing.T) {
	tests := []struct {
		name      string
		stamped   string
		toolchain string
		want      string
	}{
		{
			name:      "the ldflags stamp wins over a toolchain stamp",
			stamped:   ldflagsStamp,
			toolchain: "abc1234",
			want:      ldflagsStamp,
		},
		{
			name:      "the flake's dirtyRev is a stamp too",
			stamped:   "abc1234-dirty",
			toolchain: unstamped,
			want:      "abc1234-dirty",
		},
		{
			name:      "an empty stamp yields to the toolchain stamp",
			stamped:   "",
			toolchain: toolchainStamp,
			want:      toolchainStamp,
		},
		{
			name:      "the unstamped sentinel yields to the toolchain stamp",
			stamped:   unstamped,
			toolchain: toolchainStamp,
			want:      toolchainStamp,
		},
		{
			name:      "no stamp anywhere reports the sentinel",
			stamped:   unstamped,
			toolchain: unstamped,
			want:      unstamped,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setStamps(t, tt.stamped, tt.toolchain)

			if got := BuildVersion(); got != tt.want {
				t.Fatalf("BuildVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewService_ReportsOneStampOnEverySurface(t *testing.T) {
	tests := []struct {
		name      string
		stamped   string
		toolchain string
		want      string
	}{
		{
			name:      "ldflags-stamped build, as the flake ships it",
			stamped:   ldflagsStamp,
			toolchain: unstamped,
			want:      ldflagsStamp,
		},
		{
			name:      "unstamped build, as a plain go build ships it",
			stamped:   unstamped,
			toolchain: toolchainStamp,
			want:      toolchainStamp,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pinPresetLegs(t)
			setStamps(t, tt.stamped, tt.toolchain)

			svc, err := newService(&Config{Addr: ":8080", LogLevel: "info"})
			if err != nil {
				t.Fatalf("newService() error = %v", err)
			}

			t.Cleanup(func() { _ = svc.Close() })

			var version struct {
				Version string `json:"version"`
			}

			if err := json.Unmarshal([]byte(get(t, svc.Mux, "/version")), &version); err != nil {
				t.Fatalf("decode GET /version: %v", err)
			}

			if version.Version != tt.want {
				t.Errorf("GET /version reports %q, want %q", version.Version, tt.want)
			}

			var status struct {
				Status  string `json:"status"`
				Version string `json:"version"`
			}

			if err := json.Unmarshal([]byte(get(t, svc.Mux, "/api/status")), &status); err != nil {
				t.Fatalf("decode GET /api/status: %v", err)
			}

			if status.Status != "ok" || status.Version != tt.want {
				t.Errorf("GET /api/status = %+v, want {ok %s}", status, tt.want)
			}

			if page := get(t, svc.Mux, "/"); !strings.Contains(page, "version "+tt.want+".") {
				t.Errorf("GET / does not carry the stamp; page:\n%s", page)
			}
		})
	}
}

func TestNewService_RejectsInvalidLogLevelBeforeRun(t *testing.T) {
	pinPresetLegs(t)

	svc, err := newService(&Config{Addr: unbindableAddr, LogLevel: "not-a-level"})
	if err == nil {
		_ = svc.Close()

		t.Fatal("newService() error = nil, want the log.level_invalid rejection")
	}

	if !strings.Contains(err.Error(), "log.level_invalid") {
		t.Fatalf("newService() error = %v, want the log.level_invalid rejection", err)
	}
}

func TestNewService_RejectsInvalidLogFormatBeforeRun(t *testing.T) {
	pinPresetLegs(t)

	svc, err := newService(&Config{Addr: unbindableAddr, LogLevel: "info", LogFormat: "xml"})
	if err == nil {
		_ = svc.Close()

		t.Fatal("newService() error = nil, want the log.format_invalid rejection")
	}

	if !strings.Contains(err.Error(), "log.format_invalid") {
		t.Fatalf("newService() error = %v, want the log.format_invalid rejection", err)
	}
}

// TestNewService_RejectsHalfConfiguredMetricsCredentials pins the guard the
// framework does not have: core refuses only a fully unauthenticated /metrics,
// so one half of the pair would mount Basic Auth with an empty half.
func TestNewService_RejectsHalfConfiguredMetricsCredentials(t *testing.T) {
	pinPresetLegs(t)

	tests := []struct {
		name string
		cfg  Config
	}{
		{name: "user without password", cfg: Config{Addr: unbindableAddr, LogLevel: "info", MetricsUser: "prometheus"}},
		{name: "password without user", cfg: Config{Addr: unbindableAddr, LogLevel: "info", MetricsPass: "secret"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, err := newService(&tt.cfg)
			if err == nil {
				_ = svc.Close()

				t.Fatal("newService() error = nil, want the app.metrics_credentials_incomplete rejection")
			}

			if !strings.Contains(err.Error(), "app.metrics_credentials_incomplete") {
				t.Fatalf("newService() error = %v, want the app.metrics_credentials_incomplete rejection", err)
			}
		})
	}
}

// TestNewService_OptionReachesThePresetConfig pins the seam's contract: an
// option runs after the service's own settings were mapped and changes what
// gets built. Serve passes none, so production keeps the legs env-driven.
// NoDashboard is NOT the observable here: it swaps the dashboard at /health
// for core's plain health family, which answers 200 either way.
func TestNewService_OptionReachesThePresetConfig(t *testing.T) {
	pinPresetLegs(t)

	plain, err := newService(&Config{Addr: unbindableAddr, LogLevel: "info"})
	if err != nil {
		t.Fatalf("newService() error = %v", err)
	}

	t.Cleanup(func() { _ = plain.Close() })

	if got := statusOf(t, plain.Mux, "/metrics"); got != http.StatusNotFound {
		t.Fatalf(
			"control: GET /metrics status = %d, want %d (metrics stay unmounted without credentials)",
			got, http.StatusNotFound,
		)
	}

	bare, err := newService(&Config{Addr: unbindableAddr, LogLevel: "info"}, func(cfg *appkitpreset.Config) {
		cfg.Metrics = &appkit.MetricsConfig{AllowUnauthenticated: true}
	})
	if err != nil {
		t.Fatalf("newService(with an option) error = %v", err)
	}

	t.Cleanup(func() { _ = bare.Close() })

	if got := statusOf(t, bare.Mux, "/metrics"); got != http.StatusOK {
		t.Fatalf("GET /metrics with a metrics config passed as an option: status = %d, want %d", got, http.StatusOK)
	}
}

// TestServe_RejectsInvalidLogLevelWithoutServing is the rejection path a bad
// env value takes: Load passes it through and Serve fails before Run.
func TestServe_RejectsInvalidLogLevelWithoutServing(t *testing.T) {
	//art-dupl:accept two Serve rejection cases share the setup scaffold but pin distinct classified codes; a table helper would hide the per-case contract
	pinPresetLegs(t)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	err := Serve(ctx, &Config{Addr: unbindableAddr, LogLevel: "not-a-level"})
	if err == nil {
		t.Fatal("Serve() error = nil, want the log.level_invalid rejection")
	}

	if !strings.Contains(err.Error(), "log.level_invalid") {
		t.Fatalf("Serve() error = %v, want the log.level_invalid rejection", err)
	}
}

// TestServe_ReturnsTheListenFailure proves Serve reaches Run and hands back
// the lifecycle error as-is, on an address that can never bind.
func TestServe_ReturnsTheListenFailure(t *testing.T) {
	//art-dupl:accept same rejection scaffold as the log-level case; the listen failure is its own lifecycle contract
	pinPresetLegs(t)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	err := Serve(ctx, &Config{Addr: unbindableAddr, LogLevel: "info"})
	if err == nil {
		t.Fatal("Serve() error = nil, want the classified listen failure")
	}

	if !strings.Contains(err.Error(), "server.listen_failed") {
		t.Fatalf("Serve() error = %v, want the server.listen_failed classification", err)
	}
}

// setStamps overrides both stamps BuildVersion reads for the duration of the
// test. A go test binary is never VCS-stamped, so without the override the
// toolchain fallback would be indistinguishable from the "dev" sentinel.
func setStamps(t *testing.T, stamped, toolchain string) {
	t.Helper()

	previousStamped, previousToolchain := Version, cgversion.Version

	t.Cleanup(func() { Version, cgversion.Version = previousStamped, previousToolchain })

	Version, cgversion.Version = stamped, toolchain
}

// pinPresetLegs forces the preset's env-switched legs onto their defaults,
// so an exported APPKIT_* variable cannot change what the composition root
// builds. One line per leg the preset reads from the environment: a leg
// added to the preset joins here (and cmd/app's copy) or an exported switch
// leaks into the tests.
func pinPresetLegs(t *testing.T) {
	//art-dupl:accept cmd/app's copy must stay leg-for-leg identical; the env list is the contract, not shared logic
	t.Helper()

	t.Setenv("APPKIT_OTEL", "off")
	t.Setenv("APPKIT_REALTIME", "off")
	t.Setenv("APPKIT_ERRORPAGES", "on")
	t.Setenv("APPKIT_SECURITY", "none")
	t.Setenv("APPKIT_UI", "off")
}

// get serves a GET request against mux and returns the 200 body.
func get(t *testing.T, mux *http.ServeMux, path string) string {
	t.Helper()

	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d; body: %s", path, rec.Code, http.StatusOK, rec.Body.String())
	}

	return rec.Body.String()
}

// statusOf is get without the 200 assertion: the status code of one GET.
func statusOf(t *testing.T, mux *http.ServeMux, path string) int {
	t.Helper()

	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

	return rec.Code
}
