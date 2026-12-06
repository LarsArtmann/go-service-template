> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## TL;DR

BuildFlow probes the installed golangci-lint with `version --format short` at two call sites, and every golangci-lint v2 release rejects that flag, so the `exhaustruct_v5` version floor always fails open at DEBUG while the step passes, and the telemetry payload loses the tool version. **Ask: the floor probe runs bare `version`, which v1 and v2 both accept; the telemetry probe runs `version --short`; a failed floor probe logs WARN; and a fixture fires the flags.**

## Problem

Verified at BuildFlow `a8bb5df61`; reproduced with the installed `buildflow 478945b` (the cited files are identical at both commits) on golangci-lint 2.15.0.

- `tools/providers/golangci_version_floor.go:24`: `const exhaustructV5MinGolangci = "2.14.0"`
- `telemetry/tool_version_prober.go:60`: `"golangci-lint": {"version", "--format", "short"},`

```go
// tools/providers/golangci_version_floor.go:104-112: the floor probe and its fail-open
versionOutput, probeErr := r.RunWithEnvInDir(
	ctx, dir, config.ToolGolangciLint, golangciEnvVarsForDir(dir), "version", "--format", "short",
)
if probeErr != nil {
	r.Log().Debugf(
		"golangci exhaustruct_v5 floor probe failed in %s (fail-open): %v", dir, probeErr)

	return nil
}
```

```go
// telemetry/tool_version_prober.go:146-149: the telemetry probe's fail-open
output, err := runner.CombinedOutputCmd(cmd)
if err != nil {
	return "", false
}
```

The flag, upstream:

- v1.64.8 (the last v1 release) has it: `pkg/commands/version.go:58` is `fs.StringVar(&c.opts.Format, "format", "", color.GreenString("The version's format can be: 'short', 'json'"))`.
- v2 does not: v2.15.0 `pkg/commands/version.go:54-56` defines `--debug`, `--json` and `--short`; the same three flags sit at all 40 release tags from v2.0.0 to v2.15.0 and on master. Removed in golangci-lint commit `fb7cc9995` (2025-03-11, "feat: use homogeneous JSON flags (#5522)"); v2.0.0 was published on 2025-03-24.
- Here: `golangci-lint version --format short` exits 3 with `Error: unknown flag: --format`; `golangci-lint version --short` prints `2.15.0` and exits 0.

Reproduction in LarsArtmann/go-service-template (`.golangci.yml:38` enables `exhaustruct_v5`): `BUILDFLOW_NO_RESULT_CACHE=1 buildflow -s golangci-lint -v` exits 0 with

```
15:17:04 DEBUG exec: (in /home/lars/projects/go-service-template) golangci-lint version --format short [GOFLAGS=-buildvcs=false GOLANGCI_LINT_CACHE=/mnt/buildcache/golangci-lint/bf-modules/home-lars-projects-go-service-template-2384479ae73f]
15:17:04 INFO  golangci-lint> Error: unknown flag: --format
15:17:04 DEBUG golangci exhaustruct_v5 floor probe failed in /home/lars/projects/go-service-template (fail-open): [transient:tool.execution_failed] tool golangci-lint failed during execution: [infrastructure:cmd.stream] wait for golangci-lint: exit status 3
15:17:05 INFO  golangci-lint> 0 issues.
```

Without `-v` the only trace is the tool's raw usage text echoed as `INFO golangci-lint>` lines; no line says the floor was skipped.

Consequences:

1. **The floor never enforces.** `golangciExhaustructVersionFloor` returns before the comparison at `golangci_version_floor.go:114-119` on every v2 binary, whatever its version, so a binary below 2.14.0 goes on to `golangci-lint run`: the mid-gate panic the floor's own comment (`:22-23`) says it prevents.
2. **Telemetry loses the version.** The same arguments fail the same way: a failed run is an error (`runner/command.go:95-98`), and `ToMap` emits `golangci_lint_version`, documented as "ONLY present when binary exists" (`telemetry/doc.go:36`), only for a non-empty value (`telemetry/valueobjects_telemetry.go:179-180`). The memo row is written only for a non-empty version (`tool_version_prober.go:159-163`), so the failing spawn repeats on every run. Read from source; no payload was captured.
3. **The tests cannot see it.** `golangci_version_floor_test.go:149-150` has the fake runner answer exactly `[]string{"version", "--format", "short"}` with a canned version, and `telemetry/prober_test.go:153-154` runs a `golangci-lint` script that echoes `1.2.3` whatever arguments it gets. `AGENTS.md:202`: "a tool flag is only PROVEN by a fixture that fires it, not by a gate that accepts it".

