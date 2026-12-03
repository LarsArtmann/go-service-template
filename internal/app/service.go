// Package app wires the service: config via the config module, the HTTP
// service via the preset spine, routes via internal/api. This is the whole
// composition root — keep it this small.
package app

import (
	"context"
	"fmt"

	"github.com/example/go-service-template/internal/api"
	"github.com/example/go-service-template/views"
	cgversion "github.com/larsartmann/cmdguard/v5/pkg/version"
	appkit "github.com/larsartmann/go-appkit"
	"github.com/larsartmann/go-appkit/config"
	appkitpreset "github.com/larsartmann/go-appkit/preset"
)

// Name is the service identity — rename it (and the module path) when
// scaffolding a real service from this template.
const (
	Name  = "app"
	Short = "the <name> service (scaffolded from go-service-template)"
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
// flag > env > file > default). Both fields are plain strings, so nothing
// can be rejected here: an invalid APP_LOG_LEVEL loads verbatim and fails
// later, in Serve, before any listener binds. No layer is wired beyond env
// and defaults: add config.WithFile("app.yaml") for a file layer, and give
// Load a ...config.Option parameter once a cmdguard flag should override
// env (config.WithValues).
func Load() (*Config, error) {
	return config.Load[Config]()
}

// Serve builds the service (newService) and blocks on Run. Signal handling
// belongs to the core Run: SIGINT/SIGTERM trigger the full graceful drain
// (ready-flip → DrainHooks → drain wait → listener close → ShutdownHooks).
func Serve(ctx context.Context, cfg *Config) error {
	svc, err := newService(cfg)
	if err != nil {
		return err
	}
	defer func() { _ = svc.Close() }()

	return svc.Run(ctx) //nolint:wrapcheck // top-level composition root returns the lifecycle error as-is
}

// newService assembles the service without starting it: the preset spine,
// the JSON routes, and the views page, all carrying the same BuildVersion.
// Nothing binds a port until Run, so tests can drive svc.Mux directly.
func newService(cfg *Config) (*appkit.Service, error) {
	version := BuildVersion()

	svc, err := appkitpreset.New(appkitpreset.Config{ //nolint:exhaustruct_v5 // legs stay env-driven
		Addr:     cfg.Addr,
		LogLevel: appkit.LogLevel(cfg.LogLevel),
		Version:  version,
	})
	if err != nil {
		return nil, fmt.Errorf("build service: %w", err)
	}

	api.Register(svc.Mux, api.Deps{Version: version})

	if err := views.Mount(svc.Mux, version); err != nil {
		_ = svc.Close()

		return nil, fmt.Errorf("mount views: %w", err)
	}

	return svc, nil
}
