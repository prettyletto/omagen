# Feature Specification: Orphan Session Recovery

**Feature Branch**: `codex/issue-59-orphan-session-recovery`

**Created**: 2026-12-04

**Status**: Approved for implementation under the user's delegated SDD approval

**Input**: GitHub issue #59, "[Recovery] Preserve and explicitly recover sessions with a missing active marker"

## Context

An active-session marker identifies the session Omagen can safely operate on
during ordinary lifecycle work. If the marker is missing while valid session
records remain, the records still contain rollback state and may refer to
interrupted Apply work, previews, or persisted Demo ownership. Omagen must
expose those records for inspection and require an explicit choice before
attempting recovery.

This feature implements the selected policy from issue #47 and ADR-0007. It
does not change recovery for sessions with a valid marker, infer a candidate,
or mutate the desktop during background cleanup.

## User Scenarios & Testing

### User Story 1 - Find and protect orphan sessions (Priority: P1)

As a user whose previous Omagen session lost its active marker, I need to see
which valid session records remain and have them preserved, so I can choose a
safe recovery without losing the baseline or owned resources.

**Why this priority**: Cleanup or a new session must not erase or obscure the
only durable evidence needed to restore the desktop.

**Independent Test**: Create one or more valid session records with no active
marker, then inspect status, run cleanup, and attempt to begin another
session. Verify status lists the candidates, cleanup removes no candidate
record or owned artifact, and begin is rejected until they are resolved.

**Acceptance Scenarios**:

1. **Given** no active marker and one valid session record, **When** status is
   requested, **Then** the session is listed as a read-only recovery candidate.
2. **Given** no active marker and one or more valid session records, **When**
   cleanup runs, **Then** it reports that recovery is required and removes no
   candidate record or candidate-owned resource.
3. **Given** unresolved candidates, **When** a new session is requested,
   **Then** the request is rejected and none of the candidates is hidden by a
   new active marker.
4. **Given** a malformed or invalid active marker, **When** status, cleanup,
   or lifecycle mutation is requested, **Then** an integrity error is
   returned before mutation and all marker and session-scoped data remains
   unchanged.
5. **Given** the active marker is absent and session data remains in either
   the primary or legacy session root, **When** uninstall is requested,
   **Then** uninstall stops before cleanup or plugin/state removal and keeps
   the session data intact.

---

### User Story 2 - Recover one explicitly selected session (Priority: P1)

As a user with one or more orphan candidates, I need to name the session I
want to recover, so Omagen resolves only that session through the existing
owners and leaves every other candidate available.

**Why this priority**: Only an explicit session identity can safely authorize
restoration when the active marker is absent.

**Independent Test**: Seed multiple candidates, including persisted Demo
ownership and a prepared Apply transaction. Recover one candidate by its
session ID and verify the owner services run in the required order, the
baseline is verified, only that session's previews and record are cleared on
success, and the unselected candidate remains unchanged.

**Acceptance Scenarios**:

1. **Given** multiple orphan candidates, **When** recovery is requested
   without a session ID, **Then** recovery returns a selection-required result
   and changes nothing.
2. **Given** a selected candidate with persisted Demo state, **When** recovery
   starts, **Then** its recorded workspace and windows are closed through the
   Demo owner before later recovery steps run.
3. **Given** a selected candidate with prepared Apply state, **When** recovery
   starts, **Then** Apply state and owner-marked resources remain until the
   Apply owner verifies the transaction outcome.
4. **Given** Demo close and Apply resolution succeed, **When** recovery
   continues, **Then** it restores and verifies the recorded baseline, removes
   the selected session's preview artifacts, and clears the session only
   after those steps succeed.
5. **Given** any recovery step fails or cannot verify its result, **When**
   recovery returns, **Then** the session record and remaining recovery data
   stay available for another explicit attempt.
6. **Given** one candidate recovers successfully while other candidates
   remain, **When** status and cleanup run, **Then** the remaining candidates
   are still listed and preserved.

### Edge Cases

- A missing marker with no valid records is the ordinary no-active state; an
  unrecognized directory or unrelated resource remains untouched.
- A missing marker with exactly one valid record still requires an explicit
  session ID; no implicit recovery is allowed.
- A selected ID that is invalid or no longer a candidate fails before any
  owner service is called.
- If Demo close, Apply verification, baseline restore or verification,
  preview cleanup, or record finalization fails, the session record remains
  available for retry.
- A corrupt marker remains an integrity error even when exactly one valid
  record exists.

## Requirements

### Functional Requirements

- **FR-001**: When the active marker is absent and valid session records
  remain, status MUST expose each valid record as a read-only orphan recovery
  candidate. Listing MUST NOT select or promote any candidate.
- **FR-002**: Cleanup MUST report that explicit recovery is required and MUST
  remove zero candidate records or candidate-owned resources while any orphan
  candidate remains.
- **FR-003**: Beginning a new session MUST fail while any orphan candidates
  remain; it MUST NOT create an active marker that obscures them.
- **FR-004**: Recovering an orphan MUST require its explicit session ID. An
  omitted, invalid, or non-candidate ID MUST NOT select another session.
  Multiple candidates MUST NOT be selected by time, directory order, or UI
  state.
- **FR-005**: Explicit orphan recovery MUST close only the selected session's
  persisted Demo resources through the Demo owner before resolving Apply,
  restoring the baseline, cleaning previews, or clearing records.
