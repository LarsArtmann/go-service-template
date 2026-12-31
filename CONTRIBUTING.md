# Contributing to go-service-template

This is the fleet's service archetype — PROPRIETARY (see
[LICENSE](LICENSE)). It has no external contributor flow: changes come from
the owner's sessions and from appkit train adopters reporting friction.

## The workflow

1. Read [AGENTS.md](AGENTS.md) first — the version stamp, the refresh
   ritual, and the gotchas are the contract every change must respect.
2. Make the change.
3. Run the gate:

   ```bash
   buildflow --build-mode dev
   ```

   It runs BuildFlow's pipeline dry by default — repair steps report
   without writing; the generator is the exception: `templ-generate`
   rewrites the committed `views/*_templ.go` in place even here (TODO row
   58) — and wraps the workspace build, race and coverage tests, docs gates,
   formatters, the Nix build and flake checks (including the OCI image), and
   golangci-lint. A green dev run is NOT lint proof: golangci-lint findings
   are warning-severity and the default findings gate fails only on error
   findings. The gating lint run and two other legs are CI-only (ci.yml):
   the `lint` job's `golangci-lint run ./...`, the `-tags events` build,
   vet and test in `build-vet-test`, and the templ regen drift check (the
   pinned `go tool templ generate` + `go tool goimports -w views/*_templ.go`,
   then `git diff --exit-code views/` and `gofmt -l views/`). Green in CI is
   the merge bar.

   Read verdicts from this full run, never from a single step. On a clean
   tree `buildflow -s <step>` scans nothing and reports no findings, and its
   `--fix` can come back from the result cache without writing: force a fix
   with `--no-result-cache-for <step>` (observed 2026-12-24 with
   `ruff-format`, which left `scripts/logo.py` unformatted until forced).
   ruff, mypy, bandit and govulncheck run in the dev pipeline as well.

## Dependabot pull requests

Dependabot opens weekly PRs for direct Go dependencies and GitHub Actions
(`.github/dependabot.yml`). templ, the go-appkit modules and the otel modules
they carry are on its ignore list: they move only through the stamp ritual,
and a lone bump of one of them moves the preset tuple piecemeal. Every other
`go.mod` change needs a new `vendorHash.nix`, which Dependabot cannot compute,
so its Go PRs stay red on the nix jobs until the hash is on the PR branch:

```bash
gh pr checkout <number>
buildflow -s nix-hash-fix --fix --no-result-cache-for nix-hash-fix
git add vendorHash.nix && git commit -m "chore(deps): recompute vendorHash" && git push
```

## Template changes

A change that touches the scaffold (preset pins, CLI wiring, flake posture)
must re-run the dogfood probe: fresh clone of the commit, full rename flow
per the README, build, boot, `/healthz` + `/api/status` + `/version` probe,
SIGTERM graceful drain. The stamp block in AGENTS.md records the last
verified posture — preset/core-touching trains bump it.

The probe is a script now; run it instead of hand-walking the matrix:

```bash
go build -o app ./cmd/app
scripts/probe.sh ./app                    # endpoint matrix + drain + edge cases
PROBE_EXPECT_VERSION="{\"version\":\"$(git rev-parse HEAD)\"}" \
  nix build . && scripts/probe.sh result/bin/app   # flake binary: exact stamp
scripts/probe.sh --edge result/bin/app    # just bind-failure + drain-under-load
```

A `/version` stamp mismatch fails the probe - that is the point: a binary
whose stamp does not name the commit under test is not evidence.

The rename flow is a script too. `scripts/adopter-smoke.sh` clones the
commit with `--origin archetype` into a throwaway directory, walks README
"Start" steps 0-9 (own repository as `origin`, module path, names,
repository identity, package name, command name, brand, tidy, format,
build, `--uninstall`, the proofs), runs both test suites and
`nix flake check`, then boots the flake-built binary for `scripts/probe.sh`
and reads the brand from the wire. `--keep-command` plays the adopter who
renames the package but keeps the generic `app` binary; `--image` adds
`scripts/image-smoke.sh` on the clone's OCI layout (podman or docker on
PATH). It takes about three minutes on an idle host — half an hour under a
load of 150 — and leaves the clone in its work directory after a failure.

