package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/example/go-service-template/internal/app"
	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
	cgversion "github.com/larsartmann/cmdguard/v5/pkg/version"
)

const (
	// serveShort is the only command description this file owns; `version`
	// and `doctor` are the free batteries, `completion` comes with cobra.
	serveShort = "start the HTTP service (blocks until SIGINT/SIGTERM)"

	// visibleVerbs is the complete non-hidden command set of the binary.
	visibleVerbs = "completion doctor serve version"

	// unbindableAddr fails in the listener's port parsing, so no test can
	// ever bind a real port even if the failure under test disappears.
	unbindableAddr = ":99999"
)

// cliOutput is what one run(ctx, args) invocation wrote and returned.
type cliOutput struct {
	Stdout string
	Stderr string
	Err    error
}

func TestRun_DescribeListsTheVerbs(t *testing.T) {
	out := runCaptured(t, t.Context(), "describe")
	if out.Err != nil {
		t.Fatalf("run(describe) error = %v; stderr:\n%s", out.Err, out.Stderr)
	}

	var got struct {
		Name     string `json:"name"`
		Short    string `json:"short"`
		Version  string `json:"version"`
		Commands []struct {
			Name   string `json:"name"`
			Short  string `json:"short"`
			Hidden bool   `json:"hidden"`
		} `json:"commands"`
	}

	if err := json.Unmarshal([]byte(out.Stdout), &got); err != nil {
		t.Fatalf("decode describe output: %v; stdout:\n%s", err, out.Stdout)
	}

	if got.Name != app.Name || got.Short != app.Short {
		t.Errorf("describe name/short = %q / %q, want %q / %q", got.Name, got.Short, app.Name, app.Short)
	}

	if got.Version != app.BuildVersion() {
		t.Errorf("describe version = %q, want BuildVersion() %q", got.Version, app.BuildVersion())
	}

	// The shorts as declared: help output re-styles them, describe does not.
	wantShorts := map[string]string{
		"serve":   serveShort,
		"version": "Print version information",
		"doctor":  "Check system health",
	}

	visible := make([]string, 0, len(got.Commands))

	for _, command := range got.Commands {
		if command.Hidden {
			continue
		}

		visible = append(visible, command.Name)

		if want, owned := wantShorts[command.Name]; owned && command.Short != want {
			t.Errorf("describe short for %q = %q, want %q", command.Name, command.Short, want)
		}
	}

	slices.Sort(visible)

	if want := strings.Fields(visibleVerbs); !slices.Equal(visible, want) {
		t.Errorf("visible verbs = %v, want exactly %v", visible, want)
	}
}

func TestRun_HelpListsTheVerbs(t *testing.T) {
	out := runCaptured(t, t.Context(), "--help")
	if out.Err != nil {
		t.Fatalf("run(--help) error = %v; stderr:\n%s", out.Err, out.Stderr)
	}

	if !strings.Contains(out.Stdout, app.Short) {
		t.Errorf("--help does not carry the CLI short description %q; stdout:\n%s", app.Short, out.Stdout)
	}

	for verb := range strings.FieldsSeq("serve doctor version") {
		if !regexp.MustCompile(`(?im)^\s*` + verb + `\s+\S`).MatchString(out.Stdout) {
			t.Errorf("--help does not list the verb %q; stdout:\n%s", verb, out.Stdout)
		}
	}

	// Help upper-cases the first letter of a description.
	serveLine := regexp.MustCompile(`(?im)^\s*serve\s+` + regexp.QuoteMeta(serveShort) + `\s*$`)
	if !serveLine.MatchString(out.Stdout) {
		t.Errorf("--help does not show the serve description %q; stdout:\n%s", serveShort, out.Stdout)
	}
}

