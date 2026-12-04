# Implementation Plan: Orphan Session Recovery

**Branch**: `codex/issue-59-orphan-session-recovery` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/059-orphan-session-recovery/spec.md`

## Summary

Expose valid session records as read-only candidates when the active marker is
missing; stop cleanup and new-session creation while any candidate remains;
and add explicit recovery by session ID. The recovery command will hold the
shared session mutation lock while it closes the selected Demo state, resolves
the selected Apply transaction through the Apply owner, restores and verifies
the baseline, cleans selected previews, then clears the selected session.
Failure at any stage leaves the session record available for retry. The
uninstaller will fail closed when markerless session data remains in either
session root or when cleanup reports an active/orphan session, before it
removes plugin or state paths. Corrupt markers continue to fail before
lifecycle mutation.

## Technical Context

**Language/Version**: Go 1.26.6

**Primary Dependencies**: Existing standard library and project-owned session,
Demo, Apply, preview, cleanup, filesystem, and Omarchy packages; no new
dependencies

**Storage**: Existing XDG state session records, active marker, protocol
journals, Apply staging/backup files, Demo state, and preview aliases

**Testing**: `go test`, `go test -race`, and `go vet` from `backend/`; focused
session, cleanup, Apply, Demo, preview, and CLI behavioral tests

**Target Platform**: Linux desktop with Omarchy/Hyprland; automated tests use
temporary XDG roots and faked desktop adapters

**Project Type**: Go CLI and backend service packages, with additive JSON
status output

**Performance Goals**: Candidate discovery must finish with one bounded scan
of the primary and legacy session directories; no startup-time desktop
operations are added

**Constraints**: Candidate listing is read-only; missing and corrupt markers
remain distinct; recovery needs an explicit ID; no inferred or background
recovery; every mutation stays with its existing owner; all recovery stages
share the existing session mutation lock; uninstall preserves session roots
when the marker is absent and stops on active/orphan cleanup results

**Scale/Scope**: Recovery operates on one explicitly selected valid session
record per command. Other candidates remain untouched until separately
selected.

## Constitution Check

- **Issue-linked, specification-first delivery**: Pass. Issue #59 and its
  policy dependency #47 are linked; this package contains testable scope,
  clarification outcome, design, tests, and user-delegated approval.
- **Ownership-aware safety and recovery**: Pass. Demo, Apply, session,
  preview, and cleanup owners retain authority over their respective state.
- **Bounded architecture and compatibility**: Pass. Work stays in the
  existing Go lifecycle packages and CLI adapter. Existing active-session
  behavior and JSON fields remain unchanged; orphan status is additive.
- **Testable requirements and verification**: Pass. Every acceptance
  criterion maps to behavioral tests and repository Go gates below.
- **Controlled release and human accountability**: Pass. Branch is based on
  `origin/dev`; changes will be reported without commit or push for parent
  review.
- **Simplicity and justified complexity**: Pass. No new dependency, package,
  persistence format, or frontend is required. A single CLI coordinator holds
  the existing mutation lock across the recovery sequence.

## Phase 0: Research

See [research.md](research.md) for source-backed findings and selected
decisions. The key constraint is that the current Apply recovery method
requires a valid active marker and finalizes/deletes the session record. The
orphan path therefore needs an Apply-owner method that accepts an explicit,
validated candidate under the already-held mutation lock and resolves Apply
without deleting the session before baseline and preview recovery finish.

## Phase 1: Design

See [data-model.md](data-model.md), [contracts/session-recovery.md](contracts/session-recovery.md),
and [quickstart.md](quickstart.md). The public addition is limited to
read-only candidate fields in status/cleanup results and `session recover
<session_id>`. No persisted schema change is planned.

## Project Structure

### Documentation (this feature)

```text
specs/059-orphan-session-recovery/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── session-recovery.md
├── checklists/
│   └── requirements.md
└── tasks.md
```

### Source Code (repository root)

```text
.gitignore
backend/internal/session/
├── active_store.go
├── store.go
├── service.go
└── recovery_test.go

