> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## TL;DR

When a stderr line follows vulnix's JSON array in the captured output (the runner appends stderr after stdout since `822bd5231`), `extractJSONArray` returns `""` and the `vulnix` step fails as a transient exit 2 instead of reporting the advisories the array holds. **Ask: decode the first array in the output and ignore what follows it, the way `lychee_json.go` does, plus a regression test with a nix stderr line after the array.**

## Problem

Verified at BuildFlow `a8bb5df61`; reproduced with the installed `buildflow 478945b` (the cited files are identical at both commits) on vulnix 1.12.5.

`buildflow -s vulnix -v` in LarsArtmann/go-service-template fails with `tool vulnix failed during execution: [infrastructure:cmd.stream] wait for vulnix: exit status 2`, reported as `[transient:tool.execution_failed]`, hint `buildflow -s vulnix --verbose`, no advisory named. vulnix did its job: exit 2 is its found-advisories code (`vulnix/output.py:155-156`) and the array went to stdout. The captured output ends with:

```
]
waiting for another Nix process to finish fetching input 'github:NixOS/nixpkgs/nixos-unstable'...
```

The dev-gate run of the same day failed the same way.

**Stderr lands after stdout.** `tools/providers/cmdrun_streaming.go:87-94` joins both scanners, runs `emitter.flushDeferred()`, then takes `output := combined.String()`. The comment at `:156-158` counts on it: "Every CLI finishes its stdout byte stream before writing stderr, so appending stderr after the stdout scanner joins restores the true write order for parsers." `nix run` writes that notice first: the live log shows it at 14:34:22, the array at 14:34:26.

**The extractor tolerates text only before the array.** `tools/providers/nix_vulnix_json.go:168` returns the trimmed output only when it both starts with `[` and ends with `]`; otherwise `:172-175`:

```go
start := strings.Index(output, "\n[")
if start < 0 {
	return ""
}
```

Array first, line after it: the output does not end with `]` and no line starts with `[`, so `extractJSONArray` returns `""`.

**The raw error wins.** `parseVulnixJSON` returns false on an empty payload (`nix_vulnix_json.go:67-70`), so `vulnix_tools.go:175-186` skips the findings branch and returns `err`, the Transient wrapper `runViaNix` built around the exit status (`cmdrun_nix.go:38-54`, `domain/config/errors.go:88-93`).

Consequences:

1. **The step fails as Transient**, the class whose retry the comments keep available (`vulnix_tools.go:138-140`), and names none of the 21 advisory groups in the payload.
2. **It shows up only under contention.** The trailing line is nix's notice that another nix process is fetching the same input; without it the same output parses.

Replay in a scratch Go program with `extractJSONArray`, `parseVulnixJSON`, `vulnixFinding` and `cvssSeverityLabel` copied verbatim: without the trailing line `extractJSONArray` returns the whole array (51968 bytes) and `parseVulnixJSON` returns 21 `SeverityWarning` findings; with the line it returns `""` and `parseVulnixJSON` returns false.

The merged-output tests pin the prefix order only: `nix_vulnix_test.go:133-135` and `nix_vulnix_1_test.go:124-135` (`payload after stderr noise`); none of the vulnix tests puts a line after the array.

## Why existing alternatives do not cover it

- **Retry.** It changes nothing unless the other nix process is gone by then.
- **Whitelist.** `vulnix-whitelist.toml` changes which advisories vulnix reports (`vulnix_tools.go:83-90`), not what nix prints.
- **`-C`.** `BUILDFLOW_VULNIX_RUNTIME_CLOSURE=1` narrows the scanned closure (`vulnix_tools.go:96-102`); the output shape stays.
- **vulnix in the devShell.** Read from source, not run: the PATH tier uses the same emitter (`cmdrun_exec.go:63-88`), so a stderr line still lands after the array.

## Minimal change

The object-emitting tools already decode one value and stop (`lychee_json.go:84-85`; fixture `structured_json_body_test.go:30`).

```go
// tools/providers/nix_vulnix_json.go: replaces extractJSONArray (166-185)
// decodeVulnixArray decodes the first JSON array that opens a line of the
// combined output; UnmarshalDecode reads one value and stops.
func decodeVulnixArray(output string, drvs *[]vulnixDerivation) bool {
	trimmed := strings.TrimSpace(output)

	for start := 0; ; {
		if err := json.UnmarshalDecode(jsontext.NewDecoder(strings.NewReader(trimmed[start:])), drvs); err == nil {
			return true
		}

		next := strings.Index(trimmed[start:], "\n[")
		if next < 0 {
			return false
		}

		start += next + 1
	}
}

// parseVulnixJSON, lines 67-75 become:
	var drvs []vulnixDerivation
	if !decodeVulnixArray(output, &drvs) {
		return nil, false
	}
```

Replayed the same way: 21 findings with and without the trailing line, and the seven `TestParseVulnixJSON` rows keep their verdicts. Regression test, next to `nix_vulnix_1_test.go:124-135`:

```go
	t.Run("array followed by a nix stderr line", func(t *testing.T) {
		t.Parallel()

		findings, ok := parseVulnixJSON(config.ToolVulnix, vulnixJSONFixture+
			"\nwaiting for another Nix process to finish fetching input 'github:NixOS/nixpkgs/nixos-unstable'...\n")
		g.Expect(ok).To(gomega.BeTrue())
		g.Expect(findings).To(gomega.HaveLen(2))
	})
```

Keeping stderr out of the combined string is the larger change: the detector reads its usage and crash markers from it (`vulnix_tools.go:117-159`).

## Source

Consumer-repo run of LarsArtmann/go-service-template on 2026-12-05 (`buildflow -s vulnix -v`, dev gate; verbose, ANSI stripped); vulnix 1.12.5 source from the nix store; BuildFlow source and history at `a8bb5df61`; parse replay in a scratch Go program outside both repos.

💘 Generated with Crush

Assisted-by: Crush:glm-5.4