## The three smoke rituals

The dogfood probe is one of three repeatable proofs; each owns one deploy
path. Run the one your change touches, all three after a preset train.

```bash
scripts/image-smoke.sh                       # OCI image: build, boot under podman/docker, endpoint matrix, SIGTERM drain
nix build .#checks.$(nix eval --raw --impure --expr 'builtins.currentSystem').image-smoke-archive
bash scripts/image-smoke.sh result/layout    # daemonless form: boot the OCI layout
scripts/systemd-smoke.sh                    # systemd: transient unit, READY, watchdog, STOPPING, drain (uses systemd-run)
bash scripts/docs-command-smoke.sh          # every command the living docs name is classified or runs clean
bash scripts/docs-command-smoke.sh --self-test
python3 scripts/audit-series.py                 # the 21 library audit reports: count, headers, scores, dashboard, verify lint
python3 scripts/ci-nix-out-links.py --self-test   # CI out-link guard: the 2026-12-04 regression fails, the real workflows pass
```

The docs-command smoke is also a flake check, so a command added to a living
doc without an inventory row turns the gate red. Its upkeep rule: a new
command lands in exactly one class in `scripts/docs-command-smoke.sh`.

The out-link guard has the same shape: a workflow step that reads a
`nix build` link (`result` or an `--out-link` name) which two earlier
builds in the same job produced fails CI, so build an artifact that a later
step reads with its own `--out-link`. The regression that motivated it
(run 47264562905, `archive not found: result/layout`) is its first
self-test case.

## Pre-commit hook (optional)

`buildflow precommit install` gives a clone a pre-commit lane: go build/vet
of the touched modules, the docs check and BuildFlow's `pre-commit` mode with
auto-fix, 12-16 s per commit. The merge bar stays CI plus
`buildflow --build-mode dev`. Do not install it in the main checkout: with
the auto-commit daemon active the tree is rarely clean. Use it in a clean
clone or a per-task worktree.

Mapped 2026-12-03:

- The lane has no gofmt step: badly formatted Go is accepted; Go that does
  not compile is refused with the tree intact.
- When an auto-fixed staged file coexists with an unstaged tracked edit or
  an untracked file, the hook stashes those, fixes, and the stash restore
  conflicts (`CONFLICT (add/add)` or `(content)`). The commit fails with
  `error: Error building trees`, the unrelated change ends up staged and the
  stash is kept ([BuildFlow #133](https://github.com/LarsArtmann/BuildFlow/issues/133)).
- Recovery: `git restore --ours --worktree -- <file>`, `git add <file>`,
  `git restore --staged <unrelated-file>`. `git stash pop` is not the remedy.

## Worktree workflow

The auto-commit daemon commits the main checkout every few minutes. Work in
a worktree so your commits carry real messages — and commit each verified
unit at once anyway: the daemon also scans worktree directories under
`~/projects` and will make per-file heuristic commits of anything left
dirty (observed 2026-12-15).

```bash
git worktree add ../go-service-template-<task> -b wt/<task> master
# ... edit, buildflow --build-mode dev, docs-gates run ., git commit ...
git rebase master                            # inside the worktree
git merge --ff-only wt/<task>                # in the main checkout
```

## Publishing the image

Publishing is explicit: push a `v*` tag, or run
`gh workflow run image-push.yml`. The workflow pushes to
`ghcr.io/larsartmann/app` under the content-hash tag and the 12-character
commit sha, using the built-in `GITHUB_TOKEN`. To verify a publish, pull the
sha tag back and boot it:

```bash
skopeo copy docker://ghcr.io/larsartmann/app:<12-char-sha> oci:/tmp/pulled-layout
bash scripts/image-smoke.sh /tmp/pulled/layout <full-sha>
```
