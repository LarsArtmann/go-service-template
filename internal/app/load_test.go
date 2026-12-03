package app_test

import (
	"os"
	"slices"
	"testing"

	"github.com/example/go-service-template/internal/app"
	"github.com/larsartmann/go-appkit/config"
)

func TestLoad_DefaultsWithoutEnv(t *testing.T) {
	unsetEnv(t, "APP_ADDR", "APP_LOG_LEVEL")

	cfg, err := app.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := app.Config{Addr: ":8080", LogLevel: "info"}
	if *cfg != want {
		t.Fatalf("Load() = %+v, want the tag defaults %+v", *cfg, want)
	}
}

func TestLoad_EnvOverridesDefault(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
		want  app.Config
	}{
		{
			name:  "APP_ADDR",
			key:   "APP_ADDR",
			value: "127.0.0.1:19090",
			want:  app.Config{Addr: "127.0.0.1:19090", LogLevel: "info"},
		},
		{
			name:  "APP_LOG_LEVEL",
			key:   "APP_LOG_LEVEL",
			value: "debug",
			want:  app.Config{Addr: ":8080", LogLevel: "debug"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unsetEnv(t, "APP_ADDR", "APP_LOG_LEVEL")
			t.Setenv(tt.key, tt.value)

			cfg, err := app.Load()
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}

			if *cfg != tt.want {
				t.Fatalf("Load() = %+v, want %+v", *cfg, tt.want)
			}
		})
	}
}

func TestLoad_EmptyEnvValueCountsAsUnset(t *testing.T) {
	unsetEnv(t, "APP_LOG_LEVEL")
	t.Setenv("APP_LOG_LEVEL", "")

	cfg, err := app.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.LogLevel != "info" {
		t.Fatalf("LogLevel = %q, want the default (the config module treats an empty value as unset)", cfg.LogLevel)
	}
}

// TestLoad_PlainStringFieldsLoadVerbatim pins what the config module
// guarantees for this Config: both fields are plain strings without a
// `required` tag, so no env value can be rejected at Load time. The
// log-level rejection lives in Serve (see TestServe_RejectsInvalidLogLevel).
func TestLoad_PlainStringFieldsLoadVerbatim(t *testing.T) {
	unsetEnv(t, "APP_ADDR", "APP_LOG_LEVEL")

	t.Setenv("APP_ADDR", "not an address")
	t.Setenv("APP_LOG_LEVEL", "not-a-level")

	cfg, err := app.Load()
	if err != nil {
		t.Fatalf("Load() error = %v, want none: plain string fields cannot be rejected", err)
	}

	want := app.Config{Addr: "not an address", LogLevel: "not-a-level"}
	if *cfg != want {
		t.Fatalf("Load() = %+v, want the values verbatim %+v", *cfg, want)
	}
}

func TestLoad_DeclaresExactlyTheseEnvKeys(t *testing.T) {
	keys, err := config.Keys[app.Config]()
	if err != nil {
		t.Fatalf("config.Keys() error = %v", err)
	}

	if want := []string{"APP_ADDR", "APP_LOG_LEVEL"}; !slices.Equal(keys, want) {
		t.Fatalf("config.Keys[app.Config]() = %v, want %v", keys, want)
	}
}

// unsetEnv removes each key for the duration of the test and restores it
// afterwards. t.Setenv cannot express "absent", only "empty".
func unsetEnv(t *testing.T, keys ...string) {
	t.Helper()

	for _, key := range keys {
		value, wasSet := os.LookupEnv(key)

		t.Cleanup(func() {
			if !wasSet {
				return
			}

			// os.Setenv, not t.Setenv: t.Setenv registers its own restore
			// cleanup, which would run after this one and undo the restore.
			if err := os.Setenv(key, value); err != nil { //nolint:usetesting // would double-restore
				t.Errorf("restore %s: %v", key, err)
			}
		})

		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
	}
}
