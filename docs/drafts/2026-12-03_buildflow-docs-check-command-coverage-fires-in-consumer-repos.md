**TL;DR**: `buildflow docs --check` runs the `command-coverage` rule with BuildFlow's own command list in every repo it is executed in, so a consumer README is asked to document `skip-audit`, `baseline`, `telemetry` and 14 other BuildFlow subcommands it has no reason to mention. In a Go service repo this is 17 of the 19 warnings. The ask: run the rule only in a repo whose root CLI is BuildFlow (or pass the repo's own command tree), and skip it elsewhere.

## Symptom

`buildflow docs --check` in LarsArtmann/go-service-template at c77027e (a Go service archetype; its binary has three verbs, `serve`, `version`, `doctor`):

```
✗ 0 fail · ⚠ 19 warn
```

17 of the 19:

```
WARN README.md command "baseline" is registered but never mentioned in README.md
WARN README.md command "cache" ...
WARN README.md command "compliance" ...
...  diff, digest, explain, format, history, language, precommit, setup,
...  skip-audit, telemetry, timings, trace, upgrade, verify-config
```

The consumer cannot act on them without documenting another project's CLI. Same family as #125 (doctor ran every ecosystem's tool checks in every repo).

## Root cause (source)

`internal/cli/docs_check_3.go` (6f8356a65):

```go
// checkCommandCoverage warns when a registered CLI command is never
// mentioned in README.md (SUPERB T24). The motivating miss: `skip-audit`
// shipped undocumented ...
func checkCommandCoverage(commandNames []string, rootDir string) []DocIssue {
	readme := readDocLines(rootDir, "README.md")
```

`commandNames` is BuildFlow's cobra tree, `rootDir` is the consumer repo; nothing checks that the two belong together. The rule was written for the BuildFlow repo's own README and leaks into every consumer.

## Fix

- [ ] Run `command-coverage` only when `rootDir` is the BuildFlow repo, or make the command list configurable (`.buildflow.yml`: `docs_check.commands`) and skip when unset.
- [ ] Consumer run of the same repo: 2 warnings, both about its own docs.

## To verify

- [ ] `buildflow docs --check` in a non-BuildFlow repo reports zero `command-coverage` issues.
- [ ] The BuildFlow repo still flags an undocumented new subcommand.

💘 Generated with Crush