func TestRun_VersionPrintsTheLdflagsStamp(t *testing.T) {
	stampVersion(t, "v9.9.9-stamp")

	want := app.Name + " v9.9.9-stamp\n"
	if out := runCaptured(t, t.Context(), "version"); out.Err != nil || out.Stdout != want {
		t.Errorf("run(version) = %q, %v; want %q", out.Stdout, out.Err, want)
	}

	out := runCaptured(t, t.Context(), "--version")

	if out.Err != nil || !strings.Contains(out.Stdout, "v9.9.9-stamp") {
		t.Errorf("run(--version) = %q, %v; want it to contain the stamp", out.Stdout, out.Err)
	}
}

// TestRun_PlainBuildPrintsTheToolchainStamp is the unstamped half of the
// version contract: a plain go build carries no -X stamp, so `app version`
// must answer with the rev the toolchain embedded, not with "dev".
func TestRun_PlainBuildPrintsTheToolchainStamp(t *testing.T) {
	const toolchainStamp = "abc1234-dirty"

	stampVersion(t, "dev")
	stampToolchain(t, toolchainStamp)

	want := app.Name + " " + toolchainStamp + "\n"
	if out := runCaptured(t, t.Context(), "version"); out.Err != nil || out.Stdout != want {
		t.Errorf("run(version) = %q, %v; want %q", out.Stdout, out.Err, want)
	}

	out := runCaptured(t, t.Context(), "describe")
	if out.Err != nil || !strings.Contains(out.Stdout, `"version": "`+toolchainStamp+`"`) {
		t.Errorf("run(describe) = %q, %v; want version %q", out.Stdout, out.Err, toolchainStamp)
	}
}

func TestRun_DoctorPasses(t *testing.T) {
	out := runCaptured(t, t.Context(), "doctor")
	if out.Err != nil {
		t.Fatalf("run(doctor) error = %v; stderr:\n%s", out.Err, out.Stderr)
	}

	if !strings.Contains(out.Stdout, "2 passed, 0 failed") {
		t.Errorf("run(doctor) output does not report 2 passed, 0 failed; stdout:\n%s", out.Stdout)
	}
}

func TestRun_UnknownVerbExitsOne(t *testing.T) {
	out := runCaptured(t, t.Context(), "frobnicate")

	assertExitOne(t, out)

	want := fmt.Sprintf("unknown command %q for %q", "frobnicate", app.Name)
	if !strings.Contains(out.Err.Error(), want) {
		t.Errorf("error = %q, want it to name the unknown verb (%q)", out.Err, want)
	}

	assertPrintedOnStderr(t, out, want)
}

func TestRun_ServeRefusesExtraArgs(t *testing.T) {
	out := runCaptured(t, t.Context(), "serve", "extra-arg")

	assertExitOne(t, out)

	want := fmt.Sprintf("unknown command %q for %q", "extra-arg", app.Name+" serve")
	if !strings.Contains(out.Err.Error(), want) {
		t.Errorf("error = %q, want it to name the stray argument (%q)", out.Err, want)
	}

	assertPrintedOnStderr(t, out, want)
}

// TestRun_ServeReportsTheServiceRejection drives the whole serve wiring:
// the verb loads the env config, hands it to Serve, and maps the failure to
// exit code 1, printed once. The address can never bind.
func TestRun_ServeReportsTheServiceRejection(t *testing.T) {
	const rejectionCode = "log.level_invalid"

	pinPresetLegs(t)
	t.Setenv("APP_LOG_LEVEL", "not-a-level")
	t.Setenv("APP_ADDR", unbindableAddr)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	out := runCaptured(t, ctx, "serve")

	assertExitOne(t, out)

	if count := strings.Count(out.Stderr, rejectionCode); count != 1 {
		t.Errorf("stderr mentions %s %d times, want exactly 1; stderr:\n%s", rejectionCode, count, out.Stderr)
	}
}

