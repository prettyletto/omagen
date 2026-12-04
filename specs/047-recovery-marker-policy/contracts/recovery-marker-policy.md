# Recovery Marker Policy Contract

This is the acceptance contract for linked implementation issue
[#59](https://github.com/prettyletto/omagen/issues/59). The policy branch
implements only the session-store marker distinction test; it does not claim
that cleanup or orphan recovery behavior already meets this contract.

## Marker and Session Outcomes

| Active marker | Session records | Operation | Required outcome |
|---|---|---|---|
| Missing | None | Status / cleanup | Report no active session. Leave unknown directories and unowned resources untouched. |
| Missing | One valid record | Status | Report one orphan recovery candidate; do not infer active identity. |
| Missing | One valid record | Cleanup | Remove zero session records or session-scoped resources; report recovery required. |
| Missing | One or more valid records | Begin | Reject until every orphan is explicitly resolved. |
| Missing | Multiple valid records | Recover | Require an explicit session ID; do not choose by timestamp, directory order, or UI state. |
| Missing | Prepared Apply record | Cleanup / failed recovery | Preserve transaction record, owner markers, staging/destination, and backup until `apply.Service` verifies the outcome. |
| Missing | Persisted Demo record | Cleanup / failed recovery | Preserve `demo-state.json`, `demo-scene`, workspace, and window identities; close only through `demo.Service`. |
| Corrupt | Any | Status / cleanup / mutation | Return `ErrActiveSessionCorrupt` (or documented compatibility equivalent) before mutation; preserve marker bytes and all session-scoped data. |
| Valid | Marker-selected record | Cleanup | Preserve the selected active session under the existing lifecycle contract. |

## Recovery Order

For an explicitly selected orphan, implementation must use the existing
service ownership order:

1. Validate the selected session record and exact resource ownership.
2. Close its persisted Demo state through `demo.Service`.
3. Resolve prepared Apply state through `apply.Service`.
4. Restore and verify the original theme/background and recorded baseline.
5. Remove session-owned preview artifacts.
6. Clear the selected session record and protocol history only after successful
   recovery.

If any step fails or the Apply result cannot be verified, preserve the session
record and any remaining recovery resources. Do not automatically reconstruct
an active marker or select a different candidate.

## Required Behavioral Tests for Follow-up

- Missing marker + a plain valid session: cleanup preserves the record and
  surfaces the candidate.
- Missing marker + prepared Apply: cleanup preserves all Apply recovery data;
  selected recovery resolves the Apply transaction before baseline cleanup.
- Missing marker + persisted Demo state: cleanup performs no window/workspace
  actions and preserves the exact Demo state; selected recovery closes only
  recorded Demo ownership.
- Missing marker + multiple records: no automatic candidate selection; a new
  `Begin` is rejected until explicit resolution.
- Corrupt marker + valid session/resources: `Status` and cleanup report the
  corruption, and all marker/record/resource bytes and paths remain unchanged.
- Successful explicit recovery: selected session cleanup occurs only after
  Demo close, Apply resolution, and baseline verification succeed.
- Failed explicit recovery at every boundary: selected record and remaining
  owned recovery data remain available.

## Current Policy-Branch Test

`backend/internal/session/active_store_test.go` verifies that a missing marker
returns `exists=false` without error while a malformed marker returns
`ErrActiveSessionCorrupt`. This is the current store contract and is not proof
of cleanup preservation or orphan recovery behavior.
