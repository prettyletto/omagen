# ADR-0007: Missing active-session marker policy

- Status: Accepted
- Date: 2026-12-04
- Related issue: [#47](https://github.com/prettyletto/omagen/issues/47)
- Implementation issue: [#59](https://github.com/prettyletto/omagen/issues/59)

## Context

`session.Store.LoadActive` treats a missing `active-session.json` as no active
identity and a malformed or invalid marker as corruption. Cleanup currently
uses the missing result to consider every valid session directory inactive.
That can remove the only persisted baseline, a prepared Apply transaction,
Demo state, preview aliases, and protocol history. A valid session record does
not carry a terminal/inactive status that proves these resources are
disposable. Selecting a remaining record by modification time or directory
order would be a guess and could restore the wrong desktop baseline.

## Decision

When the active marker is missing and one or more valid session records remain,
Omagen treats them as unresolved orphan recovery candidates. It preserves all
session records and session-scoped resources, blocks a new session, and
requires an explicit session ID for recovery. It does not automatically
reconstruct the marker, restore the desktop, choose a candidate by timestamp,
or discard records during background cleanup.

A corrupt marker remains distinct from a missing marker. Corruption is an
integrity error: cleanup and lifecycle mutation fail closed, preserve the
marker bytes and all potentially session-owned resources, and do not infer an
active session from other records. The marker must be repaired or an explicit
recovery path must safely establish the intended identity before mutation.

Marker absence or corruption alone authorizes no cleanup. After successful
explicit recovery, only exact resources proven to belong to the selected
session may be removed through their owner services. If there is no valid
candidate, existing cleanup may act only on resources whose ownership and lack
of session linkage are independently proven; unknown and user-created
resources remain untouched.

For explicit recovery of a selected orphan, the existing backend owners remain
authoritative: close recorded Demo resources through `demo.Service`, resolve
prepared Apply through `apply.Service`, restore and verify the baseline, remove
preview resources, and clear the session only after all required steps
succeed. A failure or uncertain Apply outcome leaves the record and remaining
owned recovery data available for another attempt.

## Rationale

The active marker identifies an active session; its absence is not proof of
successful completion. Session records carry rollback state, prepared Apply
records carry transaction state, and persisted Demo state names resources that
must be closed only through their owning service. Preserving candidates is the
only policy supported by the current data model without adding an explicit
terminal status or transaction-completion record.

## Consequences

- `Store.LoadActive` continues to distinguish absence from corruption.
- Cleanup must later skip all session-scoped mutation when valid records exist
  without a marker and report recovery required.
- Session start must later reject unresolved orphans so a new marker cannot
  hide them.
- A future recovery path must enumerate candidates read-only and require an
  explicit session ID; multiple candidates are never resolved by timestamp.
- Prepared Apply and persisted Demo ownership must be retained until their
  respective services complete recovery.
- These behavior changes and cleanup/recovery regression tests belong to
  linked issue #59 and its own approved specification. This ADR does not
  authorize source behavior changes under issue #47.

## Alternatives Rejected

- Treating a missing marker as proof that every valid record is stale would
  destroy state without proving that recovery completed.
- Automatically selecting the newest record would infer identity from a
  non-authoritative timestamp and mutate the desktop without an explicit
  request.
- Preserving only records with prepared Apply or Demo state is insufficient:
  a session in generation or live preview still carries the only baseline and
  has no terminal marker proving it inactive.
