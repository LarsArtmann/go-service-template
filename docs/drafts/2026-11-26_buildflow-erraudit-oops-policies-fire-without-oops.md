**TL;DR**: the embedded erraudit lane enables every `--enforce-*` policy for every Go repo, so `stdlib_constructor` reports `fmt.Errorf used — project enforces samber/oops` in repos that never adopted oops; here that is two of the three warnings every gate run prints. The ask: enable the constructor policies only when `go.mod` requires `github.com/samber/oops`, or make them opt-in through `tool_options`.

## Symptom

LarsArtmann/go-service-template at 10e5447: `github.com/samber/oops` appears nowhere in `go.mod` (the two call sites wrap errors returned by the framework with `%w`), yet every pipeline run reports:

```
internal/app/service.go:54: fmt.Errorf used — project enforces samber/oops (warning)
internal/app/service.go:61: fmt.Errorf used — project enforces samber/oops (warning)
```

buildflow `ff4aaa4` with erraudit v0.8.0 embedded, 2026-11-26. There is no repair short of adding a dependency the project does not want.

## Root cause (source)

`tools/providers/erraudit_sdk.go:65` (7aff44cc3): the detector runs `ealint.RunForDirWithOptions` with `ealint.MaxOptions`, described in the same comment as "every --enforce-* policy plus type-aware mode", for any Go module. `tools/providers/erraudit_sdk.go:157` then only lowers the severity of two of them:

```go
// tools/providers/erraudit_sdk.go:157
func downgradeDetectOnlyPolicySeverity(findings []gofinding.Finding) []gofinding.Finding {
	for i := range findings {
		switch findings[i].Rule {
		case "stdlib_constructor", "uncoded_constructor":
			findings[i].Severity = gofinding.SeverityWarning
		}
	}

	return findings
}
```

The "project enforces samber/oops" premise comes from the policy being enabled, not from the project.

Separately: the CLI wording "Total Errors Found: 17 ... Total Violations: 0" that the consumer repo recorded on 2026-11-23 no longer appears with the embedded lane at `ff4aaa4`; findings are reported per file now.

## Fix

- [ ] Enable the constructor policies only when the module graph contains `github.com/samber/oops`, or expose them as an opt-in `tool_options.erraudit` key.
- [ ] Until then, the message should say which fact triggered the policy.

## To verify

- A Go repo without `samber/oops` in `go.mod` gets zero `stdlib_constructor` findings; a repo that requires oops keeps them.

💘 Generated with Crush
