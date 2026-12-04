# Research: Demo Close Ownership

## Current behavior

`demo.Service.Close` reads `demo-state.json`, validates its session ID, closes surviving windows, restores the workspace, and calls `os.RemoveAll(state.DemoDir)`. Demo creation derives that directory from the selected primary or legacy `SessionDir(id)/demo-scene`. The persisted absolute path is mutable state and cannot be trusted as deletion authority.

## Decision: use a verified session root and a fixed relative child

Use the Go 1.26.6 standard library `os.Root`. Before desktop actions, inspect the selected session directory with `os.Lstat`, reject a symlink or non-directory, open it with `os.OpenRoot`, and compare `Root.Stat(".")` to the inspected identity. Read state with root-relative operations, reject symlink/non-regular state files, validate `session_id`, and require `demo_dir` to equal the exact expected `sessionDir/demo-scene` string.

Validate `demo-scene` with `Root.Lstat`; only a real directory or a safely verified missing directory is accepted. After the existing window-close and workspace-restore stages, check the session and Demo entries again. Remove only the fixed relative name with `Root.RemoveAll("demo-scene")`. Remove the state record through the same root only after directory cleanup succeeds.

**Rationale**: the chosen API keeps deletion anchored to the selected session directory and avoids passing any persisted absolute path to a recursive remover. `os.Root` is included in the project's pinned Go release and avoids a dependency or a bespoke Linux directory-walking layer. Its documentation states that rooted paths cannot escape the open root; Linux roots refer to the opened directory if it is renamed. `os.OpenRoot` follows symlinks at its argument, so the plan pairs it with `Lstat` and an identity comparison.

## Alternatives considered

- `os.RemoveAll(state.DemoDir)`: rejected because corrupted JSON controls a recursive deletion path.
- String cleaning, prefix comparison, or `EvalSymlinks` followed by path deletion: rejected because they do not bind the operation to the checked directory and leave a check/use race.
- A Linux-only recursive `openat2`/`unlinkat` walker: rejected as disproportionate to issue #46. It would add kernel-version handling and substantial error-path code; the issue's accepted threat boundary is covered by session-rooted standard-library operations and deterministic identity checks.

## Threat boundary

The configured session-store parent is trusted. The implementation rejects persisted path mismatch, symlinked selected session or Demo entries, and identity changes observed at pre-action and pre-removal checkpoints. The standard library root protects relative operations from path escape, while `RemoveAll` removes symlink entries rather than following them as directory targets. `os.Root` does not prevent mount traversal. Privileged mount-namespace changes and deliberately hostile concurrent renames in the small interval between the final check and the rooted operation are explicitly outside this issue's scope; no test or documentation should claim protection from them.

## Partial completion and compatibility

The CLI's `demo close` path maps service errors to stderr and exit status 1; successful outcomes retain the existing JSON result. Keep that wire shape. On a failure after desktop actions, the error text identifies whether Demo windows were closed, whether the prior workspace was restored, whether filesystem cleanup started, and that the state record was retained. Do not add a JSON field or change callers.

## Missing directory and legacy sessions

`SessionDir` continues selecting a primary session directory first and a legacy directory when the primary is absent. A missing Demo record remains a successful no-op. A valid record with the exact expected path and an absent `demo-scene` still closes windows, restores the workspace, and removes the record. A Demo child that disappears or changes identity after the initial validation is treated as a failure so recovery state remains available.