// assertExitOne fails unless out carries an error that ExitCode maps to 1.
func assertExitOne(t *testing.T, out cliOutput) {
	t.Helper()

	if out.Err == nil {
		t.Fatalf("run() error = nil, want a failure; stdout:\n%s", out.Stdout)
	}

	if code := v5.ExitCode(out.Err); code != 1 {
		t.Fatalf("ExitCode(run() error) = %d, want 1; stderr:\n%s", code, out.Stderr)
	}
}

// assertPrintedOnStderr fails unless stderr carries text. The styled view
// upper-cases the first letter of a message, so the check ignores case.
func assertPrintedOnStderr(t *testing.T, out cliOutput, text string) {
	t.Helper()

	if !strings.Contains(strings.ToLower(out.Stderr), strings.ToLower(text)) {
		t.Errorf("stderr does not carry %q; stderr:\n%s", text, out.Stderr)
	}
}

// stampVersion overrides the ldflags stamp for the duration of the test.
func stampVersion(t *testing.T, stamped string) {
	t.Helper()

	previous := app.Version

	t.Cleanup(func() { app.Version = previous })

	app.Version = stamped
}

// stampToolchain makes BuildVersion see the stamp a plain go build embeds: a
// go test binary is never VCS-stamped, so the fallback has to be simulated.
func stampToolchain(t *testing.T, stamp string) {
	t.Helper()

	previous := cgversion.Version

	t.Cleanup(func() { cgversion.Version = previous })

	cgversion.Version = stamp
}

// pinPresetLegs forces the preset's env-switched legs onto their defaults,
// so an exported APPKIT_* variable cannot change what serve builds. It is
// internal/app's copy, leg for leg (APPKIT_UI included since preset v0.2.0).
func pinPresetLegs(t *testing.T) {
	//art-dupl:accept internal/app's copy must stay leg-for-leg identical; the env list is the contract, not shared logic
	t.Helper()

	t.Setenv("APPKIT_OTEL", "off")
	t.Setenv("APPKIT_REALTIME", "off")
	t.Setenv("APPKIT_ERRORPAGES", "on")
	t.Setenv("APPKIT_SECURITY", "none")
	t.Setenv("APPKIT_UI", "off")
}

// runCaptured calls run with os.Stdout and os.Stderr swapped for pipes, so
// the test sees exactly what the binary would print. The swap is
// process-wide: callers must not run in parallel.
func runCaptured(t *testing.T, ctx context.Context, args ...string) cliOutput {
	t.Helper()

	// Piped output is not a terminal; pin the colour overrides too, so an
	// exported CLICOLOR_FORCE or TTY_FORCE cannot lace the text with ANSI.
	t.Setenv("NO_COLOR", "1")
	t.Setenv("CLICOLOR_FORCE", "0")
	t.Setenv("TTY_FORCE", "0")

	stdoutReader, stdoutWriter := newPipe(t)
	stderrReader, stderrWriter := newPipe(t)

	originalStdout, originalStderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdoutWriter, stderrWriter

	var (
		copied   sync.WaitGroup
		stdout   bytes.Buffer
		stderr   bytes.Buffer
		runError error
	)

	// The readers drain concurrently: a full pipe would block the writer.
	copied.Add(2)

	go func() {
		defer copied.Done()

		_, _ = io.Copy(&stdout, stdoutReader)
	}()

	go func() {
		defer copied.Done()

		_, _ = io.Copy(&stderr, stderrReader)
	}()

	runError = run(ctx, args)

	os.Stdout, os.Stderr = originalStdout, originalStderr
	_ = stdoutWriter.Close()
	_ = stderrWriter.Close()

	copied.Wait()

	_ = stdoutReader.Close()
	_ = stderrReader.Close()

	return cliOutput{Stdout: stdout.String(), Stderr: stderr.String(), Err: runError}
}

// newPipe returns both ends of an in-memory pipe.
func newPipe(t *testing.T) (*os.File, *os.File) {
	t.Helper()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("create pipe: %v", err)
	}

	return reader, writer
}