- **FR-006**: Prepared Apply state and its exact owner markers, staging or
  destination data, and replacement backup MUST remain until the Apply owner
  has verified the transaction outcome.
- **FR-007**: After Demo and Apply recovery succeed, explicit recovery MUST
  restore and verify the selected session's original baseline, remove only its
  owned preview artifacts, and clear its record only after all preceding
  steps succeed.
- **FR-008**: Any failed or unverifiable step MUST leave the selected session
  record available for retry and MUST retain all remaining data needed to
  continue recovery. This includes the separately persisted bar snapshot:
  it MUST remain until session-record deletion succeeds. If deletion fails,
  the record MUST be restored in its original primary or legacy session root
  so retry does not create duplicate candidate IDs. Unselected candidate
  records MUST remain untouched.
- **FR-009**: A corrupt active marker MUST return the documented integrity
  error before cleanup or lifecycle mutation. Its bytes and all potentially
  session-owned resources MUST remain unchanged; no record may be guessed as
  active.
- **FR-010**: Invalid or unrecognized session directories MUST remain
  untouched and MUST NOT appear as recoverable candidates.
- **FR-011**: Existing behavior for a valid active marker MUST remain
  unchanged. Existing CLI and JSON contracts MUST remain compatible; any
  status additions MUST be additive.
- **FR-012**: Marker absence alone MUST NOT authorize cleanup. Once a selected
  recovery completes, only exact resources proven to belong to that session
  may have been changed; unrelated user resources MUST remain untouched.
- **FR-013**: Cancel MUST NOT bypass orphan recovery or remove a candidate
  while its Apply state is unresolved. A cancel request targeting an orphan
  MUST direct the caller to the explicit recovery operation; Cancel for a
  valid active session MUST remain unchanged.
- **FR-014**: Uninstall MUST fail closed when the active marker is absent and
  either the primary or legacy session root is a symlink, is not a directory,
  or contains entries. It MUST stop before cleanup or plugin/state removal so
  unresolved, unrecognized, or unowned session data remains untouched. After
  cleanup, uninstall MUST also stop before plugin/state removal if the cleanup
  result is invalid, reports an active session, reports `recovery_required`,
  or contains orphan candidates.
  Before plugin/state removal it MUST acquire the shared session mutation
  lock, recheck the active marker and both roots, and keep the lock held
  through deletion of the session state root.

### Key Entities

- **Orphan recovery candidate**: A valid persisted session record discovered
  while the active marker is absent. It is informational until the caller
  explicitly selects its session ID.
- **Session record**: The durable original theme and background plus workflow,
  Apply phase, and other lifecycle data required to recover one session.
- **Prepared Apply**: An unresolved theme transaction whose recorded outcome
  and exact owned files must be verified by the Apply owner.
- **Persisted Demo state**: The selected session's recorded workspace/window
  ownership and Demo files, which may be closed or removed only through the
  Demo owner.

## Success Criteria

### Measurable Outcomes

- **SC-001**: For every missing-marker cleanup test with one or more valid
  candidates, zero candidate records and zero candidate-owned resources are
  removed.
- **SC-002**: For every corrupt-marker mutation test, marker bytes and
  session-scoped file contents and paths are unchanged.
- **SC-003**: A new session cannot begin while at least one valid orphan
  candidate remains, and can begin after all candidates have been recovered.
- **SC-004**: Recovery tests show that exactly the requested candidate is
  selected, and no candidate is chosen when the ID is omitted or invalid.
- **SC-005**: Tests cover Demo close, prepared Apply verification, baseline
  restoration, preview cleanup, session finalization, and a failure at each
  destructive boundary; failures retain the session record and remaining
  recovery data, including the bar snapshot after session-record deletion
  fails. A legacy-root deletion failure leaves exactly one unambiguous
  candidate and permits a successful retry.
- **SC-006**: Existing tests for valid active-session and committed Apply
  recovery continue to pass without behavior changes.
- **SC-007**: Uninstall tests show that missing-marker session data in both
  session roots remains byte-for-byte intact, with cleanup and plugin removal
  not invoked; symlinked session roots and their targets remain unchanged; a
  cleanup result reporting active or orphan recovery state also aborts before
  plugin/state removal. A session created during cleanup is caught by the
  locked recheck, and mutation-lock users cannot enter during plugin removal.

## Assumptions

- Session records and owner metadata are the authoritative evidence for
  recovery; filesystem timestamps and directory ordering are not evidence of
  which session was active.
- A valid record with no marker remains unresolved even if it has no prepared
  Apply or persisted Demo state.
- The existing status command can expose the candidate list and an explicit
  recovery command can select one by session ID, so a new graphical recovery
  surface is not required for this issue.
- The no-argument recovery behavior for a valid active session remains
  compatible; orphan recovery is an additive, explicit-ID path.
- The installed uninstaller shares the recovery boundary: it must not bypass
  the candidate-preservation policy by deleting the whole state or cache root.
- Live Omarchy/Hyprland recovery checks are not available in ordinary
  automated test environments and will be recorded in the handoff.

## Clarifications

### Session 2026-12-04

- No material clarification was needed. Issue #59, merged policy issue #47,
  ADR-0007, and the existing lifecycle contracts define the required behavior
  and verification boundaries.
