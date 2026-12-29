// Package app wires the service: config via the config module, the HTTP
// service via the preset spine, routes via internal/api. This is the whole
// composition root — keep it this small.
package app

import (
	"context"
	"fmt"
	"time"

	"github.com/LarsArtmann/stargazer-log/internal/api"
	"github.com/LarsArtmann/stargazer-log/internal/stars"
	"github.com/LarsArtmann/stargazer-log/views"
	cgversion "github.com/larsartmann/cmdguard/v5/pkg/version"
	appkit "github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/config"
	appkitpreset "github.com/larsartmann/go-appkit/preset"
	errorfamily "github.com/larsartmann/go-error-family"
)

// Name is the service identity — rename it (and the module path) when
// scaffolding a real service from this template.
const (
	Name  = "stargazer-log"
	Short = "the stargazer-log service (scaffolded from go-service-template)"
)

// The Config defaults, kept beside the struct tags they mirror: a Config
// built by hand (as the tests do) carries empty strings, and newStars
// falls back to these.
const (
	defaultGitHubOwner = "LarsArtmann"
	defaultStarsTTL    = "10m"
)

// unstamped is what Version holds when a build carried no -X stamp. The
// flake's ldflags fall back to the same value, so it doubles as the
// "nothing was stamped" signal for BuildVersion.
const unstamped = "dev"

// Version is the build stamp: -ldflags "-X .../internal/app.Version=v1.2.3"
// (the flake stamps the git rev). It must keep a constant string initializer:
// that is the only shape -X can rewrite. User-facing surfaces report
// BuildVersion, which adds the toolchain stamp for unstamped builds.
//
//nolint:gochecknoglobals // ldflags-stamped build version
var Version = unstamped

// Config is the service's own settings (NOT the framework's — the preset
// legs are env-switched, see the preset README grammar table).
type Config struct {
	Addr     string `default:":8080" env:"APP_ADDR"`
	LogLevel string `default:"info"  env:"APP_LOG_LEVEL"`

	// LogFormat reaches the logs: text, json, or auto (json unless stderr is
	// a terminal).
	LogFormat string `default:"auto" env:"APP_LOG_FORMAT"`

	// MetricsUser and MetricsPass mount /metrics together; Basic Auth is
	// mandatory, so both empty leaves the surface unmounted.
	MetricsUser string `env:"APP_METRICS_USER"`
	MetricsPass string `env:"APP_METRICS_PASS"`

	// GitHubOwner is the account whose public repositories the dashboard
	// sweeps.
	GitHubOwner string `default:"LarsArtmann" env:"APP_GITHUB_OWNER"`

	// StarsTTL is how long a served sweep stays fresh before the next page
	// render sweeps GitHub again. A Go duration such as "10m" or "1h".
	StarsTTL string `default:"10m" env:"APP_STARS_TTL"`
}

// BuildVersion is the one version string /version, /api/status, the index
// page and `app version` report: the ldflags stamp when the build set one,
// otherwise the stamp the Go toolchain embeds in a plain go build (short
// git rev, "-dirty" when the tree had uncommitted changes; cmdguard's
// pkg/version reads it from debug.BuildInfo), otherwise "dev" (go run,
// go test, and builds without VCS metadata such as Nix).
func BuildVersion() string {
	if Version != "" && Version != unstamped {
		return Version
	}

	return cgversion.Version
}

// Load resolves the config through the config module (precedence
// flag > env > file > default). Every field is a plain string, so nothing
// can be rejected here: an invalid APP_LOG_LEVEL or APP_LOG_FORMAT loads
// verbatim and fails later, in Serve, before any listener binds, and a lone
// APP_METRICS_* key fails there too (see metricsConfig). No layer is wired
// beyond env and defaults: add config.WithFile("app.yaml") for a file layer,
// and give Load a ...config.Option parameter once a cmdguard flag should
// override env (config.WithValues).
func Load() (*Config, error) {
	return config.Load[Config]()
}

// Serve builds the service (newService) and blocks on Run. Signal handling
// belongs to the core Run: SIGINT/SIGTERM trigger the full graceful drain
// (ready-flip → DrainHooks → drain wait → listener close → ShutdownHooks).
// Behind -tags events, wireEvents adds the event service's lifecycle seams
// to the same root.
func Serve(ctx context.Context, cfg *Config) error {
	configure, release, err := wireEvents(ctx)
	if err != nil {
		return err
	}

	svc, err := newService(cfg, configure)
	if err != nil {
		_ = release(context.WithoutCancel(ctx))

		return err
	}

	defer func() {
		_ = svc.Close()
		_ = release(context.WithoutCancel(ctx))
	}()

	return svc.Run(ctx) //nolint:wrapcheck // top-level composition root returns the lifecycle error as-is
}

