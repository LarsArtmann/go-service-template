**TL;DR**: When the pre-commit lane auto-fixes a staged file and an unstaged edit or untracked file is present, the EXIT-trap `git stash pop` conflicts, `git add` then stages the conflict markers plus the unrelated change, and the commit dies with `error: Error building trees`. The work is in the stash, but the printed remedy (`git stash pop`) is the one thing that does not help. The ask: do not let a re-staged auto-fix collide with the stash (pop before re-staging and resolve, or refuse to auto-fix when `STASHED=1`), and print a recovery that works.

## Symptom

Reproduced 3/3 on buildflow `67b7f5d` (2026-12-03, throwaway clone of LarsArtmann/go-service-template, hook from `buildflow precommit install`):

1. Stage a new file (add/add variant) or a modified file (content variant) with a dprint-fixable formatting slip.
2. Leave an unstaged edit in a tracked file (the staged file itself in the content variant, an unrelated file in the add/add variant).
3. `git commit`.

Observed:

```
CONFLICT (add/add): Merge conflict in README.md       # or CONFLICT (content) for a modified file
The stash entry is kept in case you need it again.
error: Error building trees
```

`git status` afterwards: the fixed file holds conflict markers, the unrelated change is staged, `stash@{0}: On <branch>: buildflow-pre-commit` remains. `git stash pop` again answers that local changes would be overwritten. What recovered the tree: `git restore --ours --worktree -- <file>`, `git add <file>`, `git restore --staged <unrelated>`.

Control cases from the same matrix (8 runs): a dprint-fixable staged file with a clean tree, or with untracked files only, is fixed and accepted without a stash. Go that does not compile is refused with the tree intact.

## Root cause (source)

`internal/cli/precommit_types.go` (6f8356a65), hook template:

```bash
if ! git diff --quiet; then
    git stash push --keep-index --include-untracked -m "buildflow-pre-commit" || true
    STASHED=1
fi
buildflow --build-mode pre-commit --staged-only
STAGED_FILES=$(git diff --cached --name-only --diff-filter=ACMR)
[ -n "$STAGED_FILES" ] && echo "$STAGED_FILES" | xargs -r git add
trap restore_stash EXIT   # -> git stash pop
```

`git stash push --keep-index` records the worktree state of the dirty file; its unstaged part stays in the stash. The lane then rewrites the same file (the fix), and the unconditional `git add` re-stages it. The EXIT trap pops a stash whose base is the pre-fix blob onto a file that no longer has that content: a content conflict by construction, on every such commit. The trap's belt message is correct about where the work is, but its "Recover with: git stash pop" repeats the step that just failed, and nothing undoes the `git add` that staged the conflict.

## Fix

- [ ] Pop before re-staging, and re-stage only when the pop was clean; on a conflicted pop do not `git add`.
- [ ] Or skip auto-fix in the hook when `STASHED=1` (check-only lane, refuse with the findings), since a fix and a dirty overlap can never both be applied automatically.
- [ ] Belt message: name the real recovery for the conflicted case (resolve the marked file, `git add <file>`, `git restore --staged <unrelated>`, `git stash drop`), not `git stash pop`.

## To verify

- [ ] Staged fixable file + unstaged tracked edit: commit succeeds with only the intended file in it, stash list empty.
- [ ] Same with an untracked file instead.
- [ ] Unrelated change is never staged by the hook.

💘 Generated with Crush
