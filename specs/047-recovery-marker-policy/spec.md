# Feature Specification: Recovery Marker Policy

**Feature Branch**: `codex/issue-47-recovery-marker-policy`

**Created**: 2026-12-04

**Status**: Policy selected; behavior changes belong to a separate linked issue

**Input**: GitHub issue #47, "Decide cleanup policy when the active-session marker is missing"

## Context

`active-session.json` identifies the session that Omagen may currently restore.
A missing marker provides no active-session identity. A valid `session.json`
still carries the original baseline and may refer to an interrupted Apply, a
live preview, or persisted Demo ownership. The missing pointer therefore does
not prove that those records or their resources are safe to discard.

The selected policy fails closed when marker identity is unavailable. Missing
and corrupt markers remain distinct: a missing marker is an unresolved orphan
state that can be inspected and explicitly recovered; a corrupt marker is an
integrity error that must be repaired before lifecycle mutation. Neither state
allows cleanup to guess a session from timestamps or delete its recovery data.

## User Scenarios & Testing

### User Story 1 - Preserve an orphaned session (Priority: P1)

As an Omagen user or maintainer, I need a valid session record to remain
recoverable when its active marker is missing, so cleanup does not erase the
baseline or resources needed to restore the desktop.

**Why this priority**: Removing the only baseline or pending transaction data
can make desktop restoration impossible.

**Independent Test**: Create one or more valid session records with the active
marker absent, then invoke cleanup and session start. Verify that all
session-scoped data remains, cleanup reports recovery is required, and a new
session cannot hide the unresolved records.

**Acceptance Scenarios**:

1. **Given** a missing active marker and one valid session record, **When**
   cleanup runs, **Then** it removes no session record or session-owned
   resource and reports an orphan recovery candidate.
2. **Given** a missing active marker and multiple valid session records,
   **When** recovery is requested, **Then** no candidate is selected by
   creation time or directory order; the caller must identify the session.
3. **Given** unresolved orphan records, **When** a new session is requested,
   **Then** the request is rejected with a recovery-required result.

### User Story 2 - Preserve state when the marker is corrupt (Priority: P1)

As an Omagen user or maintainer, I need a malformed or invalid active marker
to stop destructive lifecycle work, so recovery never substitutes a guessed
session identity.

**Why this priority**: Corruption means the stored active identity cannot be
trusted; choosing another record could restore the wrong desktop baseline.

**Independent Test**: Keep a valid session record and its owned resources,
write a malformed or invalid marker, and invoke status and cleanup. Verify
that both report the marker integrity error and leave the marker and all
session-scoped data unchanged.

**Acceptance Scenarios**:

1. **Given** a corrupt active marker and one or more valid session records,
   **When** cleanup or lifecycle mutation is requested, **Then** an integrity
   error is returned and no marker, record, or session-owned resource is
   changed.
2. **Given** a corrupt active marker and a single valid session record,
   **When** recovery is requested, **Then** Omagen does not infer that record
   as the active session or restore its baseline automatically.

### User Story 3 - Resolve a candidate explicitly (Priority: P2)

As an Omagen user, I need to choose a specific orphaned session for recovery,
so the backend can complete only the transaction and cleanup owned by that
session.

**Why this priority**: Explicit identity allows safe recovery without relying
on UI state or filesystem ordering.

**Independent Test**: Select an orphan by session ID and verify recovery uses
only that record, closes its recorded Demo resources through the existing
Demo owner, resolves its prepared Apply through the existing Apply owner,
restores and verifies its baseline, and clears its record only after those
steps succeed.

**Acceptance Scenarios**:

1. **Given** a selected orphan with a prepared Apply, **When** recovery runs,
   **Then** pending Apply recovery is attempted before baseline restoration or
   cleanup, and uncertain transaction state remains preserved.
2. **Given** a selected orphan with persisted Demo state, **When** recovery
   runs, **Then** Omagen closes only the Demo workspace/windows recorded for
   that session through the Demo service before clearing the session.
3. **Given** any failed or unverifiable recovery step, **When** recovery
   returns, **Then** the session record and remaining owned recovery resources
   are retained for another recovery attempt.

## Requirements

### Functional Requirements

- **FR-001**: When `active-session.json` is absent and at least one valid
  session record exists, the system MUST represent the state as one or more
  orphan recovery candidates; it MUST NOT treat the records as stale solely
  because the marker is absent.
- **FR-002**: Cleanup MUST preserve every orphan session record and all
  session-scoped resources associated with it, including preview aliases,
  Apply temporary or backup data, Demo state and workspace files, and legacy
  protocol journals, until explicit recovery succeeds.
- **FR-003**: The system MUST reject a new session while unresolved orphan
  candidates exist, so a new active marker cannot hide prior recovery state.
- **FR-004**: Recovery MUST require an explicit session ID. If more than one
  candidate exists, the system MUST NOT select one by timestamp, directory
  order, or any inferred UI state.
