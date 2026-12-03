> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**: `lockFilesForHashAttr` pairs every hash attribute whose name contains `go` with `go.sum`/`go.mod`, so `goTarballHash` (the go.dev toolchain tarball, unrelated to the module lock files) is reported stale after every dependency change; `nix-hash-fix` then force-rebuilds that FOD, gets the hash the file already has, and still reports four `could not apply any fixes` warnings. The ask: stop pairing toolchain-tarball hashes with the module lock files, and report `verified fresh` when a forced recompute returns the committed hash.

## Symptom

LarsArtmann/go-service-template keeps `goTarballHash` in `goTarballHash.nix` and `vendorHash` in `vendorHash.nix`. After a `go.mod`/`go.sum` change with the toolchain pin untouched, every pipeline run prints:

```
WARN  preflight warn [vendor/fod-hash-freshness] 2 stale FOD hash attribute(s): goTarballHash in goTarballHash.nix may be stale, go.mod was modified after the hash was last set, ...
```

and `buildflow -s nix-hash-fix --fix` on a green build does this:

```
nix-hash-fix:detect: build green but 1 lock-drift warning(s) found, surfacing the contradiction
nix-hash-fix:repair: green build with 1 lock-drift finding(s), forcing FOD recompute
nix-hash-fix:forceFODRebuild: goTarballHash.nix:4 goTarballHash=sha256-c8+4VxrsDAEXd
nix> error: hash mismatch in fixed-output derivation '/nix/store/2r22blw3sxbivm69drzvba14pza7cvrx-go1.27.4.src.tar.gz.drv':
nix>          specified: sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=
nix>             got:    sha256-c8+4VxrsDAEXdofbhxY9Rqog6XeWcncokaoXZU2aYJk=
WARN  ✗ nix-hash-fix:fix-stale-hash-drift: nix-hash-fix: hash mismatch detected but fixer could not apply any fixes ; the stale hash was not found verbatim in any .nix file
```

The `got:` value is byte for byte the hash already in `goTarballHash.nix:4`. The same forced rebuild runs four times in one `--fix` run (`fix-vendor-inconsistency`, `fix-stale-hash-drift`, `fix-hash-mismatch`, `fix-stale-module`), each time with the same four warnings. Reproduced on 2026-11-26 in five consecutive runs, buildflow `ff4aaa4`, Go 1.27.4.

## Root cause (source)

`modules/nix-checker/stale_hash_check.go:60` (7aff44cc3, identical at ff4aaa4):

```go
case strings.Contains(lower, "vendor"), strings.Contains(lower, "gomodules"), strings.Contains(lower, "go"):
	return []string{"go.sum", "go.mod"}
```

`goTarballHash` lowercases to `gotarballhash`, which contains `go`, so the hash of the `go1.27.4.src.tar.gz` fetch inherits the module lock files as its drift reference. No `go.mod` edit can change that tarball.

`tools/providers/nix_hash_fix_repair.go:39-43` then treats any drift finding on a green build as the trigger for a forced FOD rebuild, and `tools/providers/nix_hash_fix_repair_evidence.go:88-92` turns "the recomputed hash equals the committed one" into `fixerDeclinedError`: the lookup key is the placeholder `sha256-AAAA...=` that the forced rebuild substituted, which never appears verbatim in a `.nix` file.

## Fix

- [ ] `lockFilesForHashAttr`: pair `go.sum`/`go.mod` with module-graph hash attributes only (`vendorHash`, `gomodulesHash` and that family); a name carrying `tarball`, `src` or `toolchain` has no lock-file reference and should stay silent, or use the flake input pin time like the auxiliary-package branch above it.
- [ ] `rebuildAndApplyHashFix`: when the forced rebuild's `got:` equals the hash read from the file, report the attribute as verified fresh (info) instead of `could not apply any fixes` (warn).
- [ ] One forced rebuild per attribute per pipeline, not one per switch case.

## To verify

- In a repo with `goTarballHash` and `vendorHash` in separate files: change `go.sum`, run `buildflow -s nix-hash-fix --fix`. Expected: no finding about `goTarballHash`, and a rebuild of `vendorHash` only when that hash really moved.
- A genuinely stale `goTarballHash` (bump the toolchain version without the hash) still fails with the real `got:` value, as today.

💘 Generated with Crush
