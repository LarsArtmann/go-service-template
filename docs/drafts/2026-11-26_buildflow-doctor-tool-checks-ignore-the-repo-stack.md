**TL;DR**: `buildflow doctor` runs the tool-availability check of every ecosystem it knows in every repo, so a Go-only repo reports 28 failed checks, 23 of them for stacks the repo does not contain (Python, Rust, JS/TS, Dockerfiles, protobuf). The failures drown the six warnings that matter. The ask: scope tool checks to the repo's detected languages, or report the rest as `skipped (not applicable)`.

## Symptom

`buildflow doctor` in LarsArtmann/go-service-template at 10e5447 (Go only: one module, a Nix flake, markdown docs, no Dockerfile by policy):

```
Summary
  Passed: 72
  Warnings: 6
  Failed: 28
```

The 28, by stack:

| Stack      | Failed checks                                                                        |
| ---------- | ------------------------------------------------------------------------------------ |
| Python     | bandit, interrogate, mypy, pip-audit, pytest, pyupgrade, vulture                     |
| Rust       | cargo-audit, cargo-deny, cargo-machete                                               |
| JS/TS      | c8, eslint, jest, knip, madge, prettier, publint, svelte-check, tsc, vitest, vue-tsc |
| Dockerfile | hadolint                                                                             |
| Protobuf   | protolint                                                                            |
| Relevant   | codespell, lychee, markdownlint, treefmt, vulnix                                     |

Only the last row can ever turn green here. buildflow `ff4aaa4`, 2026-11-26. #65 fixed this for the pipeline's own health phase (`RunHealthChecks` now skips tools whose trigger does not match, `execution/pipeline_builder_3.go:260`); `buildflow doctor` is the surface that remains.

## Root cause (source)

`discovery/doctor/doctor.go:94` (7aff44cc3): `Doctor.Run` copies every registered check, drops the ones named in the skip list, and runs the rest. Nothing consults the languages the pipeline detected for the same repo:

```go
// discovery/doctor/doctor.go:103
for i, c := range cks {
	if skipSet[c.Name()] {
		continue
	}
```

The pipeline side has that scoping (in the same repo `buildflow --dry-run --verbose` prints `sqlc-check: no files matching` and `pnpm-update: no files matching`); the doctor has no equivalent for its tool checks. I did not pin the site that registers them (they are not in `defaultChecks()` at `doctor.go:209`); the fix belongs wherever they are added.

## Fix

- [ ] Run a tool-availability check only when the tool's provider matched the repo (the trigger logic the pipeline already uses), or report the others as `skipped (not applicable: no <stack> files)` instead of `failed`.
- [ ] `HasFailures` (`doctor.go:196`) then ignores not-applicable results, so the exit status reflects the repo's own stack.

## To verify

- The same repo reports 0 failed checks, and the five tools in the last row keep their current status.
- A Python repo still fails its Python tool checks.

💘 Generated with Crush