- **FR-005**: For an explicitly selected orphan, recovery MUST close recorded
  Demo resources, resolve pending Apply, restore and verify the original
  baseline, remove owned preview resources, and clear the session only after
  all required steps succeed, in the existing lifecycle order.
- **FR-006**: A prepared Apply without an active marker MUST be preserved with
  its transaction metadata, owner markers, destination or temporary data, and
  replacement backup until explicit recovery verifies its outcome.
- **FR-007**: Persisted Demo state without an active marker MUST be preserved.
  Cleanup MUST NOT close windows, move workspaces, or remove the Demo
  directory based only on the missing marker.
- **FR-008**: A malformed or invalid active marker MUST remain distinguishable
  from a missing marker and MUST return a documented integrity error before
  cleanup or lifecycle mutation.
- **FR-009**: On a corrupt marker, cleanup and lifecycle services MUST preserve
  the marker bytes, session records, and all potentially session-owned
  resources. They MUST NOT guess an active session from remaining records.
- **FR-010**: Invalid or unrecognized session directories MUST remain
  untouched; they are not eligible for automatic recovery or deletion.
- **FR-011**: Marker absence or corruption alone MUST NOT authorize cleanup of
  any session-scoped resource. After explicit recovery succeeds, only exact
  resources proven to belong to the selected session may be cleaned; unrelated
  user resources remain outside Omagen's authority.

### Out of Scope

- Implementing cleanup, session-start, status, or recovery behavior changes in
  this policy issue. Those source changes and their behavioral tests belong to
  linked issue [#59](https://github.com/prettyletto/omagen/issues/59) and its
  separate approved implementation specification.
- Changing QML layout or adding a new recovery interaction surface.
- Automatically reconstructing a missing marker, choosing a candidate, or
  restoring the desktop during background cleanup.
- Changing palette, generation, theme, shell, or Apply semantics for sessions
  whose active marker is valid.

### Key Entities

- **Active marker**: Optional durable pointer containing a session ID and
  creation timestamp. It identifies the active session; its absence does not
  prove that persisted session records are complete or disposable.
- **Session record**: Durable baseline and lifecycle data for one session,
  including workflow, original theme/background, generation linkage, and
  pending Apply metadata.
- **Orphan recovery candidate**: A valid session record found without a valid
  active marker. It is a read-only candidate until a caller explicitly selects
  its session ID for recovery.
- **Persisted Demo state**: Session-owned workspace/window identifiers and
  `demo-scene` data that can be safely closed only through the existing Demo
  owner.
- **Prepared Apply**: Transaction metadata and exact owner-marked resources
  whose commit outcome must be resolved by the existing Apply owner before
  cleanup.

## Success Criteria

### Measurable Outcomes

- **SC-001**: In every missing-marker cleanup case with valid session records,
  the count of removed session records and session-scoped resources is zero.
- **SC-002**: In every corrupt-marker cleanup case, cleanup returns an
  integrity error and changes zero marker, session-record, or session-owned
  resource bytes or paths.
- **SC-003**: With one or more orphan candidates, starting a new session is
  rejected until explicit recovery succeeds for all candidates.
- **SC-004**: Tests demonstrate distinct results for an absent marker and a
  malformed or invalid marker.
- **SC-005**: Prepared Apply and persisted Demo scenarios retain all listed
  recovery material after a failed or incomplete recovery attempt.

## Assumptions

- Session records and their owner-marked artifacts are the durable evidence
  needed to restore or reconcile an interrupted transaction.
- Background cleanup is not an explicit user request to discard a session.
- Creation time and directory order do not prove which session was active.
- An explicit discard operation, if introduced later, must have its own
  ownership and confirmation contract; this policy does not authorize one.
- The policy issue may add a passing unit test for the existing missing-versus-
  corrupt marker load contract. Cleanup and recovery behavior tests belong to
  the separate linked implementation issue because the production behavior is
  expressly out of scope here.

## Cleanup Allowance

- Before explicit recovery succeeds, no orphan session record or associated
  preview, Apply, Demo, or protocol resource may be removed.
- After explicit recovery succeeds, exact resources owned by the selected
  session may be removed through their existing owner services.
- If no valid session record exists, marker absence authorizes no additional
  cleanup. Existing cleanup may act only on resources whose Omagen ownership
  and lack of session linkage are independently proven; unknown and
  user-created resources remain untouched.
- A corrupt marker authorizes no cleanup or lifecycle mutation.

## Edge Cases

- A missing marker with no valid session record is the ordinary no-active
  state; unknown directories and unowned resources remain untouched.
- A missing marker with one candidate is still not an implicit recovery
  request; it requires explicit selection.
- A missing marker with multiple candidates preserves all candidates until one
  is explicitly selected and recovered.
- A candidate with prepared Apply metadata or persisted Demo state is never
  treated as disposable based only on marker absence.
- A corrupt marker remains an integrity error even if exactly one valid
  session record exists.
- A candidate whose session record or resource ownership cannot be validated
  is preserved for manual investigation and is not automatically recovered.
