# Implementation Plan: Protect Demo Cleanup Ownership

**Branch**: `codex/issue-46-demo-close-ownership` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

## Summary

`demo.Service.Close` will validate persisted state against the selected primary or legacy session directory before any Hyprland action. It will pin the verified session directory with `os.Root`, compare the opened directory identity with the path identity, validate the fixed `demo-scene` child, and use only root-relative operations for state reads and cleanup. The persisted absolute `DemoDir` is a value to compare, never a deletion path. On any later identity change or cleanup failure, Close reports the completed stages and keeps the Demo record.

## Technical Context

**Language/Version**: Go 1.26.6 per `backend/go.mod`.  
**Dependencies**: Go standard library `os.Root`; no new module dependency.  
**Storage**: `demo-state.json` and `demo-scene` under the selected session directory, including legacy session locations.  
**Testing**: Focused Demo tests, all Go tests, race tests, vet, bundled backend provenance, and the repository gate.  
**Target Platform**: Linux/Omarchy.  
**Constraints**: Preserve the Demo CLI command, successful JSON response, stderr/exit behavior, no-state no-op, and close/workspace ordering. Do not alter issue #47 policy or unrelated cleanup.  
**Scope**: Persisted-state Demo Close, its tests, the lifecycle contract note, and the bundled backend artifact.

## Constitution Check

| Principle | Assessment |
| --- | --- |
| Issue-linked, specification-first delivery | Pass: issue #46, user clarification, plan, tasks, and analysis are recorded before implementation under delegated SDD authority. |
| Ownership and recovery | Pass: reject invalid state before desktop mutation, use a session-rooted handle and fixed child name, retain the record on failure. |
| Bounded architecture and compatibility | Pass: change stays in `demo.Service.Close`; no command, JSON, stdout/stderr, or exit-code schema changes. |
| Testable requirements and verification | Pass: sentinel, fake-desktop, valid, missing-directory, symlink, and partial-failure cases map to FR-001–FR-008. |
| Controlled release and human accountability | Pass: no remote change, commit, or promotion; user delegated SDD decisions and implementation. |
| Simplicity | Pass: use `os.Root` already in the pinned Go standard library; no Linux syscall walker or dependency is added. |

## Research and Design

See [research.md](research.md), [data-model.md](data-model.md), and [contracts/demo-close.md](contracts/demo-close.md).

The configured primary or legacy session-store parent is the trusted anchor. `os.Lstat(sessionDir)` rejects a symlink at the selected session directory; after `os.OpenRoot(sessionDir)`, `Root.Stat(".")` must identify the same directory. Read `demo-state.json` through the root, reject a symlink or non-regular file, and check the state session ID. Require the saved `DemoDir` string to equal the selected session directory joined with the fixed `demo-scene` name. The child may be absent or an actual directory, but not a symlink or another file type.

Perform all of those checks before querying or changing Demo windows/workspace. After window closure and workspace restoration, recheck the session path and compare the `demo-scene` entry with the identity captured before desktop actions. If it changed, stop, report the completed stages, and retain the record. Otherwise call `Root.RemoveAll("demo-scene")`, then recheck the state-file identity and remove the state through the same root. Never pass the persisted path to `RemoveAll` or `os.RemoveAll`.

**Threat boundary**: this change protects against corrupted or malformed persisted `DemoDir`, symlink redirection in the selected session and Demo entries, and path-entry changes visible at the validation checkpoints. The configured session-store parent is trusted. `os.Root` pins the opened session directory and confines relative paths, but it does not prevent mount traversal; privileged mount-namespace changes and hostile concurrent renames between the final identity check and the corresponding rooted operation are outside this issue's threat model. No claim is made that a portable path API can serialize arbitrary external namespace mutation.

### Operation sequence

1. Resolve the selected session directory through `SessionDir`, which preserves primary and legacy selection.
2. If no session directory or Demo record exists, keep the existing successful no-op. Otherwise reject an unsafe session directory and open a root whose identity matches the path entry.
3. Read and validate the Demo state through the root. Reject identity mismatch, malformed or different `DemoDir`, symlink, or non-directory `demo-scene` before desktop work. Accept an absent `demo-scene` only when the root and saved path are verified.
4. Close surviving owned windows, then restore the recorded workspace in the existing order. On a failed stage, stop and leave the Demo record in place.
5. Revalidate the session and Demo entries. If an entry changed, stop and report which desktop stages completed. Otherwise remove the fixed relative Demo child through the root.
6. Revalidate and remove `demo-state.json` through the root only after directory cleanup succeeds.

### Test design

| Requirement | Verification |
| --- | --- |
| FR-001, FR-002, FR-006 | Point persisted state at an external sentinel, a sibling, relative/malformed path, a symlink, and a mismatched session; assert failure before any fake Hyprland dispatch, sentinel unchanged, record retained. |
| FR-003 | Reject a symlinked session or Demo directory; verify the saved absolute path is never used for deletion. |
| FR-004, FR-005 | Close a valid Demo, close a valid Demo with an already-absent child, and close with no state; assert existing successful result and cleanup behavior. |
| FR-008 | Replace the expected Demo child with a symlink during a fake desktop dispatch; assert the external sentinel is untouched, completed desktop stages appear in the error, and state is retained. |
| FR-007 | Existing CLI and service tests verify unchanged command/response shape; errors continue through stderr and exit status 1. |
| SC-003 | Run focused tests, all Go tests, race tests, vet, backend provenance, repository gate, and record unavailable live Omarchy checks. |

## Project Structure

```text
backend/internal/demo/service.go       # Close validation, rooted read/removal, partial-stage errors
backend/internal/demo/service_test.go  # Invalid, valid, absent, symlink, and partial-failure behavior
docs/architecture/lifecycle.md         # Session-owned Demo close invariant
specs/046-demo-close-ownership/         # Clarification, plan, tasks, contract, and validation guide
bin/omagen                              # Finalized package binary after source is complete
```

## Post-design Constitution Check

Pass. The bounded implementation satisfies the issue's static corrupted-path acceptance and uses rooted operations for symlink/path containment. The stated threat boundary excludes privileged mount changes and hostile concurrent renames during the final operation window; tests cover the observable checkpoints without claiming stronger guarantees than the selected APIs provide.