// serviceOption adjusts what newService assembles: the preset legs through
// the preset config, and the sweep provider through the overrides. Serve
// passes the events wiring; tests pin a leg, a timeout or a hook, or hand
// a fixture census, through the same root an adopter runs. A nil option is
// skipped.
type serviceOption func(*appkitpreset.Config, *serviceOverrides)

// serviceOverrides is the option target beyond the preset config: the sweep
// provider a test can replace. nil means "build the real one from cfg".
type serviceOverrides struct {
	census stars.Provider
}

// withCensus hands newService a sweep provider, so tests drive the whole
// composition root without touching GitHub.
func withCensus(census stars.Provider) serviceOption {
	return func(_ *appkitpreset.Config, overrides *serviceOverrides) {
		overrides.census = census
	}
}

// metricsConfig maps the credentials pair onto the preset's metrics
// passthrough. Both keys empty keeps /metrics unmounted. Exactly one set is
// a Rejection before anything is built: core's own guard only refuses a
// fully unauthenticated surface, so a lone APP_METRICS_USER would otherwise
// mount Basic Auth with an empty password.
func metricsConfig(cfg *Config) (*appkit.MetricsConfig, error) {
	if cfg.MetricsUser == "" && cfg.MetricsPass == "" {
		return nil, nil //nolint:nilnil // a nil config IS the metrics-off signal
	}

	if cfg.MetricsUser == "" || cfg.MetricsPass == "" {
		return nil, errorfamily.NewRejection(
			"app.metrics_credentials_incomplete",
			"APP_METRICS_USER and APP_METRICS_PASS mount /metrics together: set both or neither",
		)
	}

	return &appkit.MetricsConfig{ //nolint:exhaustruct_v5 // the path and the auth-off switch keep their defaults
		BasicAuthUser: cfg.MetricsUser,
		BasicAuthPass: cfg.MetricsPass,
	}, nil
}

// newService assembles the service without starting it: the preset spine,
// the JSON routes, and the browser UI, all carrying the same BuildVersion.
// Nothing binds a port until Run, so tests can drive svc.Mux directly.
func newService(cfg *Config, opts ...serviceOption) (*appkit.Service, error) {
	version := BuildVersion()

	metrics, err := metricsConfig(cfg)
	if err != nil {
		return nil, err
	}

	presetCfg := appkitpreset.Config{ //nolint:exhaustruct_v5 // legs stay env-driven
		Addr:      cfg.Addr,
		LogLevel:  appkit.LogLevel(cfg.LogLevel),
		LogFormat: appkit.LogFormat(cfg.LogFormat),
		Version:   version,
		Metrics:   metrics,
	}

	overrides := serviceOverrides{}
	for _, opt := range opts {
		if opt != nil {
			opt(&presetCfg, &overrides)
		}
	}

	svc, err := appkitpreset.New(presetCfg)
	if err != nil {
		return nil, fmt.Errorf("build service: %w", err)
	}

	census := overrides.census
	if census == nil {
		sweeps, buildErr := newStars(cfg)
		if buildErr != nil {
			_ = svc.Close()

			return nil, buildErr
		}

		census = sweeps
	}

	if err := api.Register(svc, api.Deps{Version: version, Stars: census}); err != nil {
		_ = svc.Close()

		return nil, fmt.Errorf("register routes: %w", err)
	}

	views.Mount(svc, Name, version, census)

	return svc, nil
}

// newStars builds the sweep service: the owner's public repositories behind
// the configured TTL. The zero-value fields fall back to the tag defaults,
// so a hand-built Config behaves like one Load resolved; an explicitly
// invalid TTL is a Rejection, the same classified failure shape a bad
// APP_LOG_LEVEL gets before the listener binds.
func newStars(cfg *Config) (*stars.Service, error) {
	raw := cfg.StarsTTL
	if raw == "" {
		raw = defaultStarsTTL
	}

	ttl, err := time.ParseDuration(raw)
	if err != nil {
		return nil, errorfamily.NewRejection(
			"stars.ttl_invalid",
			fmt.Sprintf("APP_STARS_TTL must be a Go duration such as 10m or 1h; got %q", cfg.StarsTTL),
		)
	}

	if ttl <= 0 {
		return nil, errorfamily.NewRejection(
			"stars.ttl_nonpositive",
			"APP_STARS_TTL must be positive: it is how long a sweep stays fresh",
		)
	}

	owner := cfg.GitHubOwner
	if owner == "" {
		owner = defaultGitHubOwner
	}

	fetcher, err := stars.NewFetcher(owner)
	if err != nil {
		return nil, fmt.Errorf("build github fetcher: %w", err)
	}

	return stars.NewService(fetcher, ttl), nil
}
