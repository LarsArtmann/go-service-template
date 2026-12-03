**TL;DR**: the `cross-ref` rule of `buildflow docs --check` treats a backticked `path/file.md:88` citation as a file path, keeps the `:88`, and warns that the file does not exist. The ask: strip a trailing `:<digits>` before the existence check.

## Symptom

`buildflow docs --check` in LarsArtmann/go-service-template at c77027e:

```
WARN TODO_LIST.md:40 [cross-ref] referenced path does not exist: docs/review/libs/go-appkit.md:88
```

`docs/review/libs/go-appkit.md` is tracked; only the line suffix is not a path.

## Root cause (source)

`internal/cli/docs_check_1.go` (6f8356a65): `extractDocPathRefs` hands the backtick match to `isCheckableDocPath` and then to `os.Stat(filepath.Join(rootDir, ref))` unchanged. The sibling rule `gotcha-anchors` (`docs_check.go` item 5) already parses `path/file.go:LINE` as path plus line; `cross-ref` does not.

## Fix

- [ ] In `extractDocPathRefs`, cut a trailing `:\d+` (optionally `-\d+`) from a backtick ref before the stat, and keep the line for an in-bounds check if wanted.

## To verify

- [ ] A backticked `docs/x.md:12` with an existing `docs/x.md` and no backticked `docs/x.md:12` as a literal path yields no warning.
- [ ] A genuinely missing file still warns.

💘 Generated with Crush
