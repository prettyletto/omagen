# Research: Orphan Session Recovery

## Findings

### Missing and corrupt marker behavior

- **Decision**: Keep absence distinct from corruption. Candidate discovery only
  runs after `Store.LoadActive` returns `exists=false` without error.
- **Rationale**: `backend/internal/session/active_store.go` returns no marker
  for `fs.ErrNotExist` and wraps malformed/invalid data as
  `ErrActiveSessionCorrupt`. Cleanup already stops when `LoadActive` errors.
- **Alternatives considered**: Treating both states as no active session was
  rejected because it permits mutation with an untrusted identity.

### Candidate authority and selection

- **Decision**: Enumerate only valid records from direct, non-symlink session
  directories in the primary and legacy session roots; ignore malformed or
  unknown entries for selection while leaving them untouched. Expose compact
  candidate metadata. Require a caller-supplied session ID for recovery.
- **Rationale**: `session.Store.Load` validates record identity and baseline,
  while the accepted #47 policy and ADR-0007 reject timestamps and directory
  ordering as selection evidence. Including legacy records avoids missing
  recovery data already supported by `Store.SessionDir`.
- **Alternatives considered**: Selecting the only or newest record implicitly
  was rejected. Treating arbitrary directories as candidates was rejected
  because malformed data cannot authorize restore or deletion.

### Cleanup and session start

- **Decision**: `cleanup.Service.Run` returns a recovery-required result before
  it scans aliases, Apply temporary directories, session records, or protocol
  journals whenever valid orphans exist. `session.Service.Begin` independently
  rejects the same state while holding the mutation lock.
- **Rationale**: Cleanup currently treats every valid record as stale when
  there is no active pointer, and `Begin` checks only the marker. Both checks
  must be corrected at their owning service boundaries.
- **Alternatives considered**: Letting Begin rely on cleanup's result was
  rejected because cleanup warnings are not an authoritative gate and direct
  callers can bypass the CLI.

### Explicit recovery and Apply ownership

- **Decision**: The explicit-ID CLI coordinator acquires the existing session
  mutation lock across the full sequence: validate the candidate, close Demo,
  resolve prepared Apply through an Apply-owner method that leaves the session
  record intact, restore and verify the baseline through the session owner,
  clean previews through the preview owner, then clear the session record.
- **Rationale**: Existing `apply.Service.RecoverPending` requires a valid active
  marker and `finishCommitted` deletes the session. That method cannot be
  reused unchanged for an orphan because the accepted order requires the
  record to survive until baseline and preview recovery complete.
- **Alternatives considered**: Reconstructing the marker automatically or
  choosing a record in the background was rejected by #47. Duplicating Demo,
  Apply, baseline, or preview file manipulation in the CLI was rejected by the
  ownership contract. Recovering each stage without a shared lock was rejected
  because it permits cleanup or another recovery request to race between
  stages.

### Status and compatibility

- **Decision**: Add optional `recovery_required` and `orphan_candidates`
  fields to the existing status result and an equivalent candidate summary to
  the cleanup result. Extend `session recover` with an optional explicit ID;
  preserve no-argument active recovery and existing response fields.
- **Rationale**: The status command is an existing backend result surface and
  can communicate the required state without a new graphical flow. The
  `session recover <id>` path is additive.
- **Alternatives considered**: Changing QML state or the active-session
  `resume` response was not required for the issue acceptance criteria.

## Unresolved Research Questions

None. The issue, accepted #47 policy, ADR-0007, and current service contracts
resolve the scope and safety decisions.
