# Feature Specification: Protect Demo Cleanup Ownership

**Feature Branch**: `codex/issue-46-demo-close-ownership`  
**GitHub Issue**: [#46 — Validate Demo directory ownership before Close cleanup](https://github.com/prettyletto/omagen/issues/46)  
**Created**: 2026-11-30  
**Status**: Approved for implementation under user-delegated SDD decisions

## Clarifications

### Session 2026-11-30

- Q: If the saved Demo directory is the expected path for the session but that directory has already been deleted, should closing Demo still restore the previous workspace and remove the saved Demo record? → A: Yes, if the expected path can be verified safely and no unsafe redirection is present.
- Q: If the Demo path becomes unsafe after Omagen has already started closing Demo windows, what should happen next? → A: Stop remaining actions, report the failure and any completed actions, and retain the Demo record.

### Session 2026-12-04

- Q: If Close cannot verify the saved Demo path through a stable session-rooted directory handle, may it fall back to path-based cleanup? → A: No. It fails closed, retains the Demo record, and reports any desktop actions already completed.

## User Scenarios & Testing

### User Story 1 — Protect unrelated resources (Priority: P1)

When closing a Demo, the user expects unrelated files, windows, and workspace state to remain untouched if the saved Demo directory cannot be proven to belong to the session.

**Independent Test**: Save a Demo record pointing at an unrelated directory containing a sentinel, request close, and observe the error, unchanged sentinel, preserved record, and absence of window or workspace actions.

**Acceptance Scenarios**:

1. **Given** a Demo record points outside the expected session-owned Demo directory, **When** close is requested, **Then** close reports failure before closing windows, changing workspace, or deleting files, and retains the record for diagnosis and recovery.
2. **Given** the saved path is empty, malformed, points to a different session, or cannot be safely verified as the expected owned directory, **When** close is requested, **Then** it fails safely with no desktop or cleanup mutation.
3. **Given** the session directory or expected Demo directory redirects through a symbolic link such that ownership cannot be proven, **When** close is requested, **Then** unrelated resources remain untouched and the request fails safely.
4. **Given** Close cannot establish a stable session-rooted directory handle, **When** close is requested, **Then** it fails before desktop actions and retains the Demo record.

### User Story 2 — Preserve normal Demo cleanup (Priority: P1)

A user with a valid owned Demo can close it and return to the previous workspace without leaving its temporary resources behind.

**Independent Test**: Close a valid session-owned Demo and verify owned windows, workspace restoration, directory cleanup, and state removal follow existing behavior.

**Acceptance Scenarios**:

1. **Given** valid session-owned Demo state, **When** close succeeds, **Then** owned windows close, the prior workspace is restored, and the owned Demo directory and state are removed.
2. **Given** no Demo state exists, **When** close is requested, **Then** the existing successful no-op behavior remains.
3. **Given** the saved Demo path is the expected session path and its directory is already absent, **When** the path can be verified safely with no unsafe redirection, **Then** close proceeds with owned window cleanup, workspace restoration, and record removal.

### Edge Cases

- Sibling, parent, relative, and normalized paths must not permit deletion of another session or unrelated user resource.
- Directory and ancestor symlinks, including links changed during cleanup, must not turn an apparently valid path into deletion outside owned resources.
- If the path becomes unsafe after cleanup begins, stop remaining actions, report the failure and any actions already completed, and retain the Demo record; completed desktop actions cannot be undone by this requirement.
- If close cannot prove ownership or safely complete cleanup, it must report failure and preserve recovery state rather than report success.
- Existing session identity validation and close failure behavior remain in force.

## Requirements

### Functional Requirements

- **FR-001**: Before any Demo close desktop mutation or deletion, the system MUST establish that the saved Demo directory is the expected owned directory for the requested session.
- **FR-002**: The system MUST reject unowned, malformed, mismatched, or unverifiable paths before closing windows, changing workspace, or deleting files; it MUST report failure and retain the Demo record.
- **FR-003**: Cleanup MUST remove only the fixed `demo-scene` child reached through a verified session-rooted directory handle; it MUST NOT use the persisted absolute `DemoDir` as deletion authority. It MUST reject symlink redirection and path escape, and fail before desktop mutation when the session root cannot be verified.
- **FR-008**: If the session or Demo directory identity changes at a verification checkpoint after desktop cleanup begins, close MUST stop remaining actions, report completed actions, and retain the Demo record. It MUST NOT fall back to path-based cleanup.
- **FR-004**: Valid owned Demo close MUST preserve existing window cleanup, workspace restoration, directory removal, and state removal behavior.
- **FR-005**: Missing Demo state remains a successful no-op. If the expected session Demo directory is already absent and the path can be verified safely with no unsafe redirection, close MUST proceed with owned window cleanup, workspace restoration, and record removal.
- **FR-006**: The change MUST include regression coverage proving an external sentinel is untouched and desktop actions do not occur for invalid state, and behavioral coverage for valid cleanup and relevant path boundaries.
- **FR-007**: Existing command and response compatibility MUST be preserved except for the explicitly specified rejection of invalid Demo state.

### Key Entities

- **Session**: The durable identity and ownership boundary for a Demo.
- **Demo record**: Persisted state containing the expected temporary directory, owned windows, and workspace restoration information.
- **Owned Demo directory**: The expected temporary Demo directory within the requested session's ownership boundary.

## Success Criteria

### Measurable Outcomes

- **SC-001**: Every tested invalid or unverifiable Demo path is rejected before desktop mutation and leaves external sentinel resources unchanged.
- **SC-002**: Valid owned Demo close and missing-state no-op scenarios pass their regression checks.
- **SC-003**: Existing applicable repository gates pass, with unavailable live desktop checks recorded.

## Assumptions

- This issue covers the persisted-state close path, not unrelated cleanup operations or the missing active-session marker policy in issue #47.
- If safe ownership cannot be established, preserving state and reporting an error takes precedence over cleanup.
- The selected primary or legacy session directory and its configured session-store parent are the trusted anchor. The implementation detects symlink redirection and directory identity changes at defined checkpoints. Privileged mount-namespace changes and intentionally hostile concurrent renames between the final identity check and the rooted filesystem operation are outside this issue's threat model.
