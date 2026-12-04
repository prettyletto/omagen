# Session Recovery Contract

This is an additive extension to the current Go CLI contract.

## Read-only status

`omagen session status` retains all existing fields. When the active marker is
missing and valid records remain, it also returns:

```json
{
  "active": false,
  "recoverable": false,
  "recovery_required": true,
  "orphan_candidates": [
    {
      "session_id": "20261204T181107Z-a1b2c3d4",
      "created_at": "2026-12-04T18:11:07Z",
      "workflow": "generate",
      "apply_phase": "prepared"
    }
  ]
}
```

The candidate array is informational. Its ordering does not imply a preferred
selection. A corrupt marker returns the existing integrity error and no
candidate list.

## Cleanup and begin

Cleanup returns its existing fields plus `recovery_required` and
`orphan_candidates`. It removes no candidate-owned path. Beginning a new
session fails with a recovery-required error until all candidates are
resolved.

## Explicit recovery

- `omagen session recover` retains current behavior for a valid active marker.
- `omagen session recover <session_id>` recovers exactly the named orphan.
- If the ID is omitted while only orphans exist, recovery fails before
  mutating candidate state and directs the caller to select an ID.
- Unknown, invalid, or non-candidate IDs fail before Demo, Apply, baseline,
  preview, or record mutations.
- A recovery error leaves the selected session record and remaining owned
  recovery data available for retry.
- Existing JSON response fields remain intact; success reports the selected
  session ID through the existing recovery result.

`session cancel <session_id>` does not bypass the explicit recovery sequence
for an orphan. It reports that the caller must use `session recover
<session_id>`; active-session Cancel remains unchanged.

## Uninstall preservation

The installed uninstaller first recovers a valid active session, then checks
the primary state session root and the legacy cache session root before
calling cleanup. If the active marker is absent and either root is a symlink,
is not a directory, or has entries, it stops before cleanup or plugin/state
removal so session data and unowned targets are preserved.
After cleanup it validates the JSON result and stops if the result reports an
active session, `recovery_required`, or any orphan candidates, or if the
result cannot be parsed. This prevents an exit-zero cleanup response from
being treated as authorization to delete recovery state.
Before removing plugins or state, it acquires the same session mutation lock
used by backend lifecycle operations and rechecks the active marker and both
session roots. It holds that lock through deletion of the session state root,
so operations already using the shared lock cannot create session state
between the final check and that deletion. A stale process that opens a new
lock file only after the state root has been removed may create state after
uninstall; the uninstaller performs no further destructive operation after
that point.
