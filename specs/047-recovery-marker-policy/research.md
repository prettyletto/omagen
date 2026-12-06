# Research: Recovery Marker Policy

## Current Behavior

- `session.Store.LoadActive` returns `(empty, false, nil)` when
  `active-session.json` is absent. Malformed JSON and invalid marker records
  return `ErrActiveSessionCorrupt`.
- `cleanup.Service.Run` loads the active marker before cleanup. A corrupt
  marker aborts the run before cleanup begins. A missing marker is treated as
  no active session; preview alias cleanup, Apply temp cleanup, and
  `cleanupSessions` then process valid session-backed resources as inactive.
- `cleanupSessions` removes a valid non-active session directory, including
  `demo-state.json`, `demo-scene`, and session-scoped protocol history.
- `session.Record` stores the original theme/background and Apply transaction
  phase and metadata. The same record can be needed for rollback even when no
  generation is active.
- `demo.Service` persists exact Demo workspace/window ownership separately in
  `demo-state.json`; `apply.Service` owns pending transaction recovery.
- Existing lifecycle guidance requires failed recovery to retain durable
  state and cleanup to remove only provably Omagen-owned resources.

## Decision

Treat missing marker plus valid session records as unresolved orphan state.
Preserve all associated session-scoped recovery data, do not choose a record by
timestamp or directory order, do not start another session, and require an
explicit session ID for recovery. A corrupt marker remains a hard integrity
error that blocks cleanup and lifecycle mutation without trying candidate
records.

## Rationale

The marker provides active identity, but its absence does not prove that a
persisted baseline or transaction is complete. A record may contain a prepared
Apply, generation/preview state, or a baseline needed to restore the desktop.
The durable Demo file may also name external windows and workspaces that must
be closed through the Demo owner. Background cleanup is not sufficient evidence
that these obligations are complete.

## Alternatives Considered

1. **Treat missing as empty state and clean every valid record**: rejected.
   This matches current cleanup behavior but can erase a prepared Apply, Demo
   ownership, and the only restoration baseline without proof of completion.
2. **Select the newest valid record and restore it automatically**: rejected.
   Creation time does not prove active identity, and automatic recovery mutates
   the user's desktop.
3. **Delete only records without prepared Apply or Demo state**: rejected.
   The record has no terminal/inactive status. A session in generation or live
   preview may still need its baseline, so these fields cannot prove
   disposability.
4. **Preserve orphan data and require explicit recovery**: selected. It keeps
   the current owner service boundaries and avoids destructive inference.

## Test Evidence Boundary

This policy issue adds a passing session-store test for the existing distinction
between an absent marker and a corrupt marker. Cleanup preservation, orphan
discovery, blocked session start, explicit recovery, prepared Apply, and Demo
cleanup tests are requirements for the separate linked implementation issue;
they are not claimed as implemented by this policy package.