backend/internal/cleanup/
├── service.go
└── service_test.go

backend/internal/apply/
├── service.go
└── recovery_test.go

backend/internal/cli/
├── session_cmd.go
└── session_cmd_test.go

uninstall.sh
scripts/test-uninstall.sh

backend/internal/demo/
├── service.go
└── service_test.go

backend/internal/preview/
└── service_test.go

docs/architecture/contracts/engine.md
```

**Structure Decision**: Modify the existing Go service owners and session CLI
adapter only. Keep candidate enumeration in `session.Store`, cleanup
short-circuiting in `cleanup.Service`, and cross-owner order in the CLI
recovery coordinator. Update the engine contract to document explicit orphan
recovery and its serialization contract. Add only the missing Go build output
patterns to the existing root `.gitignore` as required by the implementation
workflow.

## Test Design Mapped to Acceptance Criteria

| Acceptance criteria | Behavioral evidence |
| --- | --- |
| Missing-marker status, one/multiple candidates, invalid directories | `session` service/store tests assert candidate contents, read-only behavior, and invalid-directory preservation. |
| Cleanup preserves session-owned files and resources | `cleanup` tests snapshot candidate records, aliases, Apply artifacts, Demo files, protocol journals, and sentinel resources before and after `Run`. |
| Begin blocks while orphans remain | `session` tests assert both a single and multiple candidate set rejects `Begin` without an active marker or new session directory. |
| Explicit ID only, no inference | CLI/coordinator tests reject omitted, invalid, and unlisted IDs before Demo or Apply calls; multi-candidate test proves only the selected candidate changes. |
| Prepared Apply retained until verified | `apply` tests cover commit and rollback outcomes, ownership-marker mismatch, missing backup, and injected restore/verification failures; each failure retains the session and remaining transaction data. |
| Demo owner runs first and retains failed state | `demo` and coordinator tests verify owned resources are closed before Apply and failure preserves the persisted Demo record and workspace data. |
| Baseline, preview, finalization order | `session` and coordinator tests inject failures at baseline restore, verification, preview cleanup, and final session deletion; the record remains until all prior stages succeed. |
| Bar snapshot and legacy identity survive record-deletion failure | `session/recovery_test.go` injects failure removing a legacy-root candidate, proving exactly one record is restored to that root with its separately stored full bar snapshot and a subsequent retry succeeds. |
| Cancel cannot bypass orphan recovery | `session` service and CLI tests assert orphan Cancel is rejected before Demo close or file mutation while valid active Cancel remains unchanged. |
| Corrupt marker fails before mutation | `session`, `cleanup`, and CLI tests compare marker bytes and all fixture paths/content before and after the error. |
| Uninstall preserves markerless session state | `scripts/test-uninstall.sh` seeds entries in primary and legacy session roots, symlinked roots into unrelated user data, and cleanup results with active/orphan state; it also creates session state during cleanup and checks that the final recheck is locked through plugin removal. |
| Existing active behavior preserved | Existing active-session, Apply recovery, Cancel, and CLI JSON tests remain passing; add assertions for unchanged legacy fields. |

## Quality Gates

From `backend/`:

```sh
GOCACHE=/tmp/omagen-gocache go test ./...
GOCACHE=/tmp/omagen-gocache go test -race ./...
GOCACHE=/tmp/omagen-gocache go vet ./...
```

Also run `GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh` because the
packaged backend binary provenance check is required when backend sources
change. Record that live Omarchy/Hyprland recovery and desktop ownership
checks were unavailable in the automated environment.

## Complexity Tracking

No constitution violations or new architectural layers are proposed.

## Concurrency Boundary

The uninstaller acquires the shared mutation lock and holds it through
session-state deletion. This catches operations that completed after the
cleanup command but before the locked recheck, and prevents lock users from
mutating session state while plugin/cache/state removal is in progress. A
stale process that opens a new lock file only after the state root has been
removed could create new state after uninstall; no destructive operation
follows final state-root deletion, so this path does not delete that new data.