Records with the other diagnosis: `TODO_LIST.md:880` (IQ30) says "PATH carries golangci-lint 2.14.0 while BuildFlow recommends 2.15.0 and passes a flag 2.14 rejects (`unknown flag: --format`)". The flag is not a 2.14 matter; 2.15.0 rejects it identically. `CHANGELOG.md:233` documents the probe as `version --format short`. An archived session report replaced the flag in a shellHook for this reason on 2026-08-06 (`docs/status/archived/2026-08-06_21-52_devshell-dprint-formatter-fix.md:36`); the two Go call sites kept it.

## Why existing alternatives do not cover it

Fail-open is the right default and this filing does not ask to make a failed probe fatal: the comment at `golangci_version_floor.go:80-84` argues "a probe hiccup must not block lint", which is right for a transient failure and not for a flag every v2 release rejects. The `config verify` preflight that runs next validates the config, not the binary version (`golangci_config_verify_preflight.go:50-52`). Upgrading the host binary, the IQ30 reading, changes nothing. No setting overrides the probe arguments; they are literals at both call sites.

## Minimal change

```go
// tools/providers/golangci_version_floor.go
versionOutput, probeErr := r.RunWithEnvInDir(
	ctx, dir, config.ToolGolangciLint, golangciEnvVarsForDir(dir), "version",
)
if probeErr != nil {
	r.Log().Warnf(
		"golangci exhaustruct_v5 floor probe failed in %s (fail-open): %v", dir, probeErr)

	return nil
}
```

```go
// telemetry/tool_version_prober.go
probes := map[string][]string{
	"golangci-lint": {"version", "--short"},
	"oxlint":        {flagVersion},
}
```

- Floor: bare `version` is the one spelling both majors accept, and it prints the same banner on each (`golangci-lint has version 2.15.0 built with go1.27.4 from v2.15.0 on 1970-01-01T00:00:00Z`; `BuildInfo.String()` at `pkg/commands/version.go:22-25` in v1.64.8 and in v2.15.0). `parseGolangciSemver` takes the first `X.Y.Z` from it (`golangci_version_floor.go:36`; test row `embedded in banner`, `golangci_version_floor_test.go:28-33`), so no parser change, and a v1 binary answers the probe and lands below the floor.
- Telemetry: `--short` prints `2.15.0` and `cleanVersionLine` returns a bare version unchanged (`telemetry/types_test.go:244`). It is v2-only: v1.64.8 defines `--format` and `--debug` and nothing else, so a v1 binary would drop the key that today's `--format short` still reports there. Bare `version` would cover both majors here too, but `cleanVersionLine` (`telemetry/tool_version_prober.go:208-223`) strips only a `version:` prefix and a `(...)` suffix, so the whole banner would be stored as `golangci_lint_version` unless one banner-strip line is added; that choice stays open.
- Fixture: fakes that answer like the real binary (bare `version` prints the banner, `--short` prints the version, an unknown flag exits 3) in place of the argument-blind fakes, plus a test with the real binary on PATH that fails on the `floor probe failed` line.

## Source

Consumer-repo check of LarsArtmann/go-service-template on 2026-12-05 (golangci-lint 2.15.0), symptom cross-checked against BuildFlow `TODO_LIST.md` IQ30. Upstream facts come from the Go module cache and from `gh api` on the golangci-lint release tags and on commit fb7cc9995: https://github.com/golangci/golangci-lint/commit/fb7cc999584fda106bacb1e6b77cd3925ae6cfa2

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
